# RO Toolkit

[![Go Version](https://img.shields.io/badge/Go-1.25.1-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-GPL%20v3-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/zhaori96/ro-toolkit)](https://goreportcard.com/report/github.com/zhaori96/ro-toolkit)

Modern, cross-platform toolkit for Ragnarok Online resource management.

## 🎯 Features

- **GRF Archive Support** - Read, extract, and manage GRF files
- **Sprite Handling** - Parse and convert SPR/ACT files to PNG
- **Item Database** - Parse and query item databases
- **CLI Tools** - Command-line utilities for batch operations
- **Zero Dependencies** - Uses only Go standard library
- **Cross-Platform** - Works on Windows, Linux, and macOS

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

```go
package main

import (
    "fmt"
    "log"

    "github.com/zhaori96/ro-toolkit/pkg/grf"
    "github.com/zhaori96/ro-toolkit/pkg/spr"
)

func main() {
    // Open GRF archive
    archive, err := grf.Open("data.grf")
    if err != nil {
        log.Fatal(err)
    }
    defer archive.Close()

    // Extract a sprite
    spriteData, err := archive.Extract("sprite/npc/1_m_01.spr")
    if err != nil {
        log.Fatal(err)
    }

    // Decode sprite
    sprite, err := spr.Decode(spriteData)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Sprite has %d images\n", sprite.ImageCount())
}
```

### Using CLI Tools

```bash
# List GRF contents
grf-tool list data.grf

# Extract files
grf-tool extract data.grf "sprite/npc/*.spr" -o output/

# Convert sprite to PNG
sprite-tool convert npc.spr -o output.png

# Get sprite info
sprite-tool info npc.spr
```

## 📚 Documentation

- [Getting Started Guide](docs/guides/getting-started.md)
- [API Reference](docs/api/)
- [File Format Specifications](docs/formats/)
- [Encryption Analysis](ENCRYPTION-ANALYSIS.md) - Analysis of GRF encryption
- [Examples](examples/)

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

- [x] Project setup
- [ ] GRF format support (reading)
- [ ] SPR format support
- [ ] ACT format support
- [ ] CLI tools
- [ ] GRF writing support
- [ ] Item database parser
- [ ] Map format support (RSW/GAT/GND)
- [ ] 3D model support (RSM)

## ⭐ Star History

If you find this project useful, please consider giving it a star!

---

**Made with ❤️ for the Ragnarok Online community**
