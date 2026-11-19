// Package gocrypt provides Jasypt-compatible encryption/decryption.
// This file implements JasyptEncryptor, which is compatible with Java Jasypt's
// default algorithm, and JasyptStrongEncryptor, which is named after a Jasypt
// algorithm but is NOT readable by Java Jasypt (see its documentation).
package gocrypt

import (
	"crypto/cipher"
	"crypto/des"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	// JasyptDefaultIterations is the default iteration count for Jasypt
	JasyptDefaultIterations = 1000
	// JasyptSaltSize is the salt size used by Jasypt (8 bytes for DES)
	JasyptSaltSize = 8
)

var (
	ErrInvalidJasyptData = errors.New("invalid jasypt encrypted data")
)

// JasyptEncryptor provides compatibility with original Jasypt encryption.
// It uses PBEWithMD5AndDES algorithm which is the default in Jasypt.
//
// WARNING: This algorithm is considered weak by modern standards.
// Use only for backward compatibility with existing Jasypt-encrypted values.
//
// Example:
//
//	enc, _ := gocrypt.NewJasyptEncryptor("myPassword")
//	decrypted, _ := enc.DecryptPrefixed("ENC(valueFromJava)")
type JasyptEncryptor struct {
	password   string
	iterations int
}

// JasyptOption is a functional option for configuring JasyptEncryptor
type JasyptOption func(*JasyptEncryptor)

// WithJasyptIterations sets the iteration count for key derivation.
// Default is 1000 (same as Jasypt default).
func WithJasyptIterations(iterations int) JasyptOption {
	return func(e *JasyptEncryptor) {
		e.iterations = iterations
	}
}

// NewJasyptEncryptor creates a new Jasypt-compatible encryptor.
// This uses PBEWithMD5AndDES algorithm for compatibility with Java Jasypt.
//
// Example:
//
//	enc, err := gocrypt.NewJasyptEncryptor("myPassword")
//	enc, err := gocrypt.NewJasyptEncryptor("myPassword", gocrypt.WithJasyptIterations(2000))
func NewJasyptEncryptor(password string, opts ...JasyptOption) (*JasyptEncryptor, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	e := &JasyptEncryptor{
		password:   password,
		iterations: JasyptDefaultIterations,
	}

	for _, opt := range opts {
		opt(e)
	}

	return e, nil
}

// deriveKeyAndIV derives key and IV using PBKDF1 with MD5 (Jasypt's method)
// This implements the OpenSSL EVP_BytesToKey function used by Jasypt
func (e *JasyptEncryptor) deriveKeyAndIV(salt []byte) (key, iv []byte) {
	// PBEWithMD5AndDES uses:
	// - 8 byte key (DES)
	// - 8 byte IV
	// Total: 16 bytes needed

	data := append([]byte(e.password), salt...)

	// First iteration
	hash := md5.Sum(data)
	result := hash[:]

	// Additional iterations
	for i := 1; i < e.iterations; i++ {
		hash = md5.Sum(result)
		result = hash[:]
	}

	// MD5 produces 16 bytes, split into key (8) and IV (8)
	return result[:8], result[8:16]
}

// Encrypt encrypts plaintext using PBEWithMD5AndDES (Jasypt compatible)
func (e *JasyptEncryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyValue
	}

	// Generate random salt
	salt := make([]byte, JasyptSaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key and IV
	key, iv := e.deriveKeyAndIV(salt)

	// Create DES cipher
	block, err := des.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// PKCS5 padding
	plaintextBytes := []byte(plaintext)
	padded := pkcs5Pad(plaintextBytes, des.BlockSize)

	// CBC encryption
	mode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(padded))
	mode.CryptBlocks(ciphertext, padded)

	// Combine salt + ciphertext and encode to base64
	// Jasypt format: salt (8 bytes) + ciphertext
	combined := append(salt, ciphertext...)
	return base64.StdEncoding.EncodeToString(combined), nil
}

// EncryptWithPrefix encrypts and wraps with ENC(...) prefix
func (e *JasyptEncryptor) EncryptWithPrefix(plaintext string) (string, error) {
	encrypted, err := e.Encrypt(plaintext)
	if err != nil {
		return "", err
	}
	return EncPrefix + encrypted + EncSuffix, nil
}

