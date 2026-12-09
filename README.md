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
- ✅ **Easy migration** - `NewJasyptEncryptor` (PBEWithMD5AndDES) reads and writes values Java Jasypt can use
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
| `NewJasyptStrongEncryptor` | PBEWithHmacSHA256AndAES_256 (family layout) | ⭐⭐⭐⭐ | Shared with the family only (Java Jasypt cannot read it) |
| `NewJasyptEncryptor` | PBEWithMD5AndDES | ⭐⭐ | Legacy Jasypt compatibility (the only mode Java Jasypt can read) |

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
// Stronger, for sharing with the other family libraries only
// (Java Jasypt cannot read it)
// ═══════════════════════════════════════════════════════════════════════════
enc, _ := gocrypt.NewJasyptStrongEncryptor(password)
```

An `ENC(...)` value does not record which algorithm made it. Decrypt with the same
constructor (or the same CLI flag: none, `--jasypt` or `--jasypt-strong`) that encrypted it,
in every language.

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
fmt.Println(config["password"]) // decrypted value; the key is "password", not "database.password"
```

`LoadYAML` is a small line-based reader, not a full YAML parser. Nested keys come back under
their own name (`host`, `password`), the section line becomes an empty `database` entry, and
two sections that use the same key name overwrite each other. Keep key names unique in the file.

#### JSON File
```go
var config struct {
    Database struct {
        Password string `json:"password"`
    } `json:"database"`
}
loader.LoadJSON("config.json", &config)
```

> **`ConfigLoader` only decrypts `NewEncryptor` (AES-256-GCM) values.** It does not decrypt values made by
> `NewJasyptEncryptor`, `NewJasyptStrongEncryptor` or Java Jasypt. For such a value, `LoadEnvFile`,
> `LoadYAML` and `SetToEnv` return an error, and `LoadJSON` leaves the literal `ENC(...)` string in place
> without an error. For Jasypt values, read the file yourself and call `DecryptMap` or `DecryptPrefixed` on
> a `NewJasyptEncryptor`.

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
┌──────────────────────────────────────────────────────────────────────┐
│               ENCRYPT WITH → DECRYPT WITH                            │
├──────────────────────────────────────────────────────────────────────┤
│ Java Jasypt (default)    → NewJasyptEncryptor        ✅ YES          │
│ NewJasyptEncryptor       → Java Jasypt (default)     ✅ YES          │
│ Java Jasypt (strong)     → NewJasyptStrongEncryptor  ❌ NO (1)       │
│ NewJasyptStrongEncryptor → Java Jasypt (strong)      ❌ NO (1)       │
│ Java Jasypt (default)    → NewEncryptor              ❌ NO           │
│ NewEncryptor             → Java Jasypt               ❌ NO           │
│ NewEncryptor             → NewEncryptor              ✅ YES          │
│ RustCrypt (any mode)     → GoCrypt (same mode)       ✅ YES          │
│ GoCrypt (any mode)       → RustCrypt (same mode)     ✅ YES          │
│ JavaCrypt (any mode)     → GoCrypt (same mode)       ✅ YES          │
│ GoCrypt (any mode)       → JavaCrypt (same mode)     ✅ YES          │
└──────────────────────────────────────────────────────────────────────┘
```

**(1)** `NewJasyptStrongEncryptor` uses the family layout `base64(salt ‖ ciphertext)`, with the IV derived
from PBKDF2. Java Jasypt's `PBEWITHHMACSHA256ANDAES_256` (which needs an IV generator, normally
`RandomIvGenerator`) writes `base64(salt ‖ random IV ‖ ciphertext)`. Both use the same key derivation, but
their layouts differ, so neither can read the other's values. Decrypting a Java value with
`NewJasyptStrongEncryptor` can even return corrupted text instead of an error. To share values with Java,
use `NewJasyptEncryptor`. Changing to Java's layout would have to be a coordinated change across the whole
family.

### Which mode can who read

| Mode | Constructor | CLI flag | Other family libraries (same mode) | Java Jasypt |
|------|-------------|----------|------------------------------------|-------------|
| Default | `NewEncryptor` | *(none)* | ✅ | ❌ |
| Jasypt | `NewJasyptEncryptor` | `--jasypt` | ✅ | ✅ `PBEWithMD5AndDES`, Jasypt's default algorithm |
| Strong | `NewJasyptStrongEncryptor` | `--jasypt-strong` | ✅ | ❌ |

The default and strong modes are family-only. `--jasypt` is the only mode real Java Jasypt reads. The
family column is the shared design; the next section lists which pairs were actually run.

From Java, the family library is [JavaCrypt](https://github.com/farizfadian/javacrypt): it reads and
writes all three modes. Java Jasypt itself still reads only `--jasypt`.

An `ENC(...)` value does not record its mode, so both sides must use the same constructor or flag. With
the wrong one, decryption fails, or in the unauthenticated modes it can return corrupted text.

### What has actually been run

Only the rows below were executed (Windows 11, amd64) with the GoCrypt v1.0.0 code, on 2026-11-19 unless
a row gives another date. A matching layout on paper is not a test.

| Counterpart | Mode | Result |
|-------------|------|--------|
| Java Jasypt 1.9.3 (JDK 25.0.2), `PBEWithMD5AndDES`, default settings | `NewJasyptEncryptor`, both directions | ✅ including non-ASCII plaintext and a non-ASCII password |
| Java Jasypt 1.9.3 (JDK 25.0.2), `PBEWITHHMACSHA256ANDAES_256` + `RandomIvGenerator` | `NewJasyptStrongEncryptor`, both directions | ❌ neither side reads the other |
| Java Jasypt 1.9.3 (JDK 25.0.2), both algorithms above | `NewEncryptor` → Jasypt | ❌ Jasypt cannot read the default mode |
| JDK 25.0.2 only (`PBKDF2WithHmacSHA256` + `AES/GCM/NoPadding`) | `NewEncryptor`, both directions | ✅ including non-ASCII plaintext and a non-ASCII password |
| RustCrypt 1.0.0 (built from its commit `22594c7`) | all three modes, both directions | ✅ including non-ASCII plaintext and a non-ASCII password |
| JavaCrypt 1.0.0 (release jar, JDK 25.0.2), run on 2026-12-08 | all three modes, both directions | ✅ with an ASCII password and ASCII plaintext |
| NodeCrypt, PyCrypt, PHPCrypt | any | not run from this repository; the family matrix below covers them |

`interop_test.go` stores values produced by Java Jasypt, plain JDK code and RustCrypt, and decrypts
them on every test run.

The family also keeps a shared compatibility matrix,
[crypt-family-compat](https://github.com/farizfadian/crypt-family-compat). It installs every family
library from its published release, verifies each download, and lets every library decrypt what
every other one writes, in GitHub Actions on Linux. GoCrypt v1.0.1 is pinned
there as the reference. Its run of 2026-12-09 (UTC), with GoCrypt 1.0.1, PyCrypt 1.0.2, NodeCrypt
1.0.1, PHPCrypt 1.0.1, RustCrypt 1.0.1 and JavaCrypt 1.0.0, had no failing cell. See that repository
for the current results.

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
// Only use it if Java Jasypt never has to read the value
// (from Java, the family library JavaCrypt can read it)
```

