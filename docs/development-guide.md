# Typing Trainer — Development Guide

## Document Information

| Field | Value |
|-------|-------|
| Generated | 2026-07-10 |
| Scan Level | Deep (source files read) |
| Mode | Full Rescan |

---

## Prerequisites

| Requirement | Version | Notes |
|-------------|---------|-------|
| Go | 1.25.4 (module directive; README states 1.21+) | [go.dev/dl](https://go.dev/dl/) |
| Git | Any recent | Version control |
| just | Optional | Task runner ([github.com/casey/just](https://github.com/casey/just)) |
| Terminal | 256-color support | For proper color rendering |
| Unicode support | Required for Hebrew | Terminal must render Hebrew glyphs |

---

## Environment Setup

```bash
# Clone repository
git clone https://github.com/siarheistsiapanau/typing-trainer.git
cd typing-trainer

# Download dependencies
go mod download

# Verify setup (all should be clean; 113 tests pass)
go vet ./...
go test ./...
```

No `.env` files or environment variables are required. The application is fully self-contained
with no external configuration, database, or network access.

---

## Build Commands

### Using Go directly

```bash
# Build for current platform
go build -o typing-trainer ./cmd/typing-trainer

# Build with version information (see "Version metadata" note below)
go build -ldflags="-X main.Version=v1.0.0 -X main.CommitSHA=$(git rev-parse HEAD) -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o typing-trainer ./cmd/typing-trainer

# Run directly
go run ./cmd/typing-trainer
```

### Using just (task runner)

```bash
just build                 # Build binary
just run                   # Build and run
just test                  # Run all tests (verbose)
just test-cover            # Tests with HTML coverage report
just fmt                   # go fmt ./...
just lint                  # go vet ./...
just check                 # fmt + lint + test
just clean                 # Remove binary, coverage, dist/
just deps                  # go mod download + tidy
just build-all             # Cross-compile all targets into dist/
just build-release v1.0.0  # Build with version ldflags
```

### Cross-Compilation

`just build-all` targets **five** platforms (matches the justfile exactly):

```bash
GOOS=linux   GOARCH=amd64  go build -o dist/typing-trainer-linux-amd64        ./cmd/typing-trainer
GOOS=linux   GOARCH=arm64  go build -o dist/typing-trainer-linux-arm64        ./cmd/typing-trainer
GOOS=darwin  GOARCH=amd64  go build -o dist/typing-trainer-darwin-amd64       ./cmd/typing-trainer
GOOS=darwin  GOARCH=arm64  go build -o dist/typing-trainer-darwin-arm64       ./cmd/typing-trainer
GOOS=windows GOARCH=amd64  go build -o dist/typing-trainer-windows-amd64.exe  ./cmd/typing-trainer
```

> **Version metadata note:** the `main.Version` / `main.CommitSHA` / `main.BuildTime` variables are
> populated by the ldflags above but are **not surfaced anywhere** — there is no `--version` flag
> or UI element that prints them. Wiring a version command is a good first contribution.

---

## Testing

```bash
# All tests
go test ./...

# Verbose
go test -v ./...

# Race detector
go test -race ./...

# Coverage
go test -cover ./...

# HTML coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

Tests are co-located with source using Go's `*_test.go` convention. Current state: **113 tests
pass across 5 packages** (`ui`, `session`, `stats`, `textgen`, and the `main` module test set).

| Package | Test File | Coverage Area |
|---------|-----------|---------------|
| `ui` | `app_test.go` | App orchestration & key handling |
| `ui` | `difficulty_menu_test.go` | Menu selection |
| `ui` | `formatter_test.go` | Color formatting (LTR + RTL) |
| `ui` | `input_test.go` | Input capture path (in `app.go`) |
| `ui` | `rtl_handler_test.go` | RTL detection & reversal |
| `ui` | `status_bar_test.go` | Live stats bar (incl. WPM) |
| `session` | `session_test.go` | Session lifecycle |
| `textgen` | `generator_test.go` | Text generation per language/difficulty |
| `stats` | `calculator_test.go` | Accuracy/error metrics |

---

## Code Quality

```bash
go fmt ./...          # Format
go vet ./...          # Static analysis (clean)
golangci-lint run     # Optional, if installed
go mod tidy           # Tidy module deps
```

---

## Project Conventions

- **Package layout:** standard Go layout with `cmd/` (entry) and `internal/` (private packages).
- **Visibility:** everything is under `internal/`; nothing is importable by external modules.
- **Testing:** table-driven, co-located `*_test.go` files.
- **UI orchestration:** `internal/ui/app.go` owns all screen transitions and global key capture
  (`SetInputCapture`); components are self-contained tview primitives.
- **Thread-safe UI updates:** the results auto-exit timer uses `tview.Application.QueueUpdate`
  to call back into the UI from its goroutine (see `results_screen.go`).
- **Color rendering:** tview tag syntax (`[green]`, `[red]`, `[yellow]`, `[white]`) in `formatter.go`.
- **Dependencies:** minimal — only `tview` and `tcell` are imported directly; everything else is transitive.

---

## Common Development Tasks

### Add a new language
1. Add a `Language` constant in `internal/textgen/generator.go`.
2. Add `generate<Lang>Text` plus per-difficulty helpers (Beginner finger pairs + Easy/Medium/Hard word lists).
3. Extend the `Generate` and `GetLanguageName` switches.
4. Add the option to the language dropdown in `internal/ui/difficulty_menu.go`.
5. If the script is RTL, verify `internal/ui/rtl_handler.go`'s code-point ranges cover it.
6. Add tests in `generator_test.go`.

### Add a new difficulty level
1. Add a `DifficultyLevel` constant and wire it into every language's `generate<Lang>Text` switch in `generator.go`.
2. Update `GetDifficultyName` / `GetDifficultyDescription`.
3. Add the option to the difficulty dropdown in `difficulty_menu.go`.
4. Add generation tests.

### Modify UI / stats display
1. Edit the relevant tview primitive in `internal/ui/`.
2. Screen transitions are all managed in `app.go`.
3. Live stats (incl. WPM) live in `status_bar.go`; end-of-session metrics come from `stats.Calculator`.
   Note: to show WPM on the **results** screen you must add it to `stats.Metrics` — it is not there today.

---

## Distribution

For Apple macOS distribution (code signing, notarization, universal binaries) see
[Distribution.md](../Distribution.md). Cross-platform binaries are produced via `just build-all`
targeting `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, and `windows/amd64`.

---

## CI/CD

**No CI/CD pipeline is configured.** There is no `.github/workflows/` directory — the `.github/`
folder only holds BMAD agent definitions under `.github/agents/`. Build, test, and release are run
manually (or via `just`). Adding a GitHub Actions workflow (`go test ./...` + `just build-all`) is a
recommended next step.

---

## Contributing

Per the README: fork the repo, create a feature branch, commit, push, and open a PR. There is no
formal `CONTRIBUTING.md`. Before opening a PR, run `just check` (fmt + vet + test) and confirm all
113 tests still pass.
