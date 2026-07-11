# Typing Trainer — Source Tree Analysis

## Document Information

| Field | Value |
|-------|-------|
| Generated | 2026-07-10 |
| Scan Level | Deep (source files read) |
| Mode | Full Rescan |

---

## Annotated Source Tree

```
typing/
├── cmd/
│   └── typing-trainer/
│       └── main.go                    # ENTRY POINT — builds App, ShowDifficultyMenu(), Run(); holds Version ldflags
│
├── internal/                          # Private packages (not importable externally)
│   ├── ui/                            # PRESENTATION LAYER — tview terminal UI (7 src, 6 test)
│   │   ├── app.go                     # App struct: layout, global key capture, session orchestration
│   │   ├── app_test.go
│   │   ├── difficulty_menu.go         # Language / difficulty / word-count selection form
│   │   ├── difficulty_menu_test.go
│   │   ├── formatter.go               # Color-coded rendering: FormatReference/Input {,RTL}
│   │   ├── formatter_test.go
│   │   ├── input_test.go              # Tests input capture (no input.go — logic is in app.go Run())
│   │   ├── results_screen.go          # Results modal (Time/Correct/Errors/Accuracy) + auto-exit timer
│   │   ├── rtl_handler.go             # RTL detection (>30% RTL glyphs) + rune reversal (manual, not BiDi)
│   │   ├── rtl_handler_test.go
│   │   ├── status_bar.go              # Live stats bar: Time / Progress / Accuracy / WPM (WPM computed here)
│   │   └── status_bar_test.go
│   │
│   ├── session/                       # DOMAIN — session state
│   │   ├── session.go                 # Session struct, timer-on-first-keystroke, progress/completion
│   │   └── session_test.go
│   │
│   ├── textgen/                       # DATA — training text generation (largest source file)
│   │   ├── generator.go               # 3 languages × 4 difficulties; finger pairs + word lists
│   │   └── generator_test.go
│   │
│   ├── stats/                         # DOMAIN — final metrics
│   │   ├── calculator.go              # Accuracy / correct / error counting (NO WPM field)
│   │   └── calculator_test.go
│   │
│   ├── generator/                     # EMPTY — scaffolded, unused (real logic in textgen/)
│   └── i18n/                          # EMPTY — scaffolded, unused (RTL logic in ui/rtl_handler.go)
│
├── docs/                              # Documentation
│   ├── index.md                       # Master documentation index (generated)
│   ├── architecture.md                # Technical architecture (aspirational Draft, 2025-11-13)
│   ├── prd.md                         # Product requirements document
│   ├── project-overview.md            # Executive summary (generated)
│   ├── source-tree-analysis.md        # This file (generated)
│   ├── development-guide.md           # Development guide (generated)
│   ├── demo.gif                       # Demo animation referenced by README
│   ├── project-scan-report.json       # Workflow state tracking
│   └── .archive/                      # Prior scan-report snapshots
│
├── .github/
│   └── agents/                        # BMAD agent definitions (10 md files) — NOT CI workflows
│
├── demo.cast / demo1.cast            # asciinema screencasts (repo root)
├── go.mod                             # Go module (Go 1.25.4)
├── go.sum                             # Dependency checksums
├── justfile                           # Build / test / lint / release task runner
├── README.md                          # Usage guide
├── CHANGELOG.md                       # Version history (v1.0.0)
├── AGENTS.md                          # AI agent configuration
├── Distribution.md                    # macOS code signing & notarization guide
└── LICENSE                            # MIT License
```

> **No `.github/workflows/` and no `dist/` in the tree** at scan time — CI is not configured, and
> cross-compiled binaries are produced on demand into `dist/` via `just build-all`.

---

## Critical Directories

| Directory | Purpose | Key Files |
|-----------|---------|-----------|
| `cmd/typing-trainer/` | Application entry point | `main.go` — bootstraps and runs the app |
| `internal/ui/` | All terminal UI (7 src, 6 test) | `app.go` (orchestrator), `formatter.go` (coloring), `rtl_handler.go` (RTL), `status_bar.go` (WPM) |
| `internal/session/` | Session state | `session.go` — tracks typed runes, timing, completion |
| `internal/textgen/` | Text generation engine | `generator.go` — text per language/difficulty (429 LOC) |
| `internal/stats/` | Final metrics | `calculator.go` — accuracy/error metrics (no WPM) |
| `docs/` | Documentation (handwritten + generated) | architecture, PRD, generated docs |

---

## Source File Inventory

### Source Files (10 `.go`, ~1290 src LOC)

| Package | File | LOC | Purpose |
|---------|------|-----|---------|
| `main` | `cmd/typing-trainer/main.go` | 27 | Entry point; Version/CommitSHA/BuildTime ldflags |
| `ui` | `internal/ui/app.go` | 319 | tview App setup, key capture, session orchestration |
| `ui` | `internal/ui/difficulty_menu.go` | 100 | Language/difficulty/length selection form |
| `ui` | `internal/ui/formatter.go` | 146 | Color-tag rendering (LTR + RTL) |
| `ui` | `internal/ui/results_screen.go` | 88 | Post-session results modal |
| `ui` | `internal/ui/rtl_handler.go` | 89 | RTL detection and reversal |
| `ui` | `internal/ui/status_bar.go` | 88 | Live stats bar (computes WPM) |
| `session` | `internal/session/session.go` | 72 | Session lifecycle and state |
| `textgen` | `internal/textgen/generator.go` | 429 | Training text generation |
| `stats` | `internal/stats/calculator.go` | 65 | Accuracy/error metrics |

### Test Files (9 `*_test.go`, ~1430 test LOC) — 113 tests, all passing

| Package | Files |
|---------|-------|
| `ui` | `app_test.go`, `difficulty_menu_test.go`, `formatter_test.go`, `input_test.go`, `rtl_handler_test.go`, `status_bar_test.go` |
| `session` | `session_test.go` |
| `textgen` | `generator_test.go` |
| `stats` | `calculator_test.go` |

### Empty / Scaffolded Directories

| Directory | Notes |
|-----------|-------|
| `internal/generator/` | **Empty.** Superseded by `internal/textgen/`. Safe to remove. |
| `internal/i18n/` | **Empty.** RTL/i18n logic lives in `internal/ui/rtl_handler.go`. Safe to remove. |

---

## Entry Points

| Entry Point | Type | Description |
|-------------|------|-------------|
| `cmd/typing-trainer/main.go:main()` | Application | Creates `ui.NewApp()`, calls `ShowDifficultyMenu()`, then `Run()` (event loop) |

---

## Package Dependency Graph

```
main (cmd/typing-trainer)
  └── internal/ui
        ├── internal/session
        ├── internal/stats
        ├── internal/textgen
        ├── github.com/rivo/tview
        └── github.com/gdamore/tcell/v2

internal/ui/rtl_handler.go
  └── stdlib "unicode" only   (NO golang.org/x/text — RTL is hand-rolled)

internal/textgen  → stdlib "math/rand", "strings", "time"
internal/session  → stdlib "time"
internal/stats    → stdlib "time"
```

Leaf packages (`session`, `stats`, `textgen`) depend only on the standard library, which is why
they are trivially unit-testable without a terminal.
