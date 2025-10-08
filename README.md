# RO Toolkit

[![Go Version](https://img.shields.io/badge/Go-1.25.1-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-GPL%20v3-blue.svg)](LICENSE)
[![Test Coverage](https://img.shields.io/badge/coverage-71.9%25-brightgreen.svg)](https://github.com/zhaori96/ro-toolkit)

Modern, cross-platform Go library and toolkit for Ragnarok Online resource management.

## 🎯 Features

### Core Library (Production Ready)
- ✅ **GRF Archive** - Full read/write support with encryption (DES + MIXCRYPT)
  - Open, extract, list, search with wildcards
  - Create new GRF files, add files and directories
  - Archive statistics and metadata
- ✅ **SPR Format** - Complete sprite parser (v1.0-2.1)
  - Indexed8 and BGRA32 images
  - RLE decompression
  - PNG export
- ✅ **ACT Format** - Animation parser (v2.0-2.5)
  - Actions, frames, layers with transformations
  - Frame rendering with scale, mirror, color tint
  - Anchor points support

### CLI Tools
- **grf-tool** - GRF operations (list, extract, info)
- **sprite-tool** - Sprite operations (convert, extract, info)
- **grf-create** - Create GRF archives from files/directories

### Additional Features
- 🎨 **Zero Dependencies** - Uses only Go standard library
- 🚀 **High Performance** - Efficient algorithms and memory usage
- 🔒 **Full Encryption** - DES and MIXCRYPT support (100% compatibility)
- 📦 **Well Documented** - Comprehensive GoDoc for all public APIs
- ✅ **Well Tested** - 71.9% test coverage with unit tests
- 🌍 **Cross-Platform** - Works on Windows, Linux, and macOS

## 📦 Installation

### As a Library

```bash
go get github.com/zhaori96/ro-toolkit
```

### CLI Tools

```bash
# Install all tools
go install github.com/zhaori96/ro-toolkit/cmd/grf-tool@latest
go install github.com/zhaori96/ro-toolkit/cmd/sprite-tool@latest
```

Or build from source:

```bash
git clone https://github.com/zhaori96/ro-toolkit.git
cd ro-toolkit
make install
```

## 🚀 Quick Start

### Using as a Library

#### Example 1: Reading GRF Archives

```go
package main

import (
    "fmt"
    "log"

    "github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
    // Open GRF archive
    archive, err := grf.Open("data.grf")
    if err != nil {
        log.Fatal(err)
    }
    defer archive.Close()

    // Get archive statistics
    info := archive.GetInfo()
    fmt.Printf("Files: %d\n", info.FileCount)
    fmt.Printf("Compressed: %.2f MB\n", float64(info.TotalSizeCompressed)/1024/1024)
    fmt.Printf("Encrypted: %d files\n", info.EncryptedFiles)

    // Search for files with wildcards
    sprites := archive.Find("sprite/npc/*.spr")
    fmt.Printf("Found %d NPC sprites\n", len(sprites))

    // Extract a specific file
    data, err := archive.Extract("sprite/npc/1_m_01.spr")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Extracted %d bytes\n", len(data))
}
```

#### Example 2: Working with Sprites

```go
package main

import (
    "log"
    "os"

    "github.com/zhaori96/ro-toolkit/pkg/grf"
    "github.com/zhaori96/ro-toolkit/pkg/spr"
    "github.com/zhaori96/ro-toolkit/pkg/act"
)

func main() {
    // Open archive and extract sprite files
    archive, _ := grf.Open("data.grf")
    defer archive.Close()

    sprData, _ := archive.Extract("sprite/npc/1_m_01.spr")
    actData, _ := archive.Extract("sprite/npc/1_m_01.act")

    // Decode sprite and animation
    sprite, _ := spr.Decode(sprData)
    anim, _ := act.Decode(actData)

    // Export first frame to PNG
    f, _ := os.Create("output.png")
    defer f.Close()
    sprite.ExportPNG(0, f)

    // Or render an animated frame
    img, _ := anim.Render(sprite, 0, 0)
    // Use img (image.Image) as needed
}
```

#### Example 3: Creating GRF Archives

```go
package main

import (
    "log"
    "os"

    "github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
    // Create a new GRF writer
    writer := grf.NewWriter(grf.Version0x200)

    // Add files
    writer.Add("data\\readme.txt", []byte("Hello, RO!"))

    // Add directory recursively
    writer.AddDirectory("assets/", "data\\")

    // Save to file
    f, _ := os.Create("custom.grf")
    defer f.Close()
    if _, err := writer.WriteTo(f); err != nil {
        log.Fatal(err)
    }
}
```

#### Example 4: Parsing Item Database

```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/zhaori96/ro-toolkit/pkg/itemdb"
)

func main() {
    data, err := os.ReadFile("item_db.txt")
    if err != nil {
        log.Fatal(err)
    }

    db, err := itemdb.Parse(data)
    if err != nil {
        log.Fatal(err)
    }

    if item, ok := db.GetByAegisName("Red_Potion"); ok {
        fmt.Printf("ID %d — %s\n", item.ID, item.Name)
    }

    fmt.Printf("Total items: %d\n", db.Count())
}
```

### Using CLI Tools

```bash
# GRF operations
grf-tool info data.grf                           # Show archive info
grf-tool list data.grf                           # List all files
grf-tool extract data.grf "sprite/npc/1_m_01.spr" output.spr  # Extract file

# Sprite operations
sprite-tool info sprite.spr                      # Show sprite info
sprite-tool convert sprite.spr output.png        # Convert to PNG
sprite-tool extract sprite.spr 0 frame0.png      # Extract specific frame

# Create GRF archives
grf-create output.grf file1.txt file2.txt        # From individual files
grf-create output.grf --dir assets/ data\\       # From directory

# Palette operations
pal-tool info palette.pal                        # Show palette metadata
pal-tool get palette.pal 42                      # Read color at index 42
pal-tool set palette.pal 0 255 0 0 255           # Update color (RGBA)
```

## 📚 Documentation

- **[API Reference](https://pkg.go.dev/github.com/zhaori96/ro-toolkit)** - Complete GoDoc documentation
- **[File Format Specifications](docs/formats/)** - Detailed format specs
- **[GRF Encryption](docs/GRF-ENCRYPTION.md)** - Encryption implementation details
- **[Examples](examples/)** - Working code examples
- **[Architecture](ARCHITECTURE.md)** - Project structure and design decisions
- **[Contributing](CONTRIBUTING.md)** - How to contribute to the project

### Test Coverage

| Scope    | Coverage |
|----------|----------|
| Overall  | 81.9%    |
| pkg/grf  | 82.1%    |
| pkg/spr  | 82.7%    |
| pkg/act  | 76.3%    |
| pkg/pal  | 100.0%   |
| pkg/itemdb | 99.0%  |
| pkg/str  | 69.7%    |

## 🛠️ Development

### Requirements

- Go 1.25.1 or higher
- Make (optional, for convenience)

### Building

```bash
# Build all
make build

# Run tests
make test

# Run linter
make lint

# Install tools locally
make install
```

### Project Structure

```
ro-toolkit/
├── pkg/              # Importable packages
│   ├── grf/         # GRF archive handling
│   ├── spr/         # Sprite format
│   ├── act/         # Animation format
│   ├── pal/         # Palette handling
│   └── itemdb/      # Item database
├── cmd/             # CLI tools
│   ├── grf-tool/    # GRF operations
│   └── sprite-tool/ # Sprite operations
└── examples/        # Usage examples
```

## 🤝 Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### How to Contribute

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the GNU General Public License v3.0 - see the [LICENSE](LICENSE) file for details.

## 🌟 Acknowledgments

- rAthena community for game server support
- Original GRF Editor developers for format documentation
- Ragnarok Online community for keeping the game alive

## 📞 Contact

- GitHub Issues: [Issues](https://github.com/zhaori96/ro-toolkit/issues)
- Discussions: [Discussions](https://github.com/zhaori96/ro-toolkit/discussions)

## 🗺️ Roadmap

### ✅ Completed (v0.1.0)
- [x] Project setup and architecture
- [x] GRF format support (read/write)
- [x] GRF encryption (DES + MIXCRYPT)
- [x] SPR format support (v1.0-2.1)
- [x] ACT format support (v2.0-2.5)
- [x] CLI tools (grf-tool, sprite-tool, grf-create)
- [x] Comprehensive GoDoc documentation
- [x] ExtractMultiple APIs with progress callbacks
- [x] PAL (palette) format support
- [x] Item database parser
- [x] Unit tests (81.9% coverage)

### 🚧 In Progress (Sprint 4)
- [ ] Release polish and packaging for v0.1.0

### 📋 Planned (Future)
- [ ] Map formats (RSW/GAT/GND)
- [ ] 3D model support (RSM)
- [ ] Effect files (STR)
- [ ] Lua script decompilation (LUB)
- [ ] GUI applications (separate repositories)

## ⭐ Star History

If you find this project useful, please consider giving it a star!

---

**Made with ❤️ for the Ragnarok Online community**
