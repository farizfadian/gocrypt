// Package main demonstrates basic GoCrypt usage.
//
// Made with ❤️ from Claude AI for Golang developers who need Jasypt.
package main

import (
	"fmt"
	"os"

	"github.com/farizfadian/gocrypt"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║            GoCrypt - Jasypt-like Encryption for Go            ║")
	fmt.Println("║     Made with ❤️ from Claude AI for Golang Developers         ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Demo 1: AES-256-GCM (Recommended)
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("Demo 1: AES-256-GCM Encryption (Recommended for new projects)")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	demoAES()

	// Demo 2: Jasypt Compatible
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("Demo 2: Jasypt Compatible (PBEWithMD5AndDES)")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	demoJasypt()

	// Demo 3: Jasypt Strong
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("Demo 3: Jasypt Strong (PBEWithHmacSHA256AndAES_256)")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	demoJasyptStrong()

	// Demo 4: Config Map
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("Demo 4: Decrypt Configuration Map")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	demoConfigMap()
}

func demoAES() {
	password := "mySecretPassword123"
	enc, err := gocrypt.NewEncryptor(password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	secrets := []string{
		"database_password_123",
		"api_key_abc_xyz",
		"postgresql://user:pass@localhost:5432/db",
	}

	for _, secret := range secrets {
		encrypted, _ := enc.EncryptWithPrefix(secret)
		decrypted, _ := enc.DecryptPrefixed(encrypted)

		fmt.Printf("  Original:  %s\n", secret)
		fmt.Printf("  Encrypted: %s\n", encrypted)
		fmt.Printf("  Decrypted: %s\n", decrypted)
		fmt.Printf("  Match: %v\n\n", secret == decrypted)
	}
}

func demoJasypt() {
	password := "jasyptPassword"
	enc, err := gocrypt.NewJasyptEncryptor(password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	secret := "jdbc:mysql://localhost:3306/mydb"
	encrypted, _ := enc.EncryptWithPrefix(secret)
	decrypted, _ := enc.DecryptPrefixed(encrypted)

	fmt.Printf("  Original:  %s\n", secret)
	fmt.Printf("  Encrypted: %s\n", encrypted)
	fmt.Printf("  Decrypted: %s\n", decrypted)
	fmt.Printf("  Match: %v\n", secret == decrypted)
}

func demoJasyptStrong() {
	password := "strongPassword"
	enc, err := gocrypt.NewJasyptStrongEncryptor(password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	secret := "super_secret_api_key_12345"
	encrypted, _ := enc.EncryptWithPrefix(secret)
	decrypted, _ := enc.DecryptPrefixed(encrypted)

	fmt.Printf("  Original:  %s\n", secret)
	fmt.Printf("  Encrypted: %s\n", encrypted)
	fmt.Printf("  Decrypted: %s\n", decrypted)
	fmt.Printf("  Match: %v\n", secret == decrypted)
}

func demoConfigMap() {
	password := "configPassword"
	enc, _ := gocrypt.NewEncryptor(password)

	// Simulate encrypted config
	encDbPass, _ := enc.EncryptWithPrefix("postgres123")
	encApiKey, _ := enc.EncryptWithPrefix("sk-live-abc123xyz")

	config := map[string]string{
		"DATABASE_HOST":     "localhost",
		"DATABASE_PORT":     "5432",
		"DATABASE_PASSWORD": encDbPass,
		"API_KEY":           encApiKey,
	}

	fmt.Println("  Before decryption:")
	for k, v := range config {
		fmt.Printf("    %s = %s\n", k, v)
	}

	decryptedConfig, _ := enc.DecryptMap(config)

	fmt.Println("\n  After decryption:")
	for k, v := range decryptedConfig {
		fmt.Printf("    %s = %s\n", k, v)
	}
}

// RealWorldExample shows how to use GoCrypt in production
func RealWorldExample() {
	// Password from environment variable
	password := os.Getenv("GOCRYPT_PASSWORD")
	if password == "" {
		fmt.Println("GOCRYPT_PASSWORD not set")
		return
	}

	loader, err := gocrypt.NewConfigLoader(password)
	if err != nil {
		fmt.Printf("Error creating loader: %v\n", err)
		return
	}

	// Load and decrypt .env file
	config, err := loader.LoadEnvFile(".env")
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	// Use config
	fmt.Printf("Database: %s:%s\n", config["DB_HOST"], config["DB_PORT"])
}
