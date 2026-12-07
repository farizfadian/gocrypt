package gocrypt

import (
	"testing"
)

func TestJasyptEncryptDecrypt(t *testing.T) {
	enc, err := NewJasyptEncryptor("mySecretPassword")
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
		{"unicode", "こんにちは"},
		{"connection string", "jdbc:mysql://localhost:3306/mydb"},
		{"json", `{"user":"admin","pass":"secret"}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := enc.Encrypt(tc.plaintext)
			if err != nil {
				t.Fatalf("Encrypt failed: %v", err)
			}

			if encrypted == tc.plaintext {
				t.Error("Encrypted should not equal plaintext")
			}

			decrypted, err := enc.Decrypt(encrypted)
			if err != nil {
				t.Fatalf("Decrypt failed: %v", err)
			}

			if decrypted != tc.plaintext {
				t.Errorf("Mismatch: got %q, want %q", decrypted, tc.plaintext)
			}
		})
	}
}

func TestJasyptEncryptWithPrefix(t *testing.T) {
	enc, _ := NewJasyptEncryptor("password123")

	plaintext := "myDatabasePassword"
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
		t.Errorf("Mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestJasyptWrongPassword(t *testing.T) {
	// PBEWithMD5AndDES is CBC with padding and no authentication tag, so the
	// padding check is the only thing that can notice a wrong password.
	wrong, _ := NewJasyptEncryptor("wrongPassword")

	// A stored value makes that check repeatable, because the salt is part of
	// the value. This is the Java Jasypt 1.9.3 value for "hello" from
	// interop_test.go; with this wrong password its padding is always invalid.
	if _, err := wrong.Decrypt("bLk+V1kO4Fe2jbl60zTdMg=="); err == nil {
		t.Error("Decryption with wrong password should fail")
	}

	// With a fresh random salt, a little under 1% of wrong-password attempts
	// pass the padding check by chance and return garbage with no error.
	// Requiring an error here made this test fail at random. What must never
	// come back is the plaintext.
	enc, _ := NewJasyptEncryptor("correctPassword")
	encrypted, _ := enc.Encrypt("secret")
	if got, err := wrong.Decrypt(encrypted); err == nil && got == "secret" {
		t.Error("Decryption with wrong password returned the plaintext")
	}
}

func TestJasyptDecryptMap(t *testing.T) {
	enc, _ := NewJasyptEncryptor("mapPassword")

	encPass, _ := enc.EncryptWithPrefix("dbPassword123")
	encKey, _ := enc.EncryptWithPrefix("apiKey456")

	config := map[string]string{
		"host":     "localhost",
		"port":     "3306",
		"password": encPass,
		"api_key":  encKey,
	}

	decrypted, err := enc.DecryptMap(config)
	if err != nil {
		t.Fatalf("DecryptMap failed: %v", err)
	}

	if decrypted["host"] != "localhost" {
		t.Error("host should remain unchanged")
	}

	if decrypted["password"] != "dbPassword123" {
		t.Errorf("password decryption failed: got %q", decrypted["password"])
	}

	if decrypted["api_key"] != "apiKey456" {
		t.Errorf("api_key decryption failed: got %q", decrypted["api_key"])
	}
}

func TestJasyptDecryptAllInString(t *testing.T) {
	enc, _ := NewJasyptEncryptor("stringPassword")

	enc1, _ := enc.EncryptWithPrefix("user123")
	enc2, _ := enc.EncryptWithPrefix("pass456")

	input := "username=" + enc1 + "\npassword=" + enc2

	result, err := enc.DecryptAllInString(input)
	if err != nil {
		t.Fatalf("DecryptAllInString failed: %v", err)
	}

	expected := "username=user123\npassword=pass456"
	if result != expected {
		t.Errorf("Mismatch:\ngot:  %q\nwant: %q", result, expected)
	}
}

func TestJasyptWithCustomIterations(t *testing.T) {
	enc, err := NewJasyptEncryptor("password", WithJasyptIterations(2000))
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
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
		t.Errorf("Mismatch: got %q, want %q", decrypted, plaintext)
	}
}

// ════════════════════════════════════════════════════════════════════════════
// Tests for JasyptStrongEncryptor (PBEWithHmacSHA256AndAES_256)
// ════════════════════════════════════════════════════════════════════════════

func TestJasyptStrongEncryptDecrypt(t *testing.T) {
	enc, err := NewJasyptStrongEncryptor("mySecretPassword")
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
		{"long text", "This is a much longer text for testing AES-256 encryption."},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := enc.Encrypt(tc.plaintext)
			if err != nil {
				t.Fatalf("Encrypt failed: %v", err)
			}

			decrypted, err := enc.Decrypt(encrypted)
			if err != nil {
				t.Fatalf("Decrypt failed: %v", err)
			}

			if decrypted != tc.plaintext {
				t.Errorf("Mismatch: got %q, want %q", decrypted, tc.plaintext)
			}
		})
	}
}

func TestJasyptStrongWithPrefix(t *testing.T) {
	enc, _ := NewJasyptStrongEncryptor("strongPassword")

	plaintext := "sensitiveData"
	encrypted, err := enc.EncryptWithPrefix(plaintext)
	if err != nil {
		t.Fatalf("EncryptWithPrefix failed: %v", err)
	}

	if !IsEncrypted(encrypted) {
		t.Error("Should be in ENC(...) format")
	}

	decrypted, err := enc.DecryptPrefixed(encrypted)
	if err != nil {
		t.Fatalf("DecryptPrefixed failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestJasyptStrongWithOptions(t *testing.T) {
	enc, _ := NewJasyptStrongEncryptor("password",
		WithStrongIterations(5000),
		WithStrongSaltSize(32),
	)

	plaintext := "test"
	encrypted, _ := enc.Encrypt(plaintext)
	decrypted, _ := enc.Decrypt(encrypted)

	if decrypted != plaintext {
		t.Errorf("Mismatch with options: got %q, want %q", decrypted, plaintext)
	}
}

// ════════════════════════════════════════════════════════════════════════════
// Benchmark tests
// ════════════════════════════════════════════════════════════════════════════

func BenchmarkJasyptEncrypt(b *testing.B) {
	enc, _ := NewJasyptEncryptor("benchmarkPassword")
	plaintext := "benchmark test value"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Encrypt(plaintext)
	}
}

func BenchmarkJasyptDecrypt(b *testing.B) {
	enc, _ := NewJasyptEncryptor("benchmarkPassword")
	encrypted, _ := enc.Encrypt("benchmark test value")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Decrypt(encrypted)
	}
}

func BenchmarkJasyptStrongEncrypt(b *testing.B) {
	enc, _ := NewJasyptStrongEncryptor("benchmarkPassword")
	plaintext := "benchmark test value"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Encrypt(plaintext)
	}
}
