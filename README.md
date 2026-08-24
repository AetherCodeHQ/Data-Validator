# 🔧 Data Validator

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v2.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Tool tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`cli` `utilities` `golang` `io`

---

## What is Data-Validator?

**Data-Validator** is a CLI tool built with Go for fast, offline-capable operations.

## Features

- ✅ `min()` — Min
- ✅ Formatted output
- ✅ Streaming file processing
- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Data-Validator.git
cd Data-Validator

# Build
go build -o data-validator .

# Run
./data-validator Usage: data-validator <data-file>
```

### Or directly with `go run`:
```bash
go run main.go Usage: data-validator <data-file>
```

## Usage

```bash
# Basic usage
./data-validator Usage: data-validator <data-file>

# With flags
./data-validator Usage: data-validator <data-file> value Usage: data-validator <data-file>
```

### Example Output

```
$ ./data-validator Usage: data-validator <data-file>
Usage: data-validator <data-file>
Error:
Data Validation Report
```

## Project Structure

```
Data-Validator/
  main.go          # Entry point (68 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
