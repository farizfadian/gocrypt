# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Documentation
- **Corrected:** `NewJasyptStrongEncryptor` values cannot be read by Java Jasypt, and Java Jasypt strong
  values cannot be read by GoCrypt. The README said they could. The strong mode writes the family layout
  `salt ‖ ciphertext` with the IV derived from PBKDF2, while Java Jasypt writes
  `salt ‖ random IV ‖ ciphertext`. `NewJasyptEncryptor` (PBEWithMD5AndDES) is the only mode Java Jasypt reads.
- **Corrected:** the strong mode is not authenticated. The README listed "HMAC"; "HmacSHA256" is only the
  PBKDF2 function.
- Added a "which mode can who read" table, a note that `ENC(...)` does not record its mode, and a list of
  the interoperability checks that were actually run (Java Jasypt 1.9.3, plain JDK code, RustCrypt 1.0.0).
- Documented that `ConfigLoader` only decrypts `NewEncryptor` values.
- Added JavaCrypt, the sixth family library, to the related projects and the compatibility tables, with
  the interoperability run of 2026-12-08 (JavaCrypt 1.0.0, all three modes, both directions).
- No encryption behaviour changed.

### Tests
- Added `interop_test.go`: decrypt-only tests with stored values produced by Java Jasypt 1.9.3, plain JDK
  code and RustCrypt 1.0.0, including non-ASCII plaintext and a non-ASCII password.

### Planned
- Add more framework integration examples (Echo, Fiber, Chi)
- Add Docker image for CLI
- Add Kubernetes secrets integration example

---

## [1.0.0] - 2024-12-28

### 🎉 Initial Release

First public release of GoCrypt - Jasypt-like encryption for Go.

### Added

#### Core Features
- **AES-256-GCM Encryption** (`NewEncryptor`) - Modern, secure encryption for new projects
- **Jasypt Compatible** (`NewJasyptEncryptor`) - PBEWithMD5AndDES for Java Jasypt compatibility
- **Jasypt Strong** (`NewJasyptStrongEncryptor`) - PBEWithHmacSHA256AndAES_256

#### ENC(...) Pattern
- `ENC(base64value)` format matching Jasypt/Spring Boot
- `IsEncrypted()` helper function
- `EncryptWithPrefix()` and `DecryptPrefixed()` methods

#### Config Loaders
- `.env` file loader with auto-decryption
- Simple YAML file loader
- JSON file loader with struct mapping
- `SetToEnv()` to load config to environment variables

#### Batch Operations
- `DecryptMap()` - Decrypt all values in a map
- `DecryptAllInString()` - Decrypt all ENC(...) values in a string

#### CLI Tool
- `gocrypt-cli encrypt` - Encrypt single value
- `gocrypt-cli decrypt` - Decrypt single value
- `gocrypt-cli encrypt-file` - Encrypt all values in a file
- `gocrypt-cli decrypt-file` - Decrypt all ENC(...) values in a file
- Support for `--jasypt` and `--jasypt-strong` flags
- Support for `GOCRYPT_PASSWORD` environment variable

#### Multi-Platform Support
- Windows (AMD64, ARM64, 386)
- Linux (AMD64, ARM64, 386)
- macOS (AMD64, ARM64)
- FreeBSD (AMD64, ARM64, 386)

#### Documentation
- Comprehensive README with examples
- Go-Gin integration example
- Basic usage examples
- CLAUDE.md for AI-assisted development

#### CI/CD
- GitHub Actions for testing (Go 1.21, 1.22, 1.23)
- GitHub Actions for multi-platform releases
- Automatic checksums generation

### Security
- Zero external dependencies (only Go standard library)
- PBKDF2 key derivation with configurable iterations
- Random salt and nonce for each encryption
- Thread-safe operations

---

## Version History

| Version | Date | Highlights |
|---------|------|------------|
| 1.0.0 | 2024-12-28 | Initial release |

---

Made with ❤️ from Claude AI for Golang developers who need Jasypt
