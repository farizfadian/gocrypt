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
Status      : ✅ PUBLISHED & TESTED (v1.0.1)
Install     : go get github.com/farizfadian/gocrypt
Registry    : Go Modules (no token needed)
Release     : Auto-publish via GitHub Actions on tag push (v*)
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
│   🦀 RustCrypt  github.com/farizfadian/rustcrypt   (Rust)       │
│   ☕ JavaCrypt  github.com/farizfadian/javacrypt   (Java)       │
│   ☕ Jasypt     jasypt.org                         (Java)       │
│                                                                  │
│   JAVA JASYPT READS ONLY JasyptEncryptor. FAMILY LIBRARIES     │
│   READ EACH OTHER IN THE SAME MODE (see README for what ran).  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🏗️ Java Interop Context

Typical deployment: a Go API and a Java service (for example JasperReport for PDF/Excel) read the SAME encrypted config → Use `NewJasyptEncryptor`.

```go
// ✅ CORRECT when Java must read the value
enc, _ := gocrypt.NewJasyptEncryptor(password)

// ❌ WRONG - Java Jasypt cannot read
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
├── interop_test.go         # Decrypt-only tests with stored foreign values
├── cmd/gocrypt-cli/        # CLI tool
└── examples/               # Usage examples
```

---

## 🔐 Three Encryptors

| Encryptor | Algorithm | Java Jasypt compatible? |
|-----------|-----------|------------------|
| `NewEncryptor` | AES-256-GCM | ❌ NO |
| `NewJasyptEncryptor` | PBEWithMD5AndDES | ✅ YES |
| `NewJasyptStrongEncryptor` | AES-256-CBC (family layout) | ❌ NO (family only) |

---

## 💻 Commands

```bash
# Test
go test -v .          # not ./... (that also builds examples/gin-integration, which needs Gin)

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

---

## 📦 Publish & Release Status

| Item | Status |
|------|--------|
| Published | ✅ v1.0.1 on Go Modules (latest, 2026-12-10). v1.0.0 remains available; both write the same values |
| Install | `go get github.com/farizfadian/gocrypt` |
| CI | ✅ GitHub Actions (multi-OS, multi-Go version) |
| Release | ✅ Auto-publish on `git tag v*` + `git push origin v*` |
| Token | Not needed (Go Modules is public) |
| Cross-implementation runs | 2026-11-19: ✅ Java Jasypt 1.9.3 on JDK 25 (`--jasypt` only) · ✅ plain JDK (default mode) · ✅ RustCrypt 1.0.0 (all three modes). 2026-12-08: ✅ JavaCrypt 1.0.0 (all three modes). NodeCrypt/PyCrypt/PHPCrypt not run from this repo. See README "What has actually been run". |

### How to release a new version:
```bash
# 1. Set `const version` in cmd/gocrypt-cli/main.go to 1.x.x.
#    The release workflow does NOT take the version from the tag.
# 2. Move the CHANGELOG [Unreleased] entries under [1.x.x] - <date>.
# 3. Commit, push to main, and wait for CI to pass on that commit.
git tag -a v1.x.x -m "GoCrypt v1.x.x"
git push origin v1.x.x
# GitHub Actions auto-creates GitHub Release with multi-platform binaries
```

---

## 📋 Full Context Reference

For complete cross-language context, see:
the maintainer's private family context document (`JASYPT-MULTI-LANGUAGE-CONTEXT.md`, kept outside this repository)

---

<p align="center"><b>Made with ❤️ from Claude AI</b></p>
