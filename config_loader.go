package gocrypt

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ConfigLoader handles loading and decrypting configuration files.
// It automatically decrypts any value with ENC(...) prefix.
type ConfigLoader struct {
	encryptor *Encryptor
}

// NewConfigLoader creates a new ConfigLoader with the given password.
//
// Example:
//
//	loader, err := gocrypt.NewConfigLoader(os.Getenv("GOCRYPT_PASSWORD"))
//	config, err := loader.LoadEnvFile("config.env")
func NewConfigLoader(password string, opts ...Option) (*ConfigLoader, error) {
	enc, err := NewEncryptor(password, opts...)
	if err != nil {
		return nil, err
	}
	return &ConfigLoader{encryptor: enc}, nil
}

// LoadEnvFile loads and decrypts a .env file.
// Returns a map of key-value pairs with all ENC(...) values decrypted.
//
// Example:
//
//	config, err := loader.LoadEnvFile(".env")
//	dbPassword := config["DATABASE_PASSWORD"]
func (c *ConfigLoader) LoadEnvFile(filepath string) (map[string]string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	config := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split by first =
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove surrounding quotes if present
		value = strings.Trim(value, `"'`)

		// Decrypt if encrypted
		if IsEncrypted(value) {
			decrypted, err := c.encryptor.DecryptPrefixed(value)
			if err != nil {
				return nil, fmt.Errorf("failed to decrypt %s: %w", key, err)
			}
			value = decrypted
		}

		config[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return config, nil
}

// LoadYAML loads and decrypts a simple YAML configuration file.
// Returns a map of key-value pairs.
//
// Note: This is a simplified YAML parser that handles basic key-value pairs.
// For complex YAML structures, use a full YAML library like gopkg.in/yaml.v3
func (c *ConfigLoader) LoadYAML(filepath string) (map[string]string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	config := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split by first :
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove surrounding quotes if present
		value = strings.Trim(value, `"'`)

		// Decrypt if encrypted
		if IsEncrypted(value) {
			decrypted, err := c.encryptor.DecryptPrefixed(value)
			if err != nil {
				return nil, fmt.Errorf("failed to decrypt %s: %w", key, err)
			}
			value = decrypted
		}

		config[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return config, nil
}

// LoadJSON loads and decrypts a JSON configuration file into the given struct.
// All string fields containing ENC(...) values are automatically decrypted.
func (c *ConfigLoader) LoadJSON(filepath string, out interface{}) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// First, unmarshal into a generic map to process encrypted values
	var rawConfig map[string]interface{}
	if err := json.Unmarshal(data, &rawConfig); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Decrypt all encrypted values
	decryptedConfig := c.decryptMapRecursive(rawConfig)

	// Marshal back to JSON
	decryptedData, err := json.Marshal(decryptedConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal decrypted config: %w", err)
	}

	// Unmarshal into the target struct
	if err := json.Unmarshal(decryptedData, out); err != nil {
		return fmt.Errorf("failed to unmarshal into struct: %w", err)
	}

	return nil
}

// decryptMapRecursive recursively decrypts all ENC(...) values in a map
func (c *ConfigLoader) decryptMapRecursive(m map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range m {
		switch v := value.(type) {
		case string:
			if IsEncrypted(v) {
				decrypted, err := c.encryptor.DecryptPrefixed(v)
				if err == nil {
					result[key] = decrypted
				} else {
					result[key] = v // Keep original on error
				}
			} else {
				result[key] = v
			}
		case map[string]interface{}:
			result[key] = c.decryptMapRecursive(v)
		case []interface{}:
			result[key] = c.decryptSliceRecursive(v)
		default:
			result[key] = v
		}
	}

	return result
}

// decryptSliceRecursive recursively decrypts all ENC(...) values in a slice
func (c *ConfigLoader) decryptSliceRecursive(s []interface{}) []interface{} {
	result := make([]interface{}, len(s))

	for i, value := range s {
		switch v := value.(type) {
		case string:
			if IsEncrypted(v) {
				decrypted, err := c.encryptor.DecryptPrefixed(v)
				if err == nil {
					result[i] = decrypted
				} else {
					result[i] = v
				}
			} else {
				result[i] = v
			}
		case map[string]interface{}:
			result[i] = c.decryptMapRecursive(v)
		case []interface{}:
			result[i] = c.decryptSliceRecursive(v)
		default:
			result[i] = v
		}
	}

	return result
}

// SetToEnv loads an env file and sets the values as environment variables.
// All ENC(...) values are decrypted before being set.
//
// Example:
//
//	loader.SetToEnv(".env")
//	dbPassword := os.Getenv("DATABASE_PASSWORD")
func (c *ConfigLoader) SetToEnv(filepath string) error {
	config, err := c.LoadEnvFile(filepath)
	if err != nil {
		return err
	}

	for key, value := range config {
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set env %s: %w", key, err)
		}
	}

	return nil
}
