// Package gocrypt provides Jasypt-like encryption/decryption for Go configurations.
// It supports the ENC(...) pattern commonly used in Spring Boot applications.
//
// GoCrypt offers three encryption algorithms:
//   - Encryptor: AES-256-GCM (recommended for new projects)
//   - JasyptEncryptor: PBEWithMD5AndDES (compatible with Java Jasypt default)
//   - JasyptStrongEncryptor: PBKDF2-HMAC-SHA256 with AES-256-CBC (shared with the
//     GoCrypt family only; Java Jasypt cannot read it)
//
// An ENC(...) value does not record which algorithm made it, so the reader
// must use the same encryptor type as the writer.
//
// Basic usage:
//
//	enc, err := gocrypt.NewEncryptor("myPassword")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Encrypt
//	encrypted, _ := enc.EncryptWithPrefix("secret_value")
//	// Result: ENC(base64encodedvalue...)
//
//	// Decrypt
//	decrypted, _ := enc.DecryptPrefixed(encrypted)
//	// Result: secret_value
//
// For Java Jasypt compatibility:
//
//	enc, _ := gocrypt.NewJasyptEncryptor("myPassword")
//	decrypted, _ := enc.DecryptPrefixed("ENC(valueFromJava)")
//
// Made with ❤️ from Claude AI for Golang developers who need Jasypt.
package gocrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// pbkdf2Key implements PBKDF2 key derivation (RFC 2898)
// This is a simplified implementation using only standard library
func pbkdf2Key(password, salt []byte, iterations, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen

	dk := make([]byte, 0, numBlocks*hashLen)

	for block := 1; block <= numBlocks; block++ {
		dk = append(dk, pbkdf2F(password, salt, iterations, block)...)
	}

	return dk[:keyLen]
}

func pbkdf2F(password, salt []byte, iterations, blockNum int) []byte {
	h := hmac.New(sha256.New, password)

	// U1 = PRF(Password, Salt || INT(i))
	h.Write(salt)
	h.Write([]byte{byte(blockNum >> 24), byte(blockNum >> 16), byte(blockNum >> 8), byte(blockNum)})
	u := h.Sum(nil)

	result := make([]byte, len(u))
	copy(result, u)

	// U2...Uc
	for i := 2; i <= iterations; i++ {
		h.Reset()
		h.Write(u)
		u = h.Sum(nil)
		for j := range result {
			result[j] ^= u[j]
		}
	}

	return result
}

// newAES is a helper function to create AES cipher (exported for jasypt_compat.go)
func newAES(key []byte) (cipher.Block, error) {
	return aes.NewCipher(key)
}

const (
	// DefaultIterations for PBKDF2 key derivation
	DefaultIterations = 10000
	// DefaultSaltSize in bytes
	DefaultSaltSize = 16
	// DefaultKeySize in bytes (256 bits for AES-256)
	DefaultKeySize = 32
	// EncPrefix is the prefix for encrypted values
	EncPrefix = "ENC("
	// EncSuffix is the suffix for encrypted values
	EncSuffix = ")"
)

var (
	ErrEmptyPassword    = errors.New("password cannot be empty")
	ErrEmptyValue       = errors.New("value cannot be empty")
	ErrInvalidEncFormat = errors.New("invalid encrypted format, expected ENC(...)")
	ErrDecryptionFailed = errors.New("decryption failed")

	// Pattern to match ENC(...) values
	encPattern = regexp.MustCompile(`ENC\(([^)]+)\)`)
)

// Encryptor handles encryption and decryption operations using AES-256-GCM.
// This is the recommended encryptor for new projects as it provides
// authenticated encryption with associated data (AEAD).
type Encryptor struct {
	password   string
	iterations int
	saltSize   int
	keySize    int
}

// Option is a functional option for configuring the Encryptor
type Option func(*Encryptor)

// WithIterations sets the PBKDF2 iteration count.
// Higher values increase security but also increase computation time.
// Default is 10000.
func WithIterations(iterations int) Option {
	return func(e *Encryptor) {
		e.iterations = iterations
	}
}

// WithSaltSize sets the salt size in bytes.
// Default is 16 bytes.
func WithSaltSize(size int) Option {
	return func(e *Encryptor) {
		e.saltSize = size
	}
}

// WithKeySize sets the key size in bytes.
// Use 16 for AES-128 or 32 for AES-256 (default).
func WithKeySize(size int) Option {
	return func(e *Encryptor) {
		e.keySize = size
	}
}

// NewEncryptor creates a new Encryptor with the given password and options.
// This encryptor uses AES-256-GCM which provides authenticated encryption.
//
// Example:
//
//	enc, err := gocrypt.NewEncryptor("myPassword",
//	    gocrypt.WithIterations(50000),
//	    gocrypt.WithSaltSize(32),
//	)
func NewEncryptor(password string, opts ...Option) (*Encryptor, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	e := &Encryptor{
		password:   password,
		iterations: DefaultIterations,
		saltSize:   DefaultSaltSize,
		keySize:    DefaultKeySize,
	}

	for _, opt := range opts {
		opt(e)
	}

	return e, nil
}