### Strong Mode Is Not for Java

`NewJasyptStrongEncryptor` is named after Jasypt's `PBEWITHHMACSHA256ANDAES_256`, but it writes the
family layout, not Java's (see note (1) above). Use it to share values between family libraries:

```go
enc, _ := gocrypt.NewJasyptStrongEncryptor(password,
    gocrypt.WithStrongIterations(1000), // every reader must use the same value
)
decrypted, _ := enc.DecryptPrefixed(encryptedValue)
```

If the value comes from Java, or a Java service must read it, use `NewJasyptEncryptor` and keep Java on
`PBEWithMD5AndDES`.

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
| Jasypt Strong | AES-256-CBC | PBKDF2-SHA256 | None (padding only) | ✅ Good |
| Jasypt Default | DES-CBC | PBKDF1-MD5 | None | ⚠️ Legacy |

Only `NewEncryptor` is authenticated. "HmacSHA256" in the strong mode's algorithm name is the PBKDF2
function that derives the key; it is not a MAC over the ciphertext. In both Jasypt modes a wrong password
is caught by the padding check most of the time, not always, and tampering is not detected.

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
├── interop_test.go         # Decrypt-only tests with values from other implementations
├── go.mod
├── LICENSE
├── README.md
├── CHANGELOG.md
├── CONTRIBUTING.md
├── SECURITY.md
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
# Run all tests (the library and its tests are the root package)
go test -v .

# Run with coverage
go test -cover .

# Run benchmarks
go test -bench=. .
```

`go test ./...` fails from the repository root: it also tries to build `examples/gin-integration`,
which imports Gin, and this module has no dependencies.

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
- [JavaCrypt](https://github.com/farizfadian/javacrypt) - Jasypt-like encryption for Java (all three family modes)
- [Jasypt](http://www.jasypt.org/) - Original Java library

---

## 🙏 Acknowledgments

- Inspired by [Jasypt](http://www.jasypt.org/) - Java Simplified Encryption
- Built for the Go community who migrated from Java/Spring Boot

---

<p align="center">
  <b>An idea from <a href="https://github.com/farizfadian">Fariz</a> and made with ❤️ by <a href="https://claude.ai">Claude AI</a> for Golang developers who need Jasypt.</b>
</p>
