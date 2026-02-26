package gocrypt

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	enc, err := NewEncryptor("mySecretPassword")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	testCases := []struct {
		name      string
		plaintext string
	}{
		{"simple", "hello"},
		{"with spaces", "hello world"},
		{"special chars", "p@$$w0rd!#$%"},
		{"unicode", "こんにちは世界"},
		{"long text", "This is a much longer text that should also work correctly with the encryption and decryption process."},
		{"json", `{"username":"admin","password":"secret123"}`},
		{"connection string", "postgresql://user:pass@localhost:5432/dbname?sslmode=disable"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := enc.Encrypt(tc.plaintext)
			if err != nil {
				t.Fatalf("Encrypt failed: %v", err)
			}

			if encrypted == tc.plaintext {
				t.Error("Encrypted value should not equal plaintext")
			}

			decrypted, err := enc.Decrypt(encrypted)
			if err != nil {
				t.Fatalf("Decrypt failed: %v", err)
			}

			if decrypted != tc.plaintext {
				t.Errorf("Decrypted value mismatch: got %q, want %q", decrypted, tc.plaintext)
			}
		})
	}
}

func TestEncryptWithPrefix(t *testing.T) {
	enc, err := NewEncryptor("password123")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	plaintext := "mysecret"
	encrypted, err := enc.EncryptWithPrefix(plaintext)
	if err != nil {
		t.Fatalf("EncryptWithPrefix failed: %v", err)
	}

	if !IsEncrypted(encrypted) {
		t.Error("Result should be in ENC(...) format")
	}

	decrypted, err := enc.DecryptPrefixed(encrypted)
	if err != nil {
		t.Fatalf("DecryptPrefixed failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Decrypted value mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestIsEncrypted(t *testing.T) {
	testCases := []struct {
		value    string
		expected bool
	}{
		{"ENC(abc123)", true},
		{"ENC()", true},
		{"ENC(some+base64/value==)", true},
		{"  ENC(with spaces)  ", true},
		{"plaintext", false},
		{"ENC missing closing", false},
		{"(ENC)reversed", false},
		{"", false},
		{"ENC", false},
	}

	for _, tc := range testCases {
		t.Run(tc.value, func(t *testing.T) {
			result := IsEncrypted(tc.value)
			if result != tc.expected {
				t.Errorf("IsEncrypted(%q) = %v, want %v", tc.value, result, tc.expected)
			}
		})
	}
}

func TestDecryptAllInString(t *testing.T) {
	enc, err := NewEncryptor("testPassword")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Create encrypted values
	enc1, _ := enc.EncryptWithPrefix("user123")
	enc2, _ := enc.EncryptWithPrefix("pass456")

	input := "username=" + enc1 + "\npassword=" + enc2

	result, err := enc.DecryptAllInString(input)
	if err != nil {
		t.Fatalf("DecryptAllInString failed: %v", err)
	}

	expected := "username=user123\npassword=pass456"
	if result != expected {
		t.Errorf("DecryptAllInString result mismatch:\ngot:  %q\nwant: %q", result, expected)
	}
}

func TestDecryptMap(t *testing.T) {
	enc, err := NewEncryptor("mapPassword")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	encryptedPass, _ := enc.EncryptWithPrefix("secretPassword")
	encryptedKey, _ := enc.EncryptWithPrefix("apiKey123")

	config := map[string]string{
		"host":     "localhost",
		"port":     "5432",
		"password": encryptedPass,
		"api_key":  encryptedKey,
	}

	decrypted, err := enc.DecryptMap(config)
	if err != nil {
		t.Fatalf("DecryptMap failed: %v", err)
	}

	if decrypted["host"] != "localhost" {
		t.Errorf("host should remain unchanged")
	}

	if decrypted["password"] != "secretPassword" {
		t.Errorf("password decryption failed: got %q", decrypted["password"])
	}

	if decrypted["api_key"] != "apiKey123" {
		t.Errorf("api_key decryption failed: got %q", decrypted["api_key"])
	}
}

func TestWrongPassword(t *testing.T) {
	enc1, _ := NewEncryptor("correctPassword")
	enc2, _ := NewEncryptor("wrongPassword")

	encrypted, _ := enc1.Encrypt("secret")

	_, err := enc2.Decrypt(encrypted)
	if err == nil {
		t.Error("Decryption with wrong password should fail")
	}
}

func TestEmptyPassword(t *testing.T) {
	_, err := NewEncryptor("")
	if err != ErrEmptyPassword {
		t.Errorf("Expected ErrEmptyPassword, got: %v", err)
	}
}

func TestEmptyValue(t *testing.T) {
	enc, _ := NewEncryptor("password")

	_, err := enc.Encrypt("")
	if err != ErrEmptyValue {
		t.Errorf("Expected ErrEmptyValue for encrypt, got: %v", err)
	}

	_, err = enc.Decrypt("")
	if err != ErrEmptyValue {
		t.Errorf("Expected ErrEmptyValue for decrypt, got: %v", err)
	}
}

func TestWithOptions(t *testing.T) {
	enc, err := NewEncryptor("password",
		WithIterations(20000),
		WithSaltSize(32),
		WithKeySize(32),
	)
	if err != nil {
		t.Fatalf("Failed to create encryptor with options: %v", err)
	}

	plaintext := "test value"
	encrypted, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	decrypted, err := enc.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Decrypted value mismatch")
	}
}

func TestDifferentEncryptionsProduceDifferentResults(t *testing.T) {
	enc, _ := NewEncryptor("password")
	plaintext := "same value"

	encrypted1, _ := enc.Encrypt(plaintext)
	encrypted2, _ := enc.Encrypt(plaintext)

	if encrypted1 == encrypted2 {
		t.Error("Same plaintext should produce different ciphertexts (due to random salt/nonce)")
	}

	// But both should decrypt to the same value
	decrypted1, _ := enc.Decrypt(encrypted1)
	decrypted2, _ := enc.Decrypt(encrypted2)

	if decrypted1 != decrypted2 || decrypted1 != plaintext {
		t.Error("Both encrypted values should decrypt to the same plaintext")
	}
}

func BenchmarkEncrypt(b *testing.B) {
	enc, _ := NewEncryptor("benchmarkPassword")
	plaintext := "benchmark test value"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Encrypt(plaintext)
	}
}

func BenchmarkDecrypt(b *testing.B) {
	enc, _ := NewEncryptor("benchmarkPassword")
	encrypted, _ := enc.Encrypt("benchmark test value")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Decrypt(encrypted)
	}
}
