package gocrypt

import "testing"

// Decrypt-only tests against values produced by OTHER implementations.
//
// The round-trip tests in this package cannot notice a mistake that GoCrypt
// makes on both the encrypt and the decrypt side. The values below were
// produced outside GoCrypt, so they pin the byte layouts that Java Jasypt
// (for JasyptEncryptor) and the other family libraries depend on.
//
// Do NOT regenerate a value to make a failing test pass. A failure here means
// GoCrypt's behaviour changed, and every library tested against GoCrypt is
// affected.
//
// How the values were produced (2026-11-19, Windows 11, amd64). Passwords and
// plaintexts are the constants below; every value was decrypted successfully
// by its own producer before it was stored.
//
//	Java Jasypt 1.9.3 on JDK 25.0.2 (jasypt-1.9.3.jar from Maven Central):
//
//	    StandardPBEStringEncryptor e = new StandardPBEStringEncryptor();
//	    e.setAlgorithm("PBEWithMD5AndDES"); // every other setting at its default
//	    e.setPassword(password);
//	    e.encrypt(plaintext);
//
//	Java Jasypt 1.9.3 "strong" (used only by the negative test):
//
//	    e.setAlgorithm("PBEWITHHMACSHA256ANDAES_256");
//	    e.setIvGenerator(new RandomIvGenerator());
//
//	Plain JDK 25.0.2, no Jasypt:
//
//	    key = SecretKeyFactory "PBKDF2WithHmacSHA256", 10000 iterations, 256 bit
//	    Cipher "AES/GCM/NoPadding", 12-byte nonce, 128-bit tag
//	    output = base64(salt[16] || nonce[12] || ciphertext+tag)
//
//	RustCrypt 1.0.0 CLI, built from its commit 22594c7:
//
//	    rustcrypt encrypt -p <password> -v <plaintext> --no-prefix
//	    rustcrypt encrypt -p <password> -v <plaintext> --no-prefix --jasypt
//	    rustcrypt encrypt -p <password> -v <plaintext> --no-prefix --jasypt-strong
const (
	interopPassword = "gocrypt-interop-2026"
	// "pässwörd-密码-2026" in precomposed (NFC) form.
	interopUnicodePassword = "pässwörd-密码-2026"

	interopShort   = "hello"
	interopLong    = "postgres://app:s3cret@db.example.com:5432/appdb?sslmode=require"
	interopUnicode = "Selamat pagi, dunia 🌏 — こんにちは"
)

type foreignValue struct {
	name      string
	password  string
	plaintext string
	encoded   string // base64, without the ENC(...) wrapper
}

type foreignDecrypter interface {
	Decrypt(encoded string) (string, error)
	DecryptPrefixed(value string) (string, error)
}

func checkForeignValues(t *testing.T, newDecrypter func(password string) (foreignDecrypter, error), values []foreignValue) {
	t.Helper()

	for _, v := range values {
		v := v
		t.Run(v.name, func(t *testing.T) {
			dec, err := newDecrypter(v.password)
			if err != nil {
				t.Fatalf("failed to create encryptor: %v", err)
			}

			got, err := dec.Decrypt(v.encoded)
			if err != nil {
				t.Fatalf("Decrypt failed: %v", err)
			}
			if got != v.plaintext {
				t.Errorf("Decrypt mismatch: got %q, want %q", got, v.plaintext)
			}

			got, err = dec.DecryptPrefixed(EncPrefix + v.encoded + EncSuffix)
			if err != nil {
				t.Fatalf("DecryptPrefixed failed: %v", err)
			}
			if got != v.plaintext {
				t.Errorf("DecryptPrefixed mismatch: got %q, want %q", got, v.plaintext)
			}
		})
	}
}

