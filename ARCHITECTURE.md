# RO Toolkit - Architecture

## 📐 Project Overview

RO Toolkit is a Go library and CLI toolset for manipulating Ragnarok Online resource files.

### Key Decisions

- **Language:** Go 1.25.1
- **License:** GPL v3
- **Repository:** Single repo (monorepo) for library + CLI
- **Versioning:** Unified (library and CLI versioned together)
- **Import Path:** `github.com/zhaori96/ro-toolkit`

## 🏗️ Structure

```
ro-toolkit/
├── pkg/                    # 📦 Importable library packages
│   ├── grf/               # GRF archive handling
│   ├── spr/               # Sprite format (.spr)
│   ├── act/               # Animation format (.act)
│   ├── pal/               # Palette handling (.pal)
│   ├── itemdb/            # Item database parser
│   └── internal/          # Private shared code
│       ├── binary/        # Binary reading utilities
│       ├── compress/      # Compression (zlib)
│       └── errors/        # Common errors
│
├── cmd/                    # 🛠️ CLI applications
│   ├── grf-tool/          # GRF operations
│   └── sprite-tool/       # Sprite operations
│
├── examples/               # 📚 Usage examples
│   ├── list-grf/
│   ├── extract-sprite/
│   └── convert-spr/
│
├── testdata/              # Test files
├── docs/                  # Documentation
│   ├── formats/           # File format specs
│   ├── api/               # API documentation
│   └── guides/            # User guides
│
└── scripts/               # Build/release scripts
```

## 📦 Package Design

### pkg/grf - GRF Archive Handling

**Purpose:** Read, extract, and manage GRF archives

**Key Types:**
```go
type Archive struct {
    file    *os.File
    header  Header
    entries map[string]*Entry
}

type Header struct {
    Magic           [16]byte
    Key             [14]byte
    FileTableOffset int64
    Version         Version
}

type Entry struct {
    Name             string
    SizeCompressed   int32
    SizeDecompressed int32
    Offset           int64
}
```

**Public API:**
```go
func Open(filename string) (*Archive, error)
func (a *Archive) Close() error
func (a *Archive) List() []*Entry
func (a *Archive) Extract(filename string) ([]byte, error)
```

### pkg/spr - Sprite Format

**Purpose:** Parse and convert SPR sprite files

**Key Types:**
```go
type Sprite struct {
    Header    Header
    Images    []Image
    Palette   color.Palette
}

type Image struct {
    Width  uint16
    Height uint16
    Type   ImageType
    Pixels []byte
}
```

**Public API:**
```go
func Decode(data []byte) (*Sprite, error)
func (s *Sprite) GetImage(index int) image.Image
func (s *Sprite) ExportPNG(index int, w io.Writer) error
```

### pkg/act - Animation Format

**Purpose:** Parse ACT animation files

**Key Types:**
```go
type Animation struct {
    Header  Header
    Actions []Action
}

type Action struct {
    Frames         []Frame
    AnimationSpeed float32
}

type Frame struct {
    Layers  []Layer
    Anchors []Anchor
}

type Layer struct {
    OffsetX     int32
    OffsetY     int32
    SpriteIndex int32
    Rotation    int32
    Scale       float32
}
```

**Public API:**
```go
func Decode(data []byte) (*Animation, error)
func (a *Animation) Render(action, frame int, sprite *spr.Sprite) image.Image
```

### pkg/internal - Internal Utilities

**Not exported** - Private code shared between packages

- **binary**: Binary reading helpers
- **compress**: Zlib/RLE compression
- **errors**: Common error types

## 🔄 Data Flow

### Reading a Sprite from GRF

