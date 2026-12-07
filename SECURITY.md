# Security Policy

## 🔒 Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | ✅ Yes             |
| < 1.0   | ❌ No              |

---

## 🚨 Reporting a Vulnerability

We take security seriously. If you discover a security vulnerability, please follow these steps:

### DO NOT

- ❌ Open a public GitHub issue
- ❌ Discuss the vulnerability publicly before it's fixed

### DO

1. **Email the maintainer directly** at the email listed in the GitHub profile
2. **Include the following information:**
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### What to Expect

- **Acknowledgment**: Within 48 hours
- **Initial Assessment**: Within 1 week
- **Resolution Timeline**: Depends on severity
  - Critical: 1-3 days
  - High: 1-2 weeks
  - Medium: 2-4 weeks
  - Low: Next release

---

## 🛡️ Security Best Practices

When using GoCrypt, please follow these recommendations:

### Password Management

```go
// ✅ DO: Use environment variables
password := os.Getenv("GOCRYPT_PASSWORD")

// ❌ DON'T: Hardcode passwords
password := "myHardcodedPassword"
```

### Algorithm Selection

```go
// ✅ For new projects: Use AES-256-GCM (most secure)
enc, _ := gocrypt.NewEncryptor(password)

// ⚠️ For Java Jasypt compatibility only: Use JasyptEncryptor
// Note: PBEWithMD5AndDES is considered weak
enc, _ := gocrypt.NewJasyptEncryptor(password)
```

### Iteration Count

```go
// ✅ For sensitive data: Increase iterations
enc, _ := gocrypt.NewEncryptor(password,
    gocrypt.WithIterations(100000), // Higher = more secure but slower
)
```

### Password Strength

- Minimum 16 characters recommended
- Use a mix of uppercase, lowercase, numbers, symbols
- Consider using a password manager or secret management system

---

## 🔐 Cryptographic Details

### Encryptor (AES-256-GCM)

| Property | Value |
|----------|-------|
| Algorithm | AES-256-GCM |
| Key Derivation | PBKDF2-HMAC-SHA256 |
| Default Iterations | 10,000 |
| Salt Size | 16 bytes (random) |
| Nonce Size | 12 bytes (random) |
| Authentication | GCM (AEAD) |

### JasyptEncryptor (Legacy)

| Property | Value |
|----------|-------|
| Algorithm | PBEWithMD5AndDES |
| Key Derivation | PBKDF1-MD5 |
| Default Iterations | 1,000 |
| Salt Size | 8 bytes (random) |
| **Security Note** | ⚠️ Considered weak, use only for compatibility |

### JasyptStrongEncryptor

| Property | Value |
|----------|-------|
| Algorithm | PBEWithHmacSHA256AndAES_256 (family layout) |
| Cipher | AES-256-CBC with PKCS7 padding |
| Key Derivation | PBKDF2-HMAC-SHA256 |
| Default Iterations | 1,000 |
| Salt Size | 16 bytes (random) |
| IV | Derived from PBKDF2 (not stored in the output) |
| Authentication | None (padding check only) |
| Java Jasypt | Cannot read this layout, and GoCrypt cannot read Java's (see README) |

"HmacSHA256" in the algorithm name is the PBKDF2 function that derives the key. It is not a MAC over the
ciphertext: tampering is not detected, and a wrong password is caught by the padding check most of the
time, not always. The same applies to `JasyptEncryptor`. Only `Encryptor` (AES-256-GCM) is authenticated.

---

## 📋 Security Checklist

Before deploying to production:

- [ ] Using environment variables for passwords (not hardcoded)
- [ ] Using `NewEncryptor` for new projects (not legacy algorithms)
- [ ] Configured appropriate iteration count for your security needs
- [ ] Passwords are sufficiently strong (16+ characters)
- [ ] Encrypted config files are in version control (not plaintext)
- [ ] Access to decryption passwords is properly restricted

---

Made with ❤️ from Claude AI for Golang developers who need Jasypt