// NewJasyptEncryptor must read values written by real Java Jasypt
// (PBEWithMD5AndDES) and by the --jasypt mode of another family library.
func TestInteropJasyptEncryptorReadsForeignValues(t *testing.T) {
	newDecrypter := func(password string) (foreignDecrypter, error) {
		return NewJasyptEncryptor(password)
	}

	checkForeignValues(t, newDecrypter, []foreignValue{
		{"jasypt-1.9.3/short", interopPassword, interopShort,
			"bLk+V1kO4Fe2jbl60zTdMg=="},
		{"jasypt-1.9.3/long", interopPassword, interopLong,
			"QDPboSFHRMdmVZD4cVl9Z8InHVXS4XLnlODULyz61jNvl+uMqBrQNC9//Lbl3jE+fTUClyseDhwKVSuKU1wZb/p1BrhZ1gKT"},
		{"jasypt-1.9.3/non-ascii-plaintext", interopPassword, interopUnicode,
			"T0yzzpHytyPDg7e6i3xGr6UxLt98RbLnZPTC1reL8P7noIGprl/YMc1Oq3p2GkxYIHW4KU7yP6A="},
		{"jasypt-1.9.3/non-ascii-password", interopUnicodePassword, interopShort,
			"i3J5UP0KLn9Cj4Z0IcpmUQ=="},
		{"jasypt-1.9.3/non-ascii-password-and-plaintext", interopUnicodePassword, interopUnicode,
			"uJnSfLb3ikiQm4gsyJ+crNBz9If1815Su8+eVQlKZsBr8Y2N8d0aBuZLbtcJwCu13mHjp4Atdy4="},
		{"rustcrypt-1.0.0/short", interopPassword, interopShort,
			"tpIqK9vBAHYLus3JVC93Pg=="},
		{"rustcrypt-1.0.0/non-ascii-password-and-plaintext", interopUnicodePassword, interopUnicode,
			"PgWy6ewoGuth0sARgTYaLGYD0zsFOKgkBrZ6CqKb4Kym4DgmxEaEmLiQMIPu0Fmb6miE1c2zL3s="},
	})
}

// NewEncryptor (the default mode) must read values written by plain JDK code
// and by the default mode of another family library.
func TestInteropEncryptorReadsForeignValues(t *testing.T) {
	newDecrypter := func(password string) (foreignDecrypter, error) {
		return NewEncryptor(password)
	}

	checkForeignValues(t, newDecrypter, []foreignValue{
		{"jdk-25/short", interopPassword, interopShort,
			"xuNJ9W8ldvk8sywcVgDrtaUE27sTAWBp0ViUdv5ZACUgMV7YT0GaeIfNHF4kabe5XA=="},
		{"jdk-25/long", interopPassword, interopLong,
			"LcaXqqM6QDUsdkuN8QIUZz+P0/6oaYyyJ+CXFpNryjlo/r+eCk7r+bGKLAeOrpRLmjvrGnduVsae8629uBl4zsYrP/1SGPMfQswhrxF2cXklmD0h46Sgla0uoZHStmBxyXDOZxok9ENE6tE="},
		{"jdk-25/non-ascii-plaintext", interopPassword, interopUnicode,
			"cGuLbXM5LqIpKHLXNFwA9Cjz5fiRIUKJsDC6TCO+iTsoDHxCJU47/+tyfs41/Pe3+L/sjsm133qGcwv3GNx+KfnRuFD3Zvxm+q5aA7E3Y7UE/1iGPJIqPQ=="},
		{"jdk-25/non-ascii-password-and-plaintext", interopUnicodePassword, interopUnicode,
			"SmTjvNHY5cTN1JX+3188QgPnRQ7BElfOE/Q67db3xzMqvSokkrBatH/+5AJBpxyHyqrAuGa/aSfLSQPtEUT2q6adU7vi45yEKMa0GJlIEIcfkM4+kC8djA=="},
		{"rustcrypt-1.0.0/short", interopPassword, interopShort,
			"65ATjl9OBAeeKHV8GpKMZ6zLGg0yw15cJG0JDkibF9zX3IV3+IOD8IbTMgi9SAmBCQ=="},
		{"rustcrypt-1.0.0/long", interopPassword, interopLong,
			"Bd/u7aLx3c1+DJeSAu8BJ53+TOzwljQssbFk2lmMz0tAXXy7CaCkZAABLk4gIqxJFi7hXPob2OzVVjevuPkc33oBPj4p6vLhfZRP9UgCC83kWtO9JEAA5WibJhnVPmYIqXLlo0HL7KpZd58="},
		{"rustcrypt-1.0.0/non-ascii-plaintext", interopPassword, interopUnicode,
			"ha5wWEDG8bitp97cISMj7T3vVsntNUmklXvOesGMfCDGDlCMyQAX9x+rIUptvcfe+UiE5YR8BqUlR/qFlzv+sPjAdgxOJhZUSyeLhf5JJtNYnJr0+P00bQ=="},
		{"rustcrypt-1.0.0/non-ascii-password-and-plaintext", interopUnicodePassword, interopUnicode,
			"voO2OzwnPJseDksXmzODk446NhuS4U+VrRot0Tlif1UfXMXrwOS/6OlEJ2XeAaBD3AF/ufuNSSTpwmCGYGOVj9ngUx4CT3zca/MCh+F57DcOg0z2b7SBKQ=="},
	})
}