// deriveKey generates a key from password using PBKDF2
func (e *Encryptor) deriveKey(salt []byte) []byte {
	return pbkdf2Key([]byte(e.password), salt, e.iterations, e.keySize)
}

// Encrypt encrypts the plaintext and returns base64-encoded ciphertext.
// Each encryption produces a different output due to random salt and nonce.
func (e *Encryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyValue
	}

	// Generate random salt
	salt := make([]byte, e.saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key from password
	key := e.deriveKey(salt)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	// Combine salt + nonce + ciphertext and encode to base64
	combined := make([]byte, len(salt)+len(nonce)+len(ciphertext))
	copy(combined, salt)
	copy(combined[len(salt):], nonce)
	copy(combined[len(salt)+len(nonce):], ciphertext)

	return base64.StdEncoding.EncodeToString(combined), nil
}

// EncryptWithPrefix encrypts and wraps with ENC(...) prefix.
// This format is compatible with Jasypt's property encryption pattern.
//
// Example:
//
//	encrypted, _ := enc.EncryptWithPrefix("mySecret")
//	// Result: ENC(base64value...)
func (e *Encryptor) EncryptWithPrefix(plaintext string) (string, error) {
	encrypted, err := e.Encrypt(plaintext)
	if err != nil {
		return "", err
	}
	return EncPrefix + encrypted + EncSuffix, nil
}

// Decrypt decrypts base64-encoded ciphertext.
func (e *Encryptor) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", ErrEmptyValue
	}

	// Decode from base64
	combined, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	// Extract salt, nonce, and ciphertext
	if len(combined) < e.saltSize+12 { // 12 is typical GCM nonce size
		return "", ErrDecryptionFailed
	}

	salt := combined[:e.saltSize]

	// Derive key from password
	key := e.deriveKey(salt)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(combined) < e.saltSize+nonceSize {
		return "", ErrDecryptionFailed
	}

	nonce := combined[e.saltSize : e.saltSize+nonceSize]
	ciphertext := combined[e.saltSize+nonceSize:]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrDecryptionFailed
	}

	return string(plaintext), nil
}

// DecryptPrefixed decrypts a value with ENC(...) prefix.
//
// Example:
//
//	decrypted, err := enc.DecryptPrefixed("ENC(base64value...)")
func (e *Encryptor) DecryptPrefixed(value string) (string, error) {
	value = strings.TrimSpace(value)

	if !strings.HasPrefix(value, EncPrefix) || !strings.HasSuffix(value, EncSuffix) {
		return "", ErrInvalidEncFormat
	}

	// Extract the encrypted part
	encrypted := value[len(EncPrefix) : len(value)-len(EncSuffix)]
	return e.Decrypt(encrypted)
}

// IsEncrypted checks if a value is in ENC(...) format.
//
// Example:
//
//	if gocrypt.IsEncrypted(value) {
//	    decrypted, _ := enc.DecryptPrefixed(value)
//	}
func IsEncrypted(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), EncPrefix) &&
		strings.HasSuffix(strings.TrimSpace(value), EncSuffix)
}

// DecryptAllInString decrypts all ENC(...) values in a string.
// Useful for processing configuration files or templates.
//
// Example:
//
//	input := "password=ENC(xxx) api_key=ENC(yyy)"
//	output, _ := enc.DecryptAllInString(input)
//	// Result: "password=secret1 api_key=secret2"
func (e *Encryptor) DecryptAllInString(input string) (string, error) {
	var lastErr error

	result := encPattern.ReplaceAllStringFunc(input, func(match string) string {
		decrypted, err := e.DecryptPrefixed(match)
		if err != nil {
			lastErr = err
			return match // Keep original on error
		}
		return decrypted
	})

	return result, lastErr
}

// DecryptMap decrypts all ENC(...) values in a map.
// Non-encrypted values are copied as-is.
//
// Example:
//
//	config := map[string]string{
//	    "host":     "localhost",
//	    "password": "ENC(xxx)",
//	}
//	decrypted, _ := enc.DecryptMap(config)
func (e *Encryptor) DecryptMap(config map[string]string) (map[string]string, error) {
	result := make(map[string]string, len(config))

	for key, value := range config {
		if IsEncrypted(value) {
			decrypted, err := e.DecryptPrefixed(value)
			if err != nil {
				return nil, fmt.Errorf("failed to decrypt key %s: %w", key, err)
			}
			result[key] = decrypted
		} else {
			result[key] = value
		}
	}

	return result, nil
}
