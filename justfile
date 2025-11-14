# Typing Trainer - Just commands

# Binary name
binary := "typing-trainer"
cmd_path := "./cmd/typing-trainer"

# Show available commands
default:
    @just --list

# Build the application
build:
    @echo "Building {{binary}}..."
    go build -o {{binary}} {{cmd_path}}
    @echo "✓ Build complete: {{binary}}"

# Run all tests
test:
    @echo "Running tests..."
    go test ./... -v
    @echo "✓ Tests complete"

# Run tests with coverage
test-cover:
    @echo "Running tests with coverage..."
    go test ./... -coverprofile=coverage.out
    go tool cover -html=coverage.out -o coverage.html
    @echo "✓ Coverage report: coverage.html"

# Build and run the application
run: build
    @echo "Starting {{binary}}..."
    ./{{binary}}

# Clean build artifacts
clean:
    @echo "Cleaning..."
    rm -f {{binary}}
    rm -f coverage.out coverage.html
    rm -rf dist/
    @echo "✓ Clean complete"

# Install dependencies
deps:
    @echo "Installing dependencies..."
    go mod download
    go mod tidy
    @echo "✓ Dependencies installed"

# Build for all platforms
build-all:
    @echo "Building for all platforms..."
    mkdir -p dist
    GOOS=linux GOARCH=amd64 go build -o dist/{{binary}}-linux-amd64 {{cmd_path}}
    GOOS=linux GOARCH=arm64 go build -o dist/{{binary}}-linux-arm64 {{cmd_path}}
    GOOS=darwin GOARCH=amd64 go build -o dist/{{binary}}-darwin-amd64 {{cmd_path}}
    GOOS=darwin GOARCH=arm64 go build -o dist/{{binary}}-darwin-arm64 {{cmd_path}}
    GOOS=windows GOARCH=amd64 go build -o dist/{{binary}}-windows-amd64.exe {{cmd_path}}
    @echo "✓ Cross-platform build complete"
    @ls -lh dist/

# Format code
fmt:
    @echo "Formatting code..."
    go fmt ./...
    @echo "✓ Code formatted"

# Run linter
lint:
    @echo "Running linter..."
    go vet ./...
    @echo "✓ Lint complete"

# Quick check (format, lint, test)
check: fmt lint test
    @echo "✓ All checks passed"

# Build with version information
build-release version:
    @echo "Building release {{version}}..."
    go build -ldflags="-X main.Version={{version}} -X main.CommitSHA=$(git rev-parse HEAD) -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o {{binary}} {{cmd_path}}
    @echo "✓ Release build complete: {{binary}} ({{version}})"