// NewJasyptStrongEncryptor must read values written by the --jasypt-strong
// mode of another family library.
func TestInteropJasyptStrongEncryptorReadsFamilyValues(t *testing.T) {
	newDecrypter := func(password string) (foreignDecrypter, error) {
		return NewJasyptStrongEncryptor(password)
	}

	checkForeignValues(t, newDecrypter, []foreignValue{
		{"rustcrypt-1.0.0/short", interopPassword, interopShort,
			"hL4owWsvRHQit+4kZ0f0k/ObG/vOQSCRbMeM6c0Zq2A="},
		{"rustcrypt-1.0.0/long", interopPassword, interopLong,
			"G9xNezIeCJO8/LsfC2ZHG5LH8ZEMWVwJbDspcbuG0n22zepi/O0gfoL6Cvmf2809aKs7IwtmXUKwH1PVNil4vUSdYEVQQSkchWrY1qGIPAI="},
		{"rustcrypt-1.0.0/non-ascii-plaintext", interopPassword, interopUnicode,
			"Cm5FXazto7ku5xJK8WsD9F1ZruU4mnIO1lfereaIQPqykd5pZWv+AUoDCIuIW1EvjX13gdepWkAb2rQXHIN9YQ=="},
		{"rustcrypt-1.0.0/non-ascii-password-and-plaintext", interopUnicodePassword, interopUnicode,
			"888i/77BW9z4KgIIdhoH3x+Zq9Ci4M9WpD43yJf/RrMyCePGc2KoZSwyjFIKSPp0PALnXnX9czm7Hf6DSpeYOQ=="},
	})
}

// NewJasyptStrongEncryptor is NOT Java Jasypt's PBEWITHHMACSHA256ANDAES_256.
// Java Jasypt writes salt || random IV || ciphertext; GoCrypt and the family
// derive the IV from PBKDF2 and write salt || ciphertext. These values come
// from real Java Jasypt, and GoCrypt must not claim to have read them.
//
// If this test starts failing because the layout was changed on purpose,
// update the compatibility tables in README.md at the same time.
func TestInteropJasyptStrongEncryptorIsNotJavaJasypt(t *testing.T) {
	values := []foreignValue{
		{"jasypt-1.9.3-strong/short", interopPassword, interopShort,
			"poCOwC1mkni8McAgTM8ym22OHkN79JW+kra0hi4/IWNS1aYkGIZTAb0qVVSemM3R"},
		{"jasypt-1.9.3-strong/long", interopPassword, interopLong,
			"g+XszwMkYEFegKx1wVW4dsiHElwfgm3fsmjt5F3Mqe1rv2XvmPA1dP6PmnP2dxSCdub1Tf37t6A4x6CYMGExabUI+fql8yQ38s0GNKId7yACWdNegfBCrLGWcpmwoSUy"},
	}

	for _, v := range values {
		v := v
		t.Run(v.name, func(t *testing.T) {
			enc, err := NewJasyptStrongEncryptor(v.password)
			if err != nil {
				t.Fatalf("failed to create encryptor: %v", err)
			}

			got, err := enc.Decrypt(v.encoded)
			if err == nil && got == v.plaintext {
				t.Fatalf("a Java Jasypt strong value was decrypted correctly; the documented incompatibility no longer holds")
			}
			// Today this returns corrupted text and no error: the Java IV is
			// taken for the first ciphertext block.
			t.Logf("Decrypt returned err=%v, %d bytes (plaintext is %d bytes)", err, len(got), len(v.plaintext))
		})
	}
}
