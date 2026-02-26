# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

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