// Decrypt decrypts Jasypt-encrypted data
func (e *JasyptEncryptor) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", ErrEmptyValue
	}

	// Decode from base64
	combined, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	// Minimum size: 8 (salt) + 8 (at least one block)
	if len(combined) < 16 {
		return "", ErrInvalidJasyptData
	}

	// Extract salt and ciphertext
	salt := combined[:JasyptSaltSize]
	ciphertext := combined[JasyptSaltSize:]

	// Ciphertext must be multiple of block size
	if len(ciphertext)%des.BlockSize != 0 {
		return "", ErrInvalidJasyptData
	}

	// Derive key and IV
	key, iv := e.deriveKeyAndIV(salt)

	// Create DES cipher
	block, err := des.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// CBC decryption
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// Remove PKCS5 padding
	unpadded, err := pkcs5Unpad(plaintext)
	if err != nil {
		return "", ErrDecryptionFailed
	}

	return string(unpadded), nil
}

// DecryptPrefixed decrypts a value with ENC(...) prefix
func (e *JasyptEncryptor) DecryptPrefixed(value string) (string, error) {
	value = strings.TrimSpace(value)

	if !strings.HasPrefix(value, EncPrefix) || !strings.HasSuffix(value, EncSuffix) {
		return "", ErrInvalidEncFormat
	}

	encrypted := value[len(EncPrefix) : len(value)-len(EncSuffix)]
	return e.Decrypt(encrypted)
}

// DecryptAllInString decrypts all ENC(...) values in a string
func (e *JasyptEncryptor) DecryptAllInString(input string) (string, error) {
	var lastErr error

	result := encPattern.ReplaceAllStringFunc(input, func(match string) string {
		decrypted, err := e.DecryptPrefixed(match)
		if err != nil {
			lastErr = err
			return match
		}
		return decrypted
	})

	return result, lastErr
}

// DecryptMap decrypts all ENC(...) values in a map
func (e *JasyptEncryptor) DecryptMap(config map[string]string) (map[string]string, error) {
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

// PKCS5 Padding functions
func pkcs5Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	return append(data, padText...)
}

func pkcs5Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}

	padding := int(data[len(data)-1])
	if padding > len(data) || padding > des.BlockSize {
		return nil, errors.New("invalid padding")
	}

	// Verify padding bytes
	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}

	return data[:len(data)-padding], nil
}

// ════════════════════════════════════════════════════════════════════════════
// PBEWithHmacSHA256AndAES_256 (family layout) - NOT readable by Java Jasypt
// ════════════════════════════════════════════════════════════════════════════

// JasyptStrongEncryptor encrypts with AES-256-CBC and a key derived with
// PBKDF2-HMAC-SHA256. It is stronger than JasyptEncryptor and is shared with
// the other libraries of the GoCrypt family.
//
// It is NOT compatible with Java Jasypt. The name follows Jasypt's
// PBEWithHmacSHA256AndAES_256, but the layout differs: this type derives the
// IV from PBKDF2 and writes base64(salt || ciphertext), while Java Jasypt uses
// a random IV and writes base64(salt || iv || ciphertext). Neither side can
// read the other's values, and decrypting a Java value here can return
// corrupted text instead of an error. Use JasyptEncryptor when Java is involved.
//
// The ciphertext is not authenticated: "HmacSHA256" is only the PBKDF2
// function. A wrong password is caught by the padding check most of the time,
// not always.
//
// Example:
//
//	enc, _ := gocrypt.NewJasyptStrongEncryptor("myPassword")
//	enc, _ := gocrypt.NewJasyptStrongEncryptor("myPassword",
//	    gocrypt.WithStrongIterations(5000),
//	)
type JasyptStrongEncryptor struct {
	password   string
	iterations int
	saltSize   int
}

// JasyptStrongOption is a functional option for JasyptStrongEncryptor
type JasyptStrongOption func(*JasyptStrongEncryptor)

// WithStrongIterations sets the iteration count
func WithStrongIterations(iterations int) JasyptStrongOption {
	return func(e *JasyptStrongEncryptor) {
		e.iterations = iterations
	}
}

// WithStrongSaltSize sets the salt size
func WithStrongSaltSize(size int) JasyptStrongOption {
	return func(e *JasyptStrongEncryptor) {
		e.saltSize = size
	}
}

