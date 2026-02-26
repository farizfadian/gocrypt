# CLAUDE.md - Complete Development Context for GoCrypt

> **IMPORTANT**: This file contains ALL context needed for Claude AI to understand and work on GoCrypt.
> If you're a new Claude session or different account, READ THIS FILE FIRST.

---

## 🎯 Project Summary (TL;DR)

**GoCrypt** is a Jasypt-like encryption library for Go, created to solve the problem of encrypting application configuration with the familiar `ENC(...)` pattern used in Java/Spring Boot.

```
Owner       : Fariz Fadian (github.com/farizfadian)
Repository  : github.com/farizfadian/gocrypt
Language    : Go 1.21+
License     : MIT
Dependencies: ZERO (only Go standard library)
Created     : December 2024
Origin      : Built with Claude AI assistance
```

---

## 🏗️ Why This Project Exists

### The Problem
Fariz is building **BizCore** - a comprehensive ERP system with:
- **95% Go-Gin** (Core API, all business logic)
- **5% Java** (JasperReport for PDF/Excel reports)

Both services need to read the SAME encrypted configuration (database passwords, API keys, etc.).

### The Solution
GoCrypt with `NewJasyptEncryptor` - allows Go and Java to share the same `ENC(...)` encrypted values with the same password.

```
┌─────────────────────────────────────────────────────────────────┐
│                      BizCore Architecture                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   Go-Gin (95%)              Java JasperReport (5%)              │
│   ┌─────────────┐           ┌─────────────┐                     │
│   │ GoCrypt     │           │ Jasypt      │                     │
│   │ NewJasypt   │           │ Library     │                     │
│   │ Encryptor   │           │             │                     │
│   └──────┬──────┘           └──────┬──────┘                     │
│          │                         │                             │
│          └────────┬────────────────┘                             │
│                   ▼                                              │
│          ┌─────────────────┐                                     │
│          │   config.env    │                                     │
│          │ DB_PASS=ENC(x)  │  ← SHARED CONFIG!                  │
│          │ API_KEY=ENC(y)  │                                     │
│          └─────────────────┘                                     │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🔐 Three Encryptors - Choose Wisely!

| Encryptor | Algorithm | Java Compatible? | When to Use |
|-----------|-----------|------------------|-------------|
| `NewEncryptor` | AES-256-GCM | ❌ NO | New Go-only projects |
| `NewJasyptEncryptor` | PBEWithMD5AndDES | ✅ YES | **BizCore uses this!** |
| `NewJasyptStrongEncryptor` | PBEWithHmacSHA256AndAES_256 | ✅ YES | Jasypt strong mode |

### ⚠️ CRITICAL for BizCore
```go
// ✅ CORRECT - BizCore must use this for Java compatibility
enc, _ := gocrypt.NewJasyptEncryptor(password)

// ❌ WRONG - Java cannot read this!
enc, _ := gocrypt.NewEncryptor(password)
```

---

## 📁 Project Structure

```
gocrypt/
├── .github/
│   └── workflows/
│       ├── ci.yml              # Test on Go 1.21/1.22/1.23 + Win/Linux/Mac
│       └── release.yml         # Auto-release 11 platform binaries
│
├── cmd/
│   └── gocrypt-cli/
│       └── main.go             # CLI tool (encrypt/decrypt/file operations)
│
├── examples/
│   ├── basic/
│   │   └── main.go             # Basic usage demo
│   └── gin-integration/
│       ├── main.go             # Go-Gin CRUD example
│       └── .env.example        # Sample config
│
├── gocrypt.go                  # Core AES-256-GCM (NewEncryptor)
├── jasypt_compat.go            # Jasypt compatibility (NewJasyptEncryptor)
├── config_loader.go            # Load .env, YAML, JSON
├── gocrypt_test.go             # Unit tests for core
├── jasypt_compat_test.go       # Unit tests for Jasypt compat
│
├── go.mod                      # Module: github.com/farizfadian/gocrypt
├── LICENSE                     # MIT
├── README.md                   # Main documentation
├── CHANGELOG.md                # Version history
├── CONTRIBUTING.md             # Contribution guide
├── SECURITY.md                 # Security policy
├── CLAUDE.md                   # THIS FILE - AI context
└── .gitignore
```

---

## 🔧 Technical Implementation Details

### PBKDF2 Key Derivation (No External Dependencies!)
We implemented PBKDF2 manually in `gocrypt.go` to avoid `golang.org/x/crypto` dependency:

```go
func pbkdf2Key(password, salt []byte, iterations, keyLen int) []byte {
    // Custom implementation using only crypto/hmac and crypto/sha256
}
```

### Jasypt PBEWithMD5AndDES Implementation
In `jasypt_compat.go`:
- Uses MD5 for key derivation (PBKDF1-style)
- DES cipher in CBC mode
- PKCS5 padding
- Salt: 8 bytes prepended to ciphertext
- Default iterations: 1000

### ENC(...) Pattern
```go
// Regex pattern
var encPattern = regexp.MustCompile(`ENC\(([^)]+)\)`)

