# CLAUDE.md - Complete Development Context for GoCrypt

> **IMPORTANT**: This file contains ALL context needed for Claude AI to understand and work on GoCrypt.
> If you're a new Claude session or different account, READ THIS FILE FIRST.

---

## 🎯 Project Summary (TL;DR)

**GoCrypt** is a Jasypt-like encryption library for Go, part of a cross-language encryption family.

```
Owner       : Fariz Fadian (github.com/farizfadian)
Repository  : github.com/farizfadian/gocrypt
Language    : Go 1.21+
License     : MIT
Dependencies: ZERO (only Go standard library)
Created     : December 2024
```

---

## 🔗 Cross-Language Family (ALL SAME ENC() FORMAT!)

```
┌─────────────────────────────────────────────────────────────────┐
│                 Jasypt Encryption Library Family                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   🐹 GoCrypt    github.com/farizfadian/gocrypt     (Go)         │
│   🐍 PyCrypt    github.com/farizfadian/pycrypt     (Python)     │
│   📦 NodeCrypt  github.com/farizfadian/nodecrypt   (Node.js)    │
│   🐘 PHPCrypt   github.com/farizfadian/phpcrypt    (PHP)        │
│   ☕ Jasypt     jasypt.org                         (Java)       │
│                                                                  │
│   ALL USE JasyptEncryptor FOR CROSS-LANGUAGE COMPATIBILITY!    │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🏗️ BizCore Context

Fariz is building **BizCore** - a comprehensive ERP system:
- **95% Go-Gin** (Core API)
- **5% Java** (JasperReport for PDF/Excel)

Both need to read SAME encrypted config → Use `NewJasyptEncryptor`.

```go
// ✅ CORRECT for BizCore
enc, _ := gocrypt.NewJasyptEncryptor(password)

// ❌ WRONG - Java cannot read
enc, _ := gocrypt.NewEncryptor(password)
```

---

## 📁 Project Structure

```
gocrypt/
├── gocrypt.go              # Core AES-256-GCM (NewEncryptor)
├── jasypt_compat.go        # Jasypt compatibility
│   ├── NewJasyptEncryptor       # PBEWithMD5AndDES
│   └── NewJasyptStrongEncryptor # PBEWithHmacSHA256AndAES_256
├── config_loader.go        # Load .env, YAML, JSON
├── gocrypt_test.go         # Unit tests
├── jasypt_compat_test.go   # Jasypt tests
├── cmd/gocrypt-cli/        # CLI tool
└── examples/               # Usage examples
```

---

## 🔐 Three Encryptors

| Encryptor | Algorithm | Java Compatible? |
|-----------|-----------|------------------|
| `NewEncryptor` | AES-256-GCM | ❌ NO |
| `NewJasyptEncryptor` | PBEWithMD5AndDES | ✅ YES |
| `NewJasyptStrongEncryptor` | AES-256-CBC | ✅ YES |

---

## 💻 Commands

```bash
# Test
go test -v ./...

# Build CLI
cd cmd/gocrypt-cli && go build

# CLI usage
gocrypt-cli encrypt -p password -v "secret" --jasypt
```

---

## 📝 API Reference

```go
// Create
enc, _ := gocrypt.NewJasyptEncryptor(password)

// Encrypt/Decrypt
encrypted, _ := enc.EncryptWithPrefix(plaintext)  // ENC(...)
plaintext, _ := enc.DecryptPrefixed("ENC(...)")

// Batch
decryptedMap, _ := enc.DecryptMap(configMap)

// Config
loader, _ := gocrypt.NewConfigLoader(password)
config, _ := loader.LoadEnvFile(".env")
```

---

<p align="center"><b>Made with ❤️ from Claude AI</b></p>
