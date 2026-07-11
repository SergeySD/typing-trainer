# Typing Trainer — Project Overview

## Document Information

| Field | Value |
|-------|-------|
| Generated | 2026-07-10 |
| Scan Level | Deep (source files read) |
| Mode | Full Rescan |
| Workflow | document-project v1.2.0 |

---

## Executive Summary

**Typing Trainer** is a lightweight, terminal-based typing practice application written in Go.
It runs entirely in the terminal (TUI) via the `tview`/`tcell` libraries and helps users improve
typing speed and accuracy through progressive difficulty levels and multi-language practice text,
including right-to-left (RTL) scripts.

A session flows as: **difficulty menu → generated practice text → live typing with color-coded
feedback → results screen**, then loops back to the menu automatically. There is no persistence,
network access, or configuration file — it compiles to a single self-contained binary.

**Verified this scan:** `go build ./...` succeeds, `go vet ./...` is clean, and **113 tests pass**
across 5 packages.

---

## Project Classification

| Field | Value |
|-------|-------|
| **Repository Type** | Monolith (single Go module) |
| **Project Type** | CLI / TUI Application |
| **Module Path** | `github.com/siarheistsiapanau/typing-trainer` |
| **Primary Language** | Go 1.25.4 |
| **Framework** | tview v0.42.0 (terminal UI) |
| **Terminal Backend** | tcell/v2 v2.8.1 |
| **Architecture** | Layered modular; UI orchestrates leaf domain packages |
| **Entry Point** | `cmd/typing-trainer/main.go` |
| **License** | MIT |
| **Current Release** | v1.0.0 (2025-11-14, per CHANGELOG) |

---

## Technology Stack

| Category | Technology | Version | Purpose / Notes |
|----------|-----------|---------|-----------------|
| Language | Go | 1.25.4 | `go.mod` directive |
| Terminal UI | `github.com/rivo/tview` | v0.42.0 | Form, Flex, TextView, Modal widgets |
| Terminal backend | `github.com/gdamore/tcell/v2` | v2.8.1 | Key events, colors, screen |
| Rune width | `github.com/mattn/go-runewidth` | v0.0.16 | Transitive (Unicode display width) |
| Segmentation | `github.com/rivo/uniseg` | v0.4.7 | Transitive (grapheme segmentation) |
| Color | `github.com/lucasb-eyer/go-colorful` | v1.2.0 | Transitive |
| Text (x/text) | `golang.org/x/text` | v0.21.0 | Indirect dep — **not imported** by project code |
| Build runner | `just` (justfile) | — | Optional convenience wrapper over `go` |
| VCS | Git | — | Version control |

> In `go.mod`, all requires (including `tview`/`tcell`, which are imported directly) are tagged
> `// indirect` — a `go mod tidy` bookkeeping quirk, not a functional problem.

---

## Architecture Summary

```
cmd/typing-trainer/main.go   (Entry Point: build App → ShowDifficultyMenu → Run)
        │
        ▼
internal/ui/                 (Presentation Layer — tview TUI)
  ├── app.go                   App orchestrator: layout, global key capture, session wiring
  ├── difficulty_menu.go       Language / difficulty / length selection form
  ├── formatter.go             Color-coded reference & input rendering (LTR + RTL variants)
  ├── status_bar.go            Live Time / Progress / Accuracy / WPM bar
  ├── results_screen.go        Modal with session results + 5s auto-advance timer
  └── rtl_handler.go           RTL detection + character reversal
        │
        ├──────────────────┬──────────────────┐
        ▼                  ▼                  ▼
internal/session/    internal/stats/     internal/textgen/
  session.go           calculator.go       generator.go
  (Session state)      (Final Metrics)     (per-language / per-difficulty text)
```

**Key design decisions:**
- Single-binary deployment — no config files, databases, or network calls.
- All packages live under `internal/` — not importable by external code.
- UI components are self-contained tview primitives composed by `App`.
- Domain packages (`session`, `stats`, `textgen`) have **no UI dependency**, so they unit-test in isolation.
- Dependencies flow strictly downward (`ui → session/stats/textgen`).

---

## Key Features

- **Progressive difficulty:** Beginner (finger-pair drills) → Easy → Medium → Hard.
- **Multi-language:** English (QWERTY), Hebrew (RTL, Hebrew layout), Russian (ЙЦУКЕН layout).
- **RTL support:** auto-detected (>30% RTL glyphs) with right-aligned, reversed rendering.
- **Real-time feedback:** per-character green/red coloring, yellow cursor-position highlight.
- **Live statistics:** WPM, accuracy, progress, elapsed time in the status bar.
- **Results screen:** total time, correct characters, errors, accuracy; auto-returns to menu after 5s.
- **Session controls:** `ESC` → results (if progress) else exit; `Ctrl+C` → immediate exit; `Backspace` intentionally ignored.

---

## Known Divergences (Docs vs. Code)

Recorded so AI agents and contributors trust the right source.

1. **RTL is hand-rolled, not BiDi.** README and the older overview claimed "Unicode BiDi algorithm"
   via `golang.org/x/text`. In reality `internal/ui/rtl_handler.go` uses a manual Unicode
   code-point range check (Hebrew/Arabic blocks) plus naive rune reversal. **No project code
   imports `golang.org/x/text`** (`go mod why` reports the main module does not need it).
2. **WPM is live-only.** `stats.Metrics` has **no WPM field**. WPM is computed on the fly in
   `internal/ui/status_bar.go`. The results screen (`results_screen.go`) shows Time, Correct
   Characters, Errors, and Accuracy — but **not** WPM.
3. **`architecture.md` is aspirational.** The 1351-line `docs/architecture.md` (marked *Draft*,
   2025-11-13) defines interfaces such as `SessionManager`, `Validator`, `Generator`,
   `LTRGenerator`/`RTLGenerator`, and `Calculator interface` that **do not exist** in code. The
   real implementation uses concrete structs and is simpler. Treat it as design intent.
4. **Version metadata is dead.** `main.Version`, `main.CommitSHA`, `main.BuildTime` ldflags are
   wired (and `just build-release` sets them) but never displayed — no `--version` flag or UI.
5. **Empty scaffold packages.** `internal/generator/` and `internal/i18n/` exist but are **empty**
   — leftover scaffolding; the real logic lives in `internal/textgen/` and `internal/ui/rtl_handler.go`.
6. **No `input.go`.** Keyboard handling lives in `App.Run()` via `SetInputCapture` in
   `internal/ui/app.go`; `internal/ui/input_test.go` exercises that path.

---

## Related Documentation

- [Source Tree Analysis](./source-tree-analysis.md) — annotated file inventory
- [Development Guide](./development-guide.md) — build, test, and contribution workflow
- [Technical Architecture](./architecture.md) — planned/aspirational design (see divergences above)
- [Product Requirements (PRD)](./prd.md) — product scope and requirements
- [Documentation Index](./index.md) — master navigation entry point

---

## Getting Started

```bash
# Clone and build
git clone https://github.com/siarheistsiapanau/typing-trainer.git
cd typing-trainer
go build -o typing-trainer ./cmd/typing-trainer

# Run
./typing-trainer

# Or use just
just run
```