// Format
const EncPrefix = "ENC("
const EncSuffix = ")"
```

---

## 💻 CLI Tool Usage

```bash
# Build
cd cmd/gocrypt-cli && go build -o gocrypt-cli

# Encrypt (default: AES-256-GCM)
gocrypt-cli encrypt -p password -v "secret"

# Encrypt (Jasypt compatible - for BizCore!)
gocrypt-cli encrypt -p password -v "secret" --jasypt

# Decrypt
gocrypt-cli decrypt -p password -v "ENC(xxx)"

# File operations
gocrypt-cli encrypt-file -p password -i .env.plain -o .env.encrypted
gocrypt-cli decrypt-file -p password -i .env.encrypted -o .env.plain

# Environment variable for password
export GOCRYPT_PASSWORD=mypassword
gocrypt-cli encrypt -v "secret"
```

---

## 🚀 Release Process

### CI/CD Workflow
1. Push to `main` → Runs tests on 9 combinations (3 Go versions × 3 OS)
2. Push tag `v1.0.0` → Creates GitHub Release with 11 binaries

### Supported Platforms (11 binaries)
| OS | Architectures |
|----|---------------|
| Windows | AMD64, ARM64, 386 |
| Linux | AMD64, ARM64, 386 |
| macOS | AMD64, ARM64 |
| FreeBSD | AMD64, ARM64, 386 |

### Creating a Release
```bash
git tag v1.0.0
git push origin v1.0.0
# GitHub Actions will automatically build and create release
```

---

## 🧪 Testing

```bash
# All tests
go test -v ./...

# With coverage
go test -cover ./...

# Benchmarks
go test -bench=. ./...

# Race detection
go test -race ./...
```

### Test Coverage
- `gocrypt_test.go`: 10 tests (AES-256-GCM)
- `jasypt_compat_test.go`: 14 tests (Jasypt compatibility)

---

## 📚 API Quick Reference

### Encryptor (AES-256-GCM)
```go
enc, _ := gocrypt.NewEncryptor(password)
enc, _ := gocrypt.NewEncryptor(password, gocrypt.WithIterations(50000))

encrypted, _ := enc.Encrypt(plaintext)           // Returns base64
encrypted, _ := enc.EncryptWithPrefix(plaintext) // Returns ENC(base64)
plaintext, _ := enc.Decrypt(base64)
plaintext, _ := enc.DecryptPrefixed("ENC(...)")
decryptedMap, _ := enc.DecryptMap(map[string]string{...})
decryptedStr, _ := enc.DecryptAllInString(configString)

isEnc := gocrypt.IsEncrypted(value)
```

### JasyptEncryptor (Java Compatible)
```go
enc, _ := gocrypt.NewJasyptEncryptor(password)
enc, _ := gocrypt.NewJasyptEncryptor(password, gocrypt.WithJasyptIterations(2000))
// Same methods as above
```

### ConfigLoader
```go
loader, _ := gocrypt.NewConfigLoader(password)
config, _ := loader.LoadEnvFile(".env")
config, _ := loader.LoadYAML("config.yaml")
err := loader.LoadJSON("config.json", &struct{}{})
err := loader.SetToEnv(".env")
```

---

## 🔗 Related Projects & Context

### BizCore ERP Suite
- **Repository**: Part of Fariz's larger BizCore project
- **Stack**: Angular 18 + Capacitor, Go-Gin (95%), Java JasperReport (5%)
- **Config Strategy**: Use `NewJasyptEncryptor` for shared ENC() values
- **Deployment**: SaaS + self-hosted premium with license keys

### Fariz's Development Workflow
1. Discuss concepts in Claude Chat
2. Generate comprehensive CLAUDE.md
3. Use Claude Code for implementation
4. CLAUDE.md is the bridge between Chat and Code contexts

---

## 🐛 Known Issues & Limitations

1. **YAML Loader**: Simple key-value only, not nested structures
   - For complex YAML, use external library (gopkg.in/yaml.v3)

2. **Jasypt Compatibility**: 
   - Only PBEWithMD5AndDES (default) and PBEWithHmacSHA256AndAES_256 (strong)
   - Other Jasypt algorithms need additional implementation

3. **No Key Rotation Utility**: Manual process required

---

## 🚧 Future Improvements (Ideas)

- [ ] Add nested YAML structure support
- [ ] Add key rotation utility
- [ ] Add Docker image for CLI
- [ ] Add more framework examples (Echo, Fiber, Chi)
- [ ] Add Kubernetes secrets integration
- [ ] Add HashiCorp Vault integration

---

## 📞 Contact & Links

- **Owner**: Fariz Fadian
- **GitHub**: github.com/farizfadian
- **GoCrypt Repo**: github.com/farizfadian/gocrypt

---

## 🏷️ Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0.0 | Dec 2024 | Initial release |

---

<p align="center">
  <b>An idea from <a href="https://github.com/farizfadian">Fariz</a> and made with ❤️ by <a href="https://claude.ai">Claude AI</a> for Golang developers who need Jasypt.</b>
</p>
