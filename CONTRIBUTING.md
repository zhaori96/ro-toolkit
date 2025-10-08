# Contributing to RO Toolkit

First off, thank you for considering contributing to RO Toolkit! It's people like you that make this project better for the Ragnarok Online community.

## 🎯 Code of Conduct

This project and everyone participating in it is governed by our commitment to:
- Be respectful and inclusive
- Focus on what is best for the community
- Show empathy towards others
- Accept constructive criticism gracefully

## 🚀 How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues. When creating a bug report, include:

- **Clear title and description**
- **Steps to reproduce**
- **Expected vs actual behavior**
- **Go version and OS**
- **Sample files** (if applicable)

### Suggesting Features

Feature suggestions are tracked as GitHub issues. When suggesting a feature:

- **Use a clear and descriptive title**
- **Provide a detailed description** of the suggested feature
- **Explain why this would be useful** to most users
- **Provide examples** if possible

### Pull Requests

1. Fork the repo and create your branch from `main`
2. If you've added code, add tests
3. Ensure the test suite passes (`make test`)
4. Format your code (`make fmt`)
5. Run linter (`make lint`)
6. Update documentation if needed
7. Write a clear commit message

## 💻 Development Setup

### Prerequisites

- Go 1.25.1 or higher
- Make (optional but recommended)
- golangci-lint (for linting)

### Setup

```bash
# Clone your fork
git clone https://github.com/YOUR-USERNAME/ro-toolkit.git
cd ro-toolkit

# Add upstream remote
git remote add upstream https://github.com/zhaori96/ro-toolkit.git

# Install dependencies
make deps

# Build
make build

# Run tests
make test
```

## 📝 Coding Standards

### Go Style Guide

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Write idiomatic Go code
- Keep functions small and focused
- Use meaningful variable names

### Comments

- All exported functions, types, and constants must have comments
- Comments should explain **why**, not **what**
- Use complete sentences
- Example:

```go
// Open opens a GRF archive for reading.
// It returns an error if the file doesn't exist or isn't a valid GRF.
func Open(filename string) (*Archive, error) {
    // ...
}
```

### Error Handling

- Always check errors
- Return errors, don't panic (except in truly exceptional cases)
- Wrap errors with context using `fmt.Errorf`
- Use custom error types for specific errors

```go
if err != nil {
    return fmt.Errorf("failed to read header: %w", err)
}
```

### Testing

- Write table-driven tests when possible
- Test edge cases
- Use meaningful test names
- Aim for >80% coverage

```go
func TestGrfOpen(t *testing.T) {
    tests := []struct {
        name    string
        file    string
        wantErr bool
    }{
        {"valid grf", "testdata/valid.grf", false},
        {"invalid file", "testdata/invalid.txt", true},
        {"nonexistent", "nonexistent.grf", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := Open(tt.file)
            if (err != nil) != tt.wantErr {
                t.Errorf("Open() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

## 📦 Package Guidelines

### Naming

- Use short, lowercase package names
- Package name should be singular (e.g., `grf` not `grfs`)
- Avoid generic names like `util`, `common`, `misc`

### Dependencies

- **Prefer standard library** over external dependencies
- If external dependency is needed, discuss in an issue first
- Keep dependency count minimal

### API Design

- Keep public API minimal and clean
- Use interfaces where appropriate
- Make zero values useful when possible
- Don't export internal details

## 🔍 Review Process

1. All submissions require review
2. Maintainers will review your PR
3. Changes may be requested
4. Once approved, your PR will be merged

## 📄 Documentation

- Update README.md if needed
- Add/update API documentation
- Include code examples
- Update CHANGELOG.md

## 🎁 Recognition

Contributors will be:
- Listed in CONTRIBUTORS.md
- Credited in release notes
- Appreciated by the community!

## ❓ Questions?

Feel free to open a discussion or issue if you have questions!

---

Thank you for contributing to RO Toolkit! 🎉