```
1. User calls: grf.Open("data.grf")
   ↓
2. Read GRF header (46 bytes)
   ↓
3. Parse file table (at end of file)
   ↓
4. Build entry map: map[string]*Entry
   ↓
5. User calls: archive.Extract("sprite/npc/1_m_01.spr")
   ↓
6. Find entry in map
   ↓
7. Seek to entry.Offset
   ↓
8. Read compressed data
   ↓
9. Decompress with zlib
   ↓
10. Return []byte
    ↓
11. User calls: spr.Decode(data)
    ↓
12. Parse SPR header
    ↓
13. Decode images (RLE if v2.1+)
    ↓
14. Load palette (last 1024 bytes)
    ↓
15. Return *Sprite
    ↓
16. User calls: sprite.GetImage(0)
    ↓
17. Convert to image.Image
    ↓
18. Apply palette (if Indexed8)
    ↓
19. Flip vertically (SPR is bottom-to-top)
    ↓
20. Return image.Image
```

## 🧪 Testing Strategy

### Unit Tests

Each package has `*_test.go` files:

```go
func TestGrfOpen(t *testing.T) {
    tests := []struct {
        name    string
        file    string
        wantErr bool
    }{
        {"valid grf", "testdata/valid.grf", false},
        {"invalid", "testdata/invalid.txt", true},
    }
    // ...
}
```

### Integration Tests

Examples serve as integration tests:
- They compile and run
- Demonstrate actual usage
- Can be tested with real GRF files

### Test Data

`testdata/` contains:
- Sample GRF files
- Sample SPR/ACT files
- Known-good PNG outputs

## 🚀 Build & Release

### Development

```bash
make build    # Build CLI tools
make test     # Run tests
make lint     # Run linter
```

### Release Process

1. Update version in code
2. Update CHANGELOG.md
3. Tag release: `git tag v0.0.1`
4. Push tag: `git push origin v0.0.1`
5. GitHub Actions builds and releases

## 📚 Dependencies

**Runtime:** None (stdlib only)

**Development:**
- golangci-lint (linting)
- make (build automation)

**Standard Library Packages Used:**
- `compress/zlib` - GRF decompression
- `encoding/binary` - Binary parsing
- `image` - Image handling
- `image/color` - Palette support
- `image/png` - PNG export
- `io` - I/O operations
- `os` - File operations

## 🔒 Error Handling

**Philosophy:**
- Return errors, don't panic
- Wrap errors with context
- Use custom error types for specific errors

**Example:**
```go
if err != nil {
    return fmt.Errorf("failed to read header: %w", err)
}
```

**Custom Errors:**
```go
var (
    ErrInvalidGrf     = errors.New("invalid GRF file")
    ErrUnsupportedVersion = errors.New("unsupported GRF version")
    ErrFileNotFound   = errors.New("file not found in archive")
)
```

## 🎯 Design Principles

1. **Simplicity** - Keep APIs clean and minimal
2. **Performance** - Use efficient algorithms and data structures
3. **Safety** - Validate all inputs, handle all errors
4. **Compatibility** - Support all GRF/SPR/ACT versions
5. **Documentation** - All public APIs must be documented
6. **Testing** - Aim for >80% coverage
7. **Zero Dependencies** - Use only Go stdlib

## 🔮 Future Considerations

### Planned Features

- **pkg/rsm** - 3D model support
- **pkg/rsw** - Map resource support
- **pkg/gat** - Map height data
- **pkg/str** - Effect files
- **pkg/lub** - Lua script decompilation

### Extensibility

The package structure allows easy addition of new formats:

```go
// Add new package
pkg/newformat/
    newformat.go
    header.go
    types.go
    newformat_test.go
```

### Performance Optimization

Future optimizations:
- Concurrent file extraction
- Memory-mapped I/O for large GRFs
- Caching for frequently accessed files

## 📊 Metrics

**Code Quality Targets:**
- Test Coverage: >80%
- Go Report Card: A+
- Zero critical bugs
- Documentation: 100% of public APIs

**Performance Targets:**
- GRF open: <100ms for typical files
- File extraction: <10ms for small files
- SPR decode: <5ms per sprite
- Memory: <100MB for typical usage

---

**Last Updated:** 2025-10-03
**Version:** v0.0.1
**Author:** Leonardo (zhaori96)
