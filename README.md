# Typing Trainer

A lightweight, terminal-based typing trainer CLI application built with Go and tview. Practice and improve your typing speed and accuracy with progressive difficulty levels and support for multiple languages including RTL (right-to-left) scripts.

## Demo

![Demo](docs/demo.gif)

## Features

- 🚀 **Fast & Lightweight**: Single binary with no runtime dependencies
- 🎯 **Progressive Difficulty**: Four levels from finger-pair training to complex text
  - **Beginner**: Finger pair training (e.g., fj, dk, ru) for building muscle memory
  - **Easy**: Common, simple words for basic typing practice
  - **Medium**: Moderate complexity words
  - **Hard**: Complex words with punctuation
- 🌍 **Multi-Language Support**: English, Hebrew, Russian (with RTL rendering for Hebrew)
- 📊 **Real-Time Feedback**: Color-coded characters (green/red), yellow position highlighting, live statistics
- ⌨️ **Terminal-Based**: Works in any modern terminal emulator
- 🔄 **Session Management**: ESC to view statistics, Ctrl+C to exit, seamless training loops

## Requirements

- Go 1.21 or higher
- Modern terminal with 256-color support
- For RTL languages: Terminal with Unicode support

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/siarheistsiapanau/typing-trainer.git
cd typing-trainer

# Build the application
go build -o typing-trainer ./cmd/typing-trainer

# Run
./typing-trainer
```

### Using go install

```bash
go install github.com/siarheistsiapanau/typing-trainer/cmd/typing-trainer@latest
```

## Development

### Project Structure

```
typing-trainer/
├── cmd/
│   └── typing-trainer/     # Application entry point
├── internal/
│   ├── ui/                 # Terminal UI components
│   │   ├── app.go          # Main application
│   │   ├── formatter.go    # Text formatting with colors
│   │   ├── rtl_handler.go  # RTL text direction handling
│   │   ├── status_bar.go   # Real-time statistics bar
│   │   ├── difficulty_menu.go  # Difficulty selection UI
│   │   └── results_screen.go   # Session results display
│   ├── session/            # Session management
│   ├── textgen/            # Text generation for all languages
│   └── stats/              # Statistics calculation (WPM, accuracy)
├── docs/                   # Documentation
│   ├── prd.md              # Product Requirements
│   └── architecture.md     # Technical Architecture
├── go.mod
├── go.sum
└── README.md
```

### Building

```bash
# Build for current platform
go build ./cmd/typing-trainer

# Build with version information
go build -ldflags="-X main.Version=v1.0.0 -X main.CommitSHA=$(git rev-parse HEAD)" ./cmd/typing-trainer

# Cross-compile for different platforms
GOOS=linux GOARCH=amd64 go build -o dist/typing-trainer-linux-amd64 ./cmd/typing-trainer
GOOS=darwin GOARCH=arm64 go build -o dist/typing-trainer-darwin-arm64 ./cmd/typing-trainer
GOOS=windows GOARCH=amd64 go build -o dist/typing-trainer-windows-amd64.exe ./cmd/typing-trainer
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with race detector
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Development Tools

```bash
# Format code
go fmt ./...
goimports -w .

# Lint code
golangci-lint run

# Tidy dependencies
go mod tidy
```

## Usage

### Basic Usage

```bash
# Run the typing trainer
./typing-trainer

# Follow the on-screen prompts:
# 1. Select language (English/Hebrew/Russian)
# 2. Select difficulty (Beginner/Easy/Medium/Hard)
# 3. Select text length (25/50/75/100 words or patterns)
# 4. Start typing!
```

### Keyboard Controls

- **Type**: Practice by typing the displayed text
- **ESC**: Show statistics and results (if progress > 0), otherwise exit
- **Ctrl+C**: Exit application immediately
- Session automatically advances to results when complete
- After results, automatically returns to difficulty menu after 5 seconds

## Architecture

This project follows a modular architecture with clear separation of concerns:

- **UI Layer**: tview-based terminal interface
- **Session Management**: Handles typing sessions and state
- **Text Generation**: Generates training texts based on difficulty and language
- **Statistics**: Real-time calculation of accuracy, speed, and errors
- **Internationalization**: RTL language support with Unicode BiDi algorithm

For detailed architecture documentation, see [`docs/architecture.md`](docs/architecture.md).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Roadmap

### Completed MVP Features
- [x] Project setup and structure
- [x] Split-pane UI (reference text / user input)
- [x] Character input handling
- [x] Session results display with auto-timer
- [x] Color-coded feedback (green/red for correct/incorrect)
- [x] Yellow position highlighting (current character)
- [x] Real-time statistics (WPM, accuracy, progress)
- [x] Four difficulty levels (Beginner/Easy/Medium/Hard)
- [x] Multi-language support (English/Hebrew/Russian)
- [x] RTL text direction support for Hebrew
- [x] Word wrapping for long text
- [x] ESC key for viewing statistics mid-session
- [x] Beginner level with finger-pair training patterns

### Future Enhancements
- [ ] Persistent progress tracking
- [ ] Historical WPM charts and trends
- [ ] Custom text import from files
- [ ] Additional languages (Arabic, Persian, etc.)
- [ ] Configuration file support
- [ ] Themes and color customization
- [ ] Backspace support (optional practice mode)

## Documentation

- [Product Requirements Document (PRD)](docs/prd.md)
- [Technical Architecture](docs/architecture.md)

## Acknowledgments

- Built with [tview](https://github.com/rivo/tview) - Terminal UI library
- Uses [tcell](https://github.com/gdamore/tcell) for terminal handling
- BiDi support via [golang.org/x/text](https://pkg.go.dev/golang.org/x/text)

## Support

If you encounter any issues or have questions:
- Open an issue on GitHub
- Check the documentation in the `docs/` directory
- Review the architecture document for technical details

---

**Happy Typing!** 🎉⌨️