// NewJasyptStrongEncryptor creates a new encryptor using PBKDF2-HMAC-SHA256 and
// AES-256-CBC in the family layout. Java Jasypt cannot read its output; see
// JasyptStrongEncryptor.
func NewJasyptStrongEncryptor(password string, opts ...JasyptStrongOption) (*JasyptStrongEncryptor, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	e := &JasyptStrongEncryptor{
		password:   password,
		iterations: 1000,
		saltSize:   16,
	}

	for _, opt := range opts {
		opt(e)
	}

	return e, nil
}

// Encrypt encrypts using AES-256-CBC with PBKDF2-HMAC-SHA256
func (e *JasyptStrongEncryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyValue
	}

	// Generate random salt
	salt := make([]byte, e.saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key using PBKDF2 (32 bytes for AES-256 + 16 bytes for IV)
	derived := pbkdf2Key([]byte(e.password), salt, e.iterations, 48)
	key := derived[:32]
	iv := derived[32:48]

	// Create AES cipher
	block, err := newAES(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	// PKCS7 padding
	plaintextBytes := []byte(plaintext)
	padded := pkcs7Pad(plaintextBytes, block.BlockSize())

	// CBC encryption
	mode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(padded))
	mode.CryptBlocks(ciphertext, padded)

	// Combine salt + ciphertext
	combined := append(salt, ciphertext...)
	return base64.StdEncoding.EncodeToString(combined), nil
}

// EncryptWithPrefix encrypts and wraps with ENC(...) prefix
func (e *JasyptStrongEncryptor) EncryptWithPrefix(plaintext string) (string, error) {
	encrypted, err := e.Encrypt(plaintext)
	if err != nil {
		return "", err
	}
	return EncPrefix + encrypted + EncSuffix, nil
}

// Decrypt decrypts data encrypted by JasyptStrongEncryptor or by the same mode
// of another family library. It cannot decrypt Java Jasypt values.
func (e *JasyptStrongEncryptor) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", ErrEmptyValue
	}

	combined, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(combined) < e.saltSize+16 {
		return "", ErrInvalidJasyptData
	}

	salt := combined[:e.saltSize]
	ciphertext := combined[e.saltSize:]

	// Derive key using PBKDF2
	derived := pbkdf2Key([]byte(e.password), salt, e.iterations, 48)
	key := derived[:32]
	iv := derived[32:48]

	// Create AES cipher
	block, err := newAES(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	if len(ciphertext)%block.BlockSize() != 0 {
		return "", ErrInvalidJasyptData
	}

	// CBC decryption
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// Remove PKCS7 padding
	unpadded, err := pkcs7Unpad(plaintext)
	if err != nil {
		return "", ErrDecryptionFailed
	}

	return string(unpadded), nil
}

// DecryptPrefixed decrypts a value with ENC(...) prefix
func (e *JasyptStrongEncryptor) DecryptPrefixed(value string) (string, error) {
	value = strings.TrimSpace(value)

	if !strings.HasPrefix(value, EncPrefix) || !strings.HasSuffix(value, EncSuffix) {
		return "", ErrInvalidEncFormat
	}

	encrypted := value[len(EncPrefix) : len(value)-len(EncSuffix)]
	return e.Decrypt(encrypted)
}

// DecryptAllInString decrypts all ENC(...) values in a string
func (e *JasyptStrongEncryptor) DecryptAllInString(input string) (string, error) {
	var lastErr error

	result := encPattern.ReplaceAllStringFunc(input, func(match string) string {
		decrypted, err := e.DecryptPrefixed(match)
		if err != nil {
			lastErr = err
			return match
		}
		return decrypted
	})

	return result, lastErr
}

// DecryptMap decrypts all ENC(...) values in a map
func (e *JasyptStrongEncryptor) DecryptMap(config map[string]string) (map[string]string, error) {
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

// PKCS7 padding (for AES with 16-byte blocks)
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	return append(data, padText...)
}

func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}

	padding := int(data[len(data)-1])
	if padding > len(data) || padding > 16 {
		return nil, errors.New("invalid padding")
	}

	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}

	return data[:len(data)-padding], nil
}
