# GoCrypt 🔐

[![CI](https://github.com/farizfadian/gocrypt/actions/workflows/ci.yml/badge.svg)](https://github.com/farizfadian/gocrypt/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/farizfadian/gocrypt)](https://goreportcard.com/report/github.com/farizfadian/gocrypt)
[![Release](https://img.shields.io/github/v/release/farizfadian/gocrypt?include_prereleases)](https://github.com/farizfadian/gocrypt/releases)

**Jasypt-like encryption library for Go** - Encrypt your application configuration with the familiar `ENC(...)` pattern used in Spring Boot applications.

> **Made with ❤️ from Claude AI for Golang developers who need Jasypt**

---

## 🎯 Why GoCrypt?

If you're coming from Java/Spring Boot world and miss Jasypt's simplicity for encrypting configuration values, GoCrypt is for you! It provides:

- ✅ **Familiar `ENC(...)` pattern** - Just like Jasypt in Spring Boot
- ✅ **Multiple encryption algorithms** - From legacy Jasypt compatibility to modern AES-256-GCM
- ✅ **Zero external dependencies** - Only uses Go standard library
- ✅ **Easy migration** - Decrypt existing Jasypt values from Java applications
- ✅ **CLI tool included** - Encrypt/decrypt from command line
- ✅ **Framework integrations** - Ready-to-use examples for Go-Gin, and more

---

## 📦 Installation

```bash
go get github.com/farizfadian/gocrypt
```

---

## 🚀 Quick Start

### Basic Encryption/Decryption

```go
package main

import (
    "fmt"
    "github.com/farizfadian/gocrypt"
)

func main() {
    // Create encryptor with password
    enc, _ := gocrypt.NewEncryptor("mySecretPassword")

    // Encrypt
    encrypted, _ := enc.EncryptWithPrefix("db_password_123")
    fmt.Println(encrypted) // Output: ENC(base64encodedvalue...)

    // Decrypt
    decrypted, _ := enc.DecryptPrefixed(encrypted)
    fmt.Println(decrypted) // Output: db_password_123
}
```

### Loading Encrypted Configuration

```go
// .env file:
// DATABASE_HOST=localhost
// DATABASE_PASSWORD=ENC(AbCdEf123456...)

loader, _ := gocrypt.NewConfigLoader(os.Getenv("GOCRYPT_PASSWORD"))
config, _ := loader.LoadEnvFile(".env")

fmt.Println(config["DATABASE_PASSWORD"]) // Output: actual_password
```

---

## 🔐 Encryption Algorithms

GoCrypt provides three encryption algorithms for different use cases:

| Encryptor | Algorithm | Security | Use Case |
|-----------|-----------|----------|----------|
| `NewEncryptor` | AES-256-GCM | ⭐⭐⭐⭐⭐ | **Recommended** for new projects |
| `NewJasyptStrongEncryptor` | PBEWithHmacSHA256AndAES_256 | ⭐⭐⭐⭐ | Jasypt strong compatibility |
| `NewJasyptEncryptor` | PBEWithMD5AndDES | ⭐⭐ | Legacy Jasypt compatibility |

### Choose the Right Algorithm

```go
// ═══════════════════════════════════════════════════════════════════════════
// RECOMMENDED: For new Go projects
// ═══════════════════════════════════════════════════════════════════════════
enc, _ := gocrypt.NewEncryptor(password)

// ═══════════════════════════════════════════════════════════════════════════
// For compatibility with Java Jasypt (default algorithm)
// ═══════════════════════════════════════════════════════════════════════════
enc, _ := gocrypt.NewJasyptEncryptor(password)

// ═══════════════════════════════════════════════════════════════════════════
// For compatibility with Java Jasypt (strong encryption)
// ═══════════════════════════════════════════════════════════════════════════
enc, _ := gocrypt.NewJasyptStrongEncryptor(password)
```

---

## 📖 Usage Guide

### 1. Configuration Files

#### .env File
```env
# config.env
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_PASSWORD=ENC(AbCdEf123456...)
API_KEY=ENC(XyZ789...)
```

```go
loader, _ := gocrypt.NewConfigLoader(os.Getenv("GOCRYPT_PASSWORD"))
config, _ := loader.LoadEnvFile("config.env")
fmt.Println(config["DATABASE_PASSWORD"]) // decrypted value
```

#### YAML File
```yaml
# config.yaml
database:
  host: localhost
  password: ENC(AbCdEf123456...)
```

```go
config, _ := loader.LoadYAML("config.yaml")
```

#### JSON File
```go
var config struct {
    Database struct {
        Password string `json:"password"`
    } `json:"database"`
}
loader.LoadJSON("config.json", &config)
```

### 2. Set to Environment Variables

```go
loader, _ := gocrypt.NewConfigLoader(password)
loader.SetToEnv(".env")  // Load and set all values

// Now use os.Getenv()
dbPassword := os.Getenv("DATABASE_PASSWORD")
```

### 3. Decrypt Map

```go
config := map[string]string{
    "host":     "localhost",
    "password": "ENC(encrypted_value)",
}

decrypted, _ := enc.DecryptMap(config)
fmt.Println(decrypted["password"]) // plaintext
```

### 4. Decrypt All in String

```go
input := `
DATABASE_HOST=localhost
DATABASE_PASSWORD=ENC(encrypted_value)
API_KEY=ENC(another_encrypted_value)
`

decrypted, _ := enc.DecryptAllInString(input)
```

### 5. Check if Value is Encrypted

```go
if gocrypt.IsEncrypted(value) {
    decrypted, _ := enc.DecryptPrefixed(value)
}
```

---

## 🔧 Framework Integration

### Go-Gin

```go
package main

import (
    "os"
    "github.com/gin-gonic/gin"
    "github.com/farizfadian/gocrypt"
)

func main() {
    // Load encrypted config
    password := os.Getenv("GOCRYPT_PASSWORD")
    enc, _ := gocrypt.NewEncryptor(password)
    
    // Decrypt database password
    dbPassword := os.Getenv("DATABASE_PASSWORD")
    if gocrypt.IsEncrypted(dbPassword) {
        dbPassword, _ = enc.DecryptPrefixed(dbPassword)
    }
    
    // Use decrypted password for database connection
    // db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    r := gin.Default()
    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })
    r.Run()
}
```

See [examples/gin-integration](examples/gin-integration) for a complete CRUD example.

### With Viper

```go
import (
    "github.com/spf13/viper"
    "github.com/farizfadian/gocrypt"
)

func loadConfig() {
    viper.SetConfigFile("config.yaml")
    viper.ReadInConfig()

    enc, _ := gocrypt.NewEncryptor(os.Getenv("GOCRYPT_PASSWORD"))

    // Decrypt specific values
    password := viper.GetString("database.password")
    if gocrypt.IsEncrypted(password) {
        decrypted, _ := enc.DecryptPrefixed(password)
        viper.Set("database.password", decrypted)
    }
}
```

---

## 💻 CLI Tool

### Build

```bash
cd cmd/gocrypt-cli
go build -o gocrypt-cli

# Or install globally
go install github.com/farizfadian/gocrypt/cmd/gocrypt-cli@latest
```

### Usage

```bash
# Encrypt a value
gocrypt-cli encrypt -p mySecret -v "database_password"
# Output: ENC(base64value...)

# Decrypt a value
gocrypt-cli decrypt -p mySecret -v "ENC(base64value...)"
# Output: database_password

# Encrypt all values in a file
gocrypt-cli encrypt-file -p mySecret -i .env.plain -o .env.encrypted

# Decrypt all values in a file
gocrypt-cli decrypt-file -p mySecret -i .env.encrypted -o .env.plain

# Use Jasypt-compatible algorithm
gocrypt-cli encrypt -p mySecret -v "secret" --jasypt

# Use environment variable for password
export GOCRYPT_PASSWORD=mySecret
gocrypt-cli encrypt -v "secret_value"
```

---

## ☕ Java Jasypt Compatibility

### ⚠️ Important: Compatibility Matrix

```
┌─────────────────────────────────────────────────────────────────┐
│            ENCRYPT WITH → DECRYPT WITH                      │
├─────────────────────────────────────────────────────────────────┤
│ Java Jasypt (default)  → NewJasyptEncryptor       ✅ YES   │
│ Java Jasypt (strong)   → NewJasyptStrongEncryptor ✅ YES   │
│ Java Jasypt (default)  → NewEncryptor             ❌ NO    │
│ NewEncryptor           → Java Jasypt              ❌ NO    │
│ NewEncryptor           → NewEncryptor             ✅ YES   │
│ NewJasyptEncryptor     → Java Jasypt              ✅ YES   │
│ RustCrypt JasyptEnc    → NewJasyptEncryptor       ✅ YES   │
└─────────────────────────────────────────────────────────────────┘
```

### Scenario 1: Migrate from Java (Decrypt existing ENC values)

```go
// Your Java application.properties has:
// db.password=ENC(xxxFromJavaxxx)

// In Go, use JasyptEncryptor (NOT NewEncryptor!)
enc, _ := gocrypt.NewJasyptEncryptor(samePasswordAsJava)
decrypted, _ := enc.DecryptPrefixed("ENC(xxxFromJavaxxx)")  // ✅ Works!
```

### Scenario 2: Go & Java Share Same Config

```go
// Use JasyptEncryptor so both Go and Java can read
enc, _ := gocrypt.NewJasyptEncryptor(sharedPassword)
encrypted, _ := enc.EncryptWithPrefix("sharedSecret")

// This ENC(...) value can be decrypted by:
// - Go: using NewJasyptEncryptor
// - Java: using Jasypt library
```

### Scenario 3: New Go Project (No Java)

```go
// Use NewEncryptor for better security
enc, _ := gocrypt.NewEncryptor(password)
encrypted, _ := enc.EncryptWithPrefix("mySecret")

// ⚠️ This CANNOT be decrypted by Java Jasypt!
// Only use if you don't need Java compatibility
```

### For Jasypt Strong Encryption

If Java uses `PBEWITHHMACSHA256ANDAES_256`:

```go
enc, _ := gocrypt.NewJasyptStrongEncryptor(password,
    gocrypt.WithStrongIterations(1000), // match Java config
)
decrypted, _ := enc.DecryptPrefixed(encryptedValue)
```

### Migration from Jasypt to GoCrypt

```go
// 1. Decrypt using Jasypt-compatible encryptor
jasyptEnc, _ := gocrypt.NewJasyptEncryptor(oldPassword)
plaintext, _ := jasyptEnc.DecryptPrefixed(oldEncryptedValue)

// 2. Re-encrypt using GoCrypt (AES-256-GCM)
newEnc, _ := gocrypt.NewEncryptor(newPassword)
newEncrypted, _ := newEnc.EncryptWithPrefix(plaintext)
```

---

## ⚙️ Advanced Configuration

### Custom Options

```go
// GoCrypt (AES-256-GCM)
enc, _ := gocrypt.NewEncryptor(password,
    gocrypt.WithIterations(50000),  // default: 10000
    gocrypt.WithSaltSize(32),       // default: 16
    gocrypt.WithKeySize(32),        // 32 = AES-256
)

// Jasypt Compatible
enc, _ := gocrypt.NewJasyptEncryptor(password,
    gocrypt.WithJasyptIterations(2000), // default: 1000
)

// Jasypt Strong
enc, _ := gocrypt.NewJasyptStrongEncryptor(password,
    gocrypt.WithStrongIterations(5000),
    gocrypt.WithStrongSaltSize(32),
)
```

---

## 🛡️ Security

### Algorithm Comparison

| Algorithm | Cipher | Key Derivation | Auth | Security |
|-----------|--------|----------------|------|----------|
| GoCrypt Default | AES-256-GCM | PBKDF2-SHA256 | AEAD | ✅ Strong |
| Jasypt Strong | AES-256-CBC | PBKDF2-SHA256 | HMAC | ✅ Good |
| Jasypt Default | DES-CBC | PBKDF1-MD5 | None | ⚠️ Legacy |

### Best Practices

1. **Never hardcode passwords** - Use environment variables
2. **Rotate passwords regularly**
3. **Use strong passwords** (minimum 16 characters)
4. **Store encrypted config in version control**, not plaintext
5. **Use `NewEncryptor` for new projects** - More secure than Jasypt

---

## 📚 API Reference

### Encryptor (AES-256-GCM)

```go
func NewEncryptor(password string, opts ...Option) (*Encryptor, error)

func (e *Encryptor) Encrypt(plaintext string) (string, error)
func (e *Encryptor) EncryptWithPrefix(plaintext string) (string, error)
func (e *Encryptor) Decrypt(encoded string) (string, error)
func (e *Encryptor) DecryptPrefixed(value string) (string, error)
func (e *Encryptor) DecryptAllInString(input string) (string, error)
func (e *Encryptor) DecryptMap(config map[string]string) (map[string]string, error)

func IsEncrypted(value string) bool
```

### JasyptEncryptor (PBEWithMD5AndDES)

```go
func NewJasyptEncryptor(password string, opts ...JasyptOption) (*JasyptEncryptor, error)
// Same methods as Encryptor
```

### JasyptStrongEncryptor (PBEWithHmacSHA256AndAES_256)

```go
func NewJasyptStrongEncryptor(password string, opts ...JasyptStrongOption) (*JasyptStrongEncryptor, error)
// Same methods as Encryptor
```

### ConfigLoader

```go
func NewConfigLoader(password string, opts ...Option) (*ConfigLoader, error)
func (c *ConfigLoader) LoadEnvFile(filepath string) (map[string]string, error)
func (c *ConfigLoader) LoadYAML(filepath string) (map[string]string, error)
func (c *ConfigLoader) LoadJSON(filepath string, out interface{}) error
func (c *ConfigLoader) SetToEnv(filepath string) error
```

---

## 📁 Project Structure

```
gocrypt/
├── gocrypt.go              # Core AES-256-GCM encryption
├── jasypt_compat.go        # Jasypt compatibility layer
├── config_loader.go        # Config file loader
├── gocrypt_test.go         # Unit tests
├── jasypt_compat_test.go   # Jasypt compatibility tests
├── go.mod
├── LICENSE
├── README.md
├── CLAUDE.md               # Development context for Claude AI
├── cmd/
│   └── gocrypt-cli/
│       └── main.go         # CLI tool
└── examples/
    ├── basic/
    │   └── main.go         # Basic usage examples
    └── gin-integration/
        ├── main.go         # Go-Gin CRUD example
        └── .env.example
```

---

## 🧪 Testing

```bash
# Run all tests
go test -v ./...

# Run with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...
```

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 🔗 Related Projects

- [PyCrypt](https://github.com/farizfadian/pycrypt) - Jasypt-like encryption for Python
- [NodeCrypt](https://github.com/farizfadian/nodecrypt) - Jasypt-like encryption for Node.js
- [PHPCrypt](https://github.com/farizfadian/phpcrypt) - Jasypt-like encryption for PHP
- [RustCrypt](https://github.com/farizfadian/rustcrypt) - Jasypt-like encryption for Rust
- [Jasypt](http://www.jasypt.org/) - Original Java library

---

## 🙏 Acknowledgments

- Inspired by [Jasypt](http://www.jasypt.org/) - Java Simplified Encryption
- Built for the Go community who migrated from Java/Spring Boot

---

<p align="center">
  <b>An idea from <a href="https://github.com/farizfadian">Fariz</a> and made with ❤️ by <a href="https://claude.ai">Claude AI</a> for Golang developers who need Jasypt.</b>
</p>
