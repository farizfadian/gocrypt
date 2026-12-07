# Contributing to GoCrypt

First off, thank you for considering contributing to GoCrypt! 🎉

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Pull Request Process](#pull-request-process)
- [Style Guidelines](#style-guidelines)

---

## Code of Conduct

This project and everyone participating in it is governed by our commitment to providing a welcoming and inclusive environment. Please be respectful and constructive in all interactions.

---

## How Can I Contribute?

### 🐛 Reporting Bugs

Before creating bug reports, please check existing issues. When creating a bug report, include:

- **Clear title** describing the issue
- **Steps to reproduce** the behavior
- **Expected behavior** vs **actual behavior**
- **Go version** (`go version`)
- **Operating system** and architecture
- **Code samples** if applicable

### 💡 Suggesting Features

Feature requests are welcome! Please include:

- **Clear description** of the feature
- **Use case** - why would this be useful?
- **Possible implementation** approach (optional)

### 🔧 Pull Requests

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`go test -v .`)
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

---

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/gocrypt.git
cd gocrypt

# Add upstream remote
git remote add upstream https://github.com/farizfadian/gocrypt.git

# Install dependencies (none required - zero dependencies!)
go mod download

# Run tests (the library and its tests are the root package)
go test -v .

# Build CLI
cd cmd/gocrypt-cli
go build -o gocrypt-cli
```

### Running Tests

```bash
# Run all tests
go test -v .

# Run with coverage
go test -cover .

# Run with race detection
go test -race .

# Run benchmarks
go test -bench=. .

# Vet the library and the CLI
go vet . ./cmd/...
```

`go test ./...` fails from the repository root: it also tries to build `examples/gin-integration`,
which imports Gin, and this module has no dependencies. CI leaves `examples/` out as well.

---

## Pull Request Process

1. **Update documentation** if you're changing functionality
2. **Add tests** for new features
3. **Run all tests** and ensure they pass
4. **Update CHANGELOG.md** with your changes
5. **Follow the style guidelines** below

### PR Title Format

```
type: short description

Examples:
feat: add support for TOML config files
fix: handle empty password error correctly
docs: update README with new examples
test: add tests for DecryptMap function
```

### Types

- `feat` - New feature
- `fix` - Bug fix
- `docs` - Documentation only
- `test` - Adding or updating tests
- `refactor` - Code refactoring
- `perf` - Performance improvement
- `chore` - Maintenance tasks

---

## Style Guidelines

### Go Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Run `go vet` to check for issues
- Use meaningful variable names
- Add comments for exported functions

```go
// Good
func (e *Encryptor) EncryptWithPrefix(plaintext string) (string, error) {
    // Implementation
}

// Bad
func (e *Encryptor) EWP(p string) (string, error) {
    // Implementation
}
```

### Commit Messages

- Use present tense ("Add feature" not "Added feature")
- Use imperative mood ("Move cursor to..." not "Moves cursor to...")
- Keep first line under 72 characters
- Reference issues when applicable

```
feat: add YAML nested structure support

- Add recursive parsing for nested YAML
- Update config_loader.go with new method
- Add tests for nested structures

Fixes #123
```

---

## Questions?

Feel free to open an issue with your question or reach out to the maintainers.

---

Made with ❤️ from Claude AI for Golang developers who need Jasypt
