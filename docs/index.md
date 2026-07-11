# Typing Trainer — Project Documentation Index

> Generated: 2026-07-10 | Scan Level: Deep | Mode: Full Rescan | Workflow: document-project v1.2.0

---

## Project Overview

- **Type:** Monolith (CLI / TUI Application)
- **Module:** `github.com/siarheistsiapanau/typing-trainer`
- **Primary Language:** Go 1.25.4
- **Framework:** tview v0.42.0 + tcell/v2 v2.8.1
- **Architecture:** Layered modular; UI orchestrates leaf domain packages
- **License:** MIT
- **Health (this scan):** build ✓ · `go vet` ✓ · **113 tests pass** across 5 packages

## Quick Reference

- **Entry Point:** `cmd/typing-trainer/main.go`
- **Internal Packages:** `ui/`, `session/`, `textgen/`, `stats/`
- **Build:** `go build -o typing-trainer ./cmd/typing-trainer` or `just build`
- **Test:** `go test ./...` or `just test`
- **Run:** `./typing-trainer` or `just run`

---

## Generated Documentation

- [Project Overview](./project-overview.md) — Executive summary, tech stack, architecture summary, divergences
- [Source Tree Analysis](./source-tree-analysis.md) — Annotated tree, file inventory (LOC), dependency graph
- [Development Guide](./development-guide.md) — Prerequisites, build, test, conventions, distribution, CI status

---

## Existing Documentation

- [Technical Architecture](./architecture.md) — Full design document (⚠️ *Draft/aspirational* — describes interfaces not present in code; see divergences below)
- [Product Requirements (PRD)](./prd.md) — Product requirements document
- [README](../README.md) — Overview, installation, usage, keyboard controls, roadmap
- [Changelog](../CHANGELOG.md) — Version history (v1.0.0 released 2025-11-14)
- [Distribution Guide](../Distribution.md) — Apple code signing, notarization, universal binary creation
- [License](../LICENSE) — MIT License

---

## Getting Started

```bash
# 1. Clone and install dependencies
git clone https://github.com/siarheistsiapanau/typing-trainer.git
cd typing-trainer
go mod download

# 2. Build
go build -o typing-trainer ./cmd/typing-trainer

# 3. Run
./typing-trainer

# 4. Follow prompts: Select language → difficulty → word count → start typing!
```

### Keyboard Controls

| Key | Action |
|-----|--------|
| Type characters | Practice typing the displayed text |
| ESC | Show statistics (if progress > 0), otherwise exit |
| Ctrl+C | Exit application immediately |
| Backspace | Captured but intentionally ignored (no correction) |

---

## AI-Assisted Development Notes

When working with this codebase:

1. **Trust the code over `architecture.md`.** That document is an aspirational *Draft*; the real
   implementation is simpler. Start from [project-overview.md](./project-overview.md) and
   [source-tree-analysis.md](./source-tree-analysis.md) for what actually exists.
2. **Adding features:** see the [Development Guide](./development-guide.md) for step-by-step recipes
   (new languages, difficulty levels, UI/stats changes).
3. **Understanding structure:** see [Source Tree Analysis](./source-tree-analysis.md) for annotated
   file purposes and the real dependency graph.
4. **Requirements context:** see the [PRD](./prd.md) for product scope.

### Documentation ↔ Implementation Divergences

| Claim (in docs/README) | Actual Implementation |
|------------------------|-----------------------|
| RTL via Unicode BiDi / `golang.org/x/text` | Manual code-point range check + rune reversal in `internal/ui/rtl_handler.go`; **no code imports `golang.org/x/text`** |
| WPM shown in results | `stats.Metrics` has **no WPM**; WPM is live-only in `internal/ui/status_bar.go`; results show Time/Correct/Errors/Accuracy |
| `internal/generator/`, `internal/i18n/` | **Empty** scaffold dirs; real logic is in `internal/textgen/` and `internal/ui/rtl_handler.go` |
| `SessionManager` / `Validator` / `Calculator` interfaces | Not present; code uses concrete structs (`Session`, `Calculator`, `Generator`) |
| Version info available | `main.Version`/`CommitSHA`/`BuildTime` wired via ldflags but **never displayed** (no `--version`) |
| `input.go` handles input | No such file; input capture is in `App.Run()` (`internal/ui/app.go`) |

### Architecture-Doc → Actual Code Mapping

| `architecture.md` reference | Actual code location |
|-----------------------------|----------------------|
| `internal/generator/` | `internal/textgen/generator.go` |
| `internal/i18n/` | `internal/ui/rtl_handler.go` |
| `SessionManager` / `session/validator.go` | `internal/session/session.go` (concrete `Session`) |
| `LTRGenerator` / `RTLGenerator` | single `Generator` with LTR/RTL branches in `formatter.go` |
| `Calculator interface` | concrete `stats.Calculator` struct |
| `ui/components/` | flat files in `internal/ui/` |
