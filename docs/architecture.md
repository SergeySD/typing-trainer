# Typing Trainer - Technical Architecture Document

## Document Information

| Field | Value |
|-------|-------|
| Version | v1.0 |
| Status | Draft |
| Date | 2025-11-13 |
| Author | Architecture Team |
| Related PRD | docs/prd.md v1.1 |

## Change Log

| Date | Version | Description | Author |
|------|---------|-------------|--------|
| 2025-11-13 | v1.0 | Initial architecture document | Architecture Team |

---

## 1. System Architecture

### 1.1 Overview

The Typing Trainer is a **monolithic CLI application** built with Go 1.21+ that compiles to a single, self-contained binary with no runtime dependencies. It uses the tview terminal UI framework (built on tcell) to provide a rich, interactive terminal interface with cross-platform support.

### 1.2 Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Typing Trainer Binary                     │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐  │
│  │                    cmd/typing-trainer                 │  │
│  │                      (main.go)                        │  │
│  │              Application Entry Point                  │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       │                                      │
│  ┌────────────────────▼─────────────────────────────────┐  │
│  │              internal/ui/ (UI Layer)                  │  │
│  │  ┌──────────────────────────────────────────────┐   │  │
│  │  │  tview Application & Components              │   │  │
│  │  │  - MainScreen (difficulty/language selector) │   │  │
│  │  │  - TrainingScreen (split panes + status bar) │   │  │
│  │  │  - ResultsScreen (session summary)           │   │  │
│  │  └──────────────────────────────────────────────┘   │  │
│  └──┬────────────┬──────────────┬────────────────────┬──┘  │
│     │            │              │                    │      │
│  ┌──▼─────┐  ┌──▼──────┐  ┌───▼────────┐  ┌───────▼────┐ │
│  │internal│  │internal/ │  │ internal/  │  │ internal/  │ │
│  │/session│  │generator │  │   stats    │  │   i18n     │ │
│  │        │  │          │  │            │  │            │ │
│  │Session │  │Text Gen  │  │Statistics  │  │RTL/BiDi    │ │
│  │Manager │  │& Lang    │  │Calculator  │  │Support     │ │
│  └────────┘  └──────────┘  └────────────┘  └────────────┘ │
│                                                               │
│  ┌───────────────────────────────────────────────────────┐  │
│  │              Third-Party Dependencies                  │  │
│  │  - github.com/rivo/tview (Terminal UI framework)      │  │
│  │  - github.com/gdamore/tcell/v2 (Terminal handling)    │  │
│  │  - golang.org/x/text/unicode/bidi (BiDi algorithm)    │  │
│  └───────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### 1.3 Technology Stack

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| Language | Go 1.21+ | Performance, single binary deployment, excellent concurrency |
| UI Framework | tview | Rich terminal widgets, cross-platform, active maintenance |
| Terminal Layer | tcell | Cross-platform terminal handling (underlying tview dependency) |
| Unicode/BiDi | golang.org/x/text | Standard Go library for Unicode BiDi algorithm |
| Testing | Go testing + testify | Built-in testing with enhanced assertions |
| Build | Go toolchain | Native cross-compilation support |

### 1.4 Deployment Model

- **Single Binary**: Compiled Go binary with no external dependencies
- **Cross-Platform**: Linux (amd64, arm64), macOS (amd64, arm64), Windows (amd64)
- **Distribution**: GitHub Releases with pre-built binaries, `go install` support
- **Installation**: Direct binary download or via Go toolchain

---

## 2. Module Design

### 2.1 Package Structure

```
typing-trainer/
├── cmd/
│   └── typing-trainer/
│       └── main.go                 # Entry point, application bootstrap
├── internal/
│   ├── ui/
│   │   ├── app.go                  # Main tview application setup
│   │   ├── screen_menu.go          # Language/difficulty selection
│   │   ├── screen_training.go      # Training UI with split panes
│   │   ├── screen_results.go       # Results display
│   │   ├── components/
│   │   │   ├── status_bar.go       # Real-time statistics bar
│   │   │   ├── text_pane.go        # Reference text display
│   │   │   └── input_pane.go       # User input with color coding
│   │   └── styles.go               # Color schemes and styling
│   ├── session/
│   │   ├── session.go              # Session state management
│   │   ├── validator.go            # Character validation logic
│   │   └── timer.go                # Session timing
│   ├── generator/
│   │   ├── generator.go            # Text generation interface
│   │   ├── ltr_generator.go        # LTR text generation (English)
│   │   ├── rtl_generator.go        # RTL text generation (Arabic/Hebrew/Persian)
│   │   └── difficulty.go           # Difficulty level definitions
│   ├── stats/
│   │   ├── calculator.go           # Statistics calculations
│   │   └── metrics.go              # Metrics data structures
│   └── i18n/
│       ├── direction.go            # Text direction detection
│       ├── bidi.go                 # BiDi algorithm wrapper
│       └── language.go             # Language definitions
├── go.mod
├── go.sum
└── README.md
```

### 2.2 Core Interfaces

#### 2.2.1 Session Management

```go
// Package: internal/session

// Session represents a single typing training session
type Session struct {
    ID            string
    Language      Language
    Difficulty    Difficulty
    ReferenceText string
    UserInput     []rune
    StartTime     time.Time
    EndTime       *time.Time
    IsAborted     bool
    Direction     TextDirection
}

// SessionManager handles session lifecycle
type SessionManager interface {
    // Start begins a new session with given configuration
    Start(lang Language, diff Difficulty) (*Session, error)

    // ProcessInput handles a character input
    ProcessInput(s *Session, char rune) error

    // Complete finishes the session
    Complete(s *Session) error

    // Abort terminates the session early
    Abort(s *Session) error

    // IsComplete checks if session is finished
    IsComplete(s *Session) bool
}

// Validator checks character correctness
type Validator interface {
    // ValidateChar compares input char with reference at position
    ValidateChar(input rune, reference rune, position int) bool
}
```

#### 2.2.2 Text Generation

```go
// Package: internal/generator

type Language int
const (
    LanguageEnglish Language = iota
    LanguageArabic
    LanguageHebrew
    LanguagePersian
)

type Difficulty int
const (
    DifficultyBeginner Difficulty = iota
    DifficultyIntermediate
    DifficultyAdvanced
)

type TextDirection int
const (
    DirectionLTR TextDirection = iota
    DirectionRTL
)

// Generator creates training text
type Generator interface {
    // Generate creates text for given language and difficulty
    Generate(lang Language, diff Difficulty, length int) (string, error)

    // GetDirection returns text direction for language
    GetDirection(lang Language) TextDirection
}

// LTRGenerator handles left-to-right languages
type LTRGenerator struct {
    // Character sets for each difficulty
    beginnerChars      []rune
    intermediateChars  []rune
    advancedChars      []rune
}

// RTLGenerator handles right-to-left languages
type RTLGenerator struct {
    language Language
    // Character sets per language and difficulty
    charSets map[Language]map[Difficulty][]rune
}
```

#### 2.2.3 Statistics

```go
// Package: internal/stats

// Metrics holds session performance data
type Metrics struct {
    TotalCharacters   int
    CorrectCharacters int
    ErrorCount        int
    AccuracyPercent   float64
    ElapsedTime       time.Duration
}

// Calculator computes statistics
type Calculator interface {
    // Calculate computes metrics from session
    Calculate(s *Session) *Metrics

    // UpdateRealtime updates metrics during active session
    UpdateRealtime(s *Session) *Metrics
}
```

#### 2.2.4 UI Components

```go
// Package: internal/ui

// Screen represents a UI screen
type Screen interface {
    // Build creates the tview primitives
    Build() tview.Primitive

    // OnShow is called when screen becomes active
    OnShow()

    // OnHide is called when screen becomes inactive
    OnHide()
}

// TrainingScreen handles the main typing interface
type TrainingScreen struct {
    app           *tview.Application
    session       *session.Session
    statusBar     *StatusBar
    referencePane *TextPane
    inputPane     *InputPane
    validator     session.Validator
    calculator    stats.Calculator
}
```

### 2.3 Module Responsibilities

| Module | Responsibilities | Dependencies |
|--------|-----------------|--------------|
| **cmd/typing-trainer** | Application bootstrap, dependency injection, main loop | internal/ui |
| **internal/ui** | Terminal UI rendering, user input handling, screen navigation | tview, tcell, internal/session, internal/stats |
| **internal/session** | Session state management, input validation, timing | internal/generator, internal/stats |
| **internal/generator** | Training text generation, character set management | internal/i18n |
| **internal/stats** | Statistics calculation, metrics tracking | internal/session |
| **internal/i18n** | Text direction detection, BiDi algorithm, language support | golang.org/x/text |

---

## 3. Data Flow

### 3.1 Application Flow Diagram

```
┌─────────┐
│  Start  │
└────┬────┘
     │
     ▼
┌─────────────────────┐
│ Language Selection  │
│ (English/Arabic/    │
│  Hebrew/Persian)    │
└────┬────────────────┘
     │
     ▼
┌─────────────────────┐
│ Difficulty Selection│
│ (Beginner/          │
│  Intermediate/      │
│  Advanced)          │
└────┬────────────────┘
     │
     ▼
┌─────────────────────┐     ┌──────────────┐
│  Generate Text      │────▶│ Detect       │
│  (Generator)        │     │ Direction    │
└────┬────────────────┘     │ (i18n)       │
     │                      └──────────────┘
     ▼
┌─────────────────────┐
│  Training Screen    │
│  ┌───────────────┐  │
│  │ Status Bar    │  │
│  ├───────────────┤  │
│  │ Reference     │  │
│  │ Text (top)    │  │
│  ├───────────────┤  │
│  │ User Input    │  │
│  │ (bottom)      │  │
│  └───────────────┘  │
└────┬────────────────┘
     │
     │ ┌──────────────────────────┐
     │ │  Character Input Loop    │
     ├─┤  1. Capture keystroke    │
     │ │  2. Validate char        │
     │ │  3. Update UI (color)    │
     │ │  4. Update stats         │
     │ │  5. Check completion     │
     │ └──────────────────────────┘
     │
     │ (ESC pressed)
     ├──────────┐
     │          ▼
     │     ┌─────────┐
     │     │  Abort  │
     │     └────┬────┘
     │          │
     ▼          ▼
┌─────────────────────┐
│  Results Screen     │
│  - Total Time       │
│  - Correct Chars    │
│  - Errors           │
│  - Accuracy %       │
└────┬────────────────┘
     │
     ▼
┌─────────────────────┐
│  Continue/Exit      │
│  (N = New / Q=Quit) │
└────┬───────────┬────┘
     │           │
     │(N)        │(Q)
     │           ▼
     │      ┌─────────┐
     └──────│  Exit   │
            └─────────┘
```

### 3.2 Character Input Flow (Critical Path)

```
User Keystroke
     │
     ▼
┌─────────────────────────┐
│ tview InputCapture      │
│ (keyboard event)        │
└────┬────────────────────┘
     │
     ▼
┌─────────────────────────┐
│ Session.ProcessInput()  │
│ - Append to UserInput   │
│ - Get current position  │
└────┬────────────────────┘
     │
     ├──▶ ┌────────────────────────┐
     │    │ Validator.ValidateChar │
     │    │ (compare with ref)     │
     │    └────┬───────────────────┘
     │         │
     │         ├─ Correct ──▶ isCorrect = true
     │         └─ Wrong ────▶ isCorrect = false
     │
     ├──▶ ┌────────────────────────┐
     │    │ Calculator.UpdateRealtime│
     │    │ - Increment counters   │
     │    │ - Calculate accuracy   │
     │    └────┬───────────────────┘
     │         │
     │         ▼
     │    ┌────────────────────────┐
     │    │ Update StatusBar       │
     │    │ (show new metrics)     │
     │    └────────────────────────┘
     │
     └──▶ ┌────────────────────────┐
          │ Update UI (Goroutine)  │
          │ - Color char (green/red)│
          │ - Move highlight       │
          │ - Refresh display      │
          └────┬───────────────────┘
               │
               ▼
          ┌────────────────────────┐
          │ Check IsComplete()     │
          │ (length == ref length?)│
          └────┬───────────────────┘
               │
               ├─ Yes ──▶ Show Results
               └─ No ───▶ Continue Loop
```

### 3.3 Data Structures

#### Session State
```go
type Session struct {
    ID            string              // Unique session identifier
    Language      Language            // Selected language
    Difficulty    Difficulty          // Selected difficulty
    ReferenceText string              // Text to type
    UserInput     []rune              // Characters typed so far
    StartTime     time.Time           // Session start timestamp
    EndTime       *time.Time          // Session end (nil if active)
    IsAborted     bool                // True if ESC pressed
    Direction     TextDirection       // LTR or RTL
    correctCount  int                 // Internal: correct characters
    errorCount    int                 // Internal: error count
}
```

#### Metrics
```go
type Metrics struct {
    TotalCharacters   int           // Total chars typed
    CorrectCharacters int           // Correctly typed chars
    ErrorCount        int           // Incorrectly typed chars
    AccuracyPercent   float64       // (correct/total) * 100
    ElapsedTime       time.Duration // Time from start to end/abort
}
```

---

## 4. Concurrency Model

### 4.1 Goroutine Architecture

The application uses goroutines for:
1. **UI Updates**: Non-blocking screen refreshes
2. **Timer Updates**: Real-time elapsed time display
3. **Input Processing**: Asynchronous input validation

```
Main Goroutine (tview.Application.Run)
    │
    ├──▶ Timer Goroutine
    │    └──▶ Updates StatusBar every 100ms
    │         └──▶ Sends updates via channel
    │
    ├──▶ Input Handler Goroutine
    │    └──▶ Validates characters
    │         └──▶ Sends results via channel
    │
    └──▶ UI Update Goroutine
         └──▶ Applies color changes
              └──▶ Uses tview.Application.QueueUpdateDraw()
```

### 4.2 Synchronization

```go
type TrainingScreen struct {
    // ... fields ...

    // Channels for goroutine communication
    inputChan    chan rune           // Input characters
    updateChan   chan UIUpdate       // UI update commands
    timerChan    chan time.Duration  // Timer ticks

    // Synchronization
    mu           sync.RWMutex        // Protects session state
    stopTimer    chan struct{}       // Signal to stop timer
    wg           sync.WaitGroup      // Wait for goroutines
}

// Safe session state access
func (ts *TrainingScreen) GetMetrics() *Metrics {
    ts.mu.RLock()
    defer ts.mu.RUnlock()
    return ts.calculator.UpdateRealtime(ts.session)
}

// Timer goroutine
func (ts *TrainingScreen) startTimer() {
    ts.wg.Add(1)
    go func() {
        defer ts.wg.Done()
        ticker := time.NewTicker(100 * time.Millisecond)
        defer ticker.Stop()

        for {
            select {
            case <-ticker.C:
                ts.mu.RLock()
                elapsed := time.Since(ts.session.StartTime)
                ts.mu.RUnlock()

                ts.app.QueueUpdateDraw(func() {
                    ts.statusBar.SetElapsed(elapsed)
                })

            case <-ts.stopTimer:
                return
            }
        }
    }()
}
```

### 4.3 Thread Safety

- **Session State**: Protected by `sync.RWMutex`
- **UI Updates**: All tview updates use `QueueUpdateDraw()` to ensure thread safety
- **Channel-Based Communication**: Goroutines communicate via buffered channels
- **Graceful Shutdown**: `sync.WaitGroup` ensures all goroutines complete before exit

---

## 5. Testing Strategy

### 5.1 Unit Tests

**Coverage Target**: >80% for business logic

**Test Packages**:

```
internal/session/session_test.go
    - TestSessionStart
    - TestProcessInput
    - TestComplete
    - TestAbort
    - TestIsComplete

internal/generator/generator_test.go
    - TestGenerateLTR_Beginner
    - TestGenerateLTR_Intermediate
    - TestGenerateLTR_Advanced
    - TestGenerateRTL_Arabic
    - TestGenerateRTL_Hebrew
    - TestGenerateRTL_Persian
    - TestCharacterSetValidation

internal/stats/calculator_test.go
    - TestCalculateMetrics
    - TestAccuracyCalculation
    - TestEdgeCases (zero input, 100% accuracy, 0% accuracy)

internal/i18n/direction_test.go
    - TestDetectDirection_LTR
    - TestDetectDirection_RTL
    - TestBidiAlgorithm
```

**Table-Driven Test Example**:
```go
func TestGenerateLTR(t *testing.T) {
    tests := []struct {
        name       string
        difficulty Difficulty
        length     int
        wantErr    bool
        validate   func(t *testing.T, text string)
    }{
        {
            name:       "beginner lowercase only",
            difficulty: DifficultyBeginner,
            length:     100,
            wantErr:    false,
            validate: func(t *testing.T, text string) {
                assert.Len(t, text, 100)
                assert.Regexp(t, "^[a-z ]+$", text)
            },
        },
        // ... more test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            gen := NewLTRGenerator()
            text, err := gen.Generate(LanguageEnglish, tt.difficulty, tt.length)

            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                tt.validate(t, text)
            }
        })
    }
}
```

### 5.2 Integration Tests

**Focus**: UI component interactions, end-to-end flows

```
internal/ui/integration_test.go
    - TestTrainingFlow_Complete
    - TestTrainingFlow_Abort
    - TestLanguageSelection
    - TestDifficultySelection
    - TestColorCoding
    - TestStatusBarUpdates
    - TestRTLRendering
```

**Mock tview for testing**:
```go
type MockApplication struct {
    drawCount int
    lastPrimitive tview.Primitive
}

func (m *MockApplication) QueueUpdateDraw(f func()) {
    m.drawCount++
    f() // Execute immediately in tests
}
```

### 5.3 Manual Testing

**Required for each release**:

| Test Case | Linux | macOS | Windows | Description |
|-----------|-------|-------|---------|-------------|
| Basic LTR typing | ✓ | ✓ | ✓ | Complete English session |
| RTL Arabic | ✓ | ✓ | ✓ | Complete Arabic session |
| RTL Hebrew | ✓ | ✓ | ✓ | Complete Hebrew session |
| RTL Persian | ✓ | ✓ | ✓ | Complete Persian session |
| Color rendering | ✓ | ✓ | ✓ | Verify green/red colors |
| Status bar updates | ✓ | ✓ | ✓ | Real-time metrics display |
| ESC abort | ✓ | ✓ | ✓ | Abort mid-session |
| Terminal resize | ✓ | ✓ | ✓ | Resize during typing |
| Session loop | ✓ | ✓ | ✓ | Multiple sessions (N key) |
| Performance | ✓ | ✓ | ✓ | Verify <50ms latency |

### 5.4 CI/CD Testing

```yaml
# .github/workflows/test.yml
name: Test

on: [push, pull_request]

jobs:
  test:
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
        go: ['1.21', '1.22']

    runs-on: ${{ matrix.os }}

    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: ${{ matrix.go }}

      - name: Run tests
        run: go test -v -race -coverprofile=coverage.out ./...

      - name: Check coverage
        run: |
          go tool cover -func=coverage.out
          # Fail if coverage < 80%
```

---

## 6. Build & Deployment

### 6.1 Build Process

**Local Development**:
```bash
# Build for current platform
go build -o typing-trainer ./cmd/typing-trainer

# Run tests
go test ./...

# Run with race detector
go run -race ./cmd/typing-trainer
```

**Cross-Compilation**:
```bash
# Build for all platforms
GOOS=linux GOARCH=amd64 go build -o dist/typing-trainer-linux-amd64 ./cmd/typing-trainer
GOOS=linux GOARCH=arm64 go build -o dist/typing-trainer-linux-arm64 ./cmd/typing-trainer
GOOS=darwin GOARCH=amd64 go build -o dist/typing-trainer-darwin-amd64 ./cmd/typing-trainer
GOOS=darwin GOARCH=arm64 go build -o dist/typing-trainer-darwin-arm64 ./cmd/typing-trainer
GOOS=windows GOARCH=amd64 go build -o dist/typing-trainer-windows-amd64.exe ./cmd/typing-trainer
```

### 6.2 Build Configuration

**Optimized Release Build**:
```bash
go build -ldflags="-s -w" -o typing-trainer ./cmd/typing-trainer
# -s: Strip symbol table
# -w: Strip DWARF debugging info
# Result: Smaller binary (~30-40% reduction)
```

**Version Information**:
```go
// Inject version at build time
var (
    Version   = "dev"
    CommitSHA = "unknown"
    BuildTime = "unknown"
)

// Build command:
go build -ldflags="-X main.Version=v1.0.0 -X main.CommitSHA=$(git rev-parse HEAD)"
```

### 6.3 Release Process

**GitHub Actions Workflow**:
```yaml
# .github/workflows/release.yml
name: Release

on:
  push:
    tags:
      - 'v*'

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Build all platforms
        run: |
          make build-all

      - name: Create Release
        uses: softprops/action-gh-release@v1
        with:
          files: dist/*
          generate_release_notes: true
```

### 6.4 Distribution Channels

1. **GitHub Releases** (Primary)
   - Pre-built binaries for all platforms
   - SHA256 checksums
   - Release notes

2. **Go Install** (Developer-friendly)
   ```bash
   go install github.com/username/typing-trainer@latest
   ```

3. **Homebrew** (macOS/Linux - Future)
   ```bash
   brew tap username/typing-trainer
   brew install typing-trainer
   ```

### 6.5 Binary Verification

**Checksums**:
```bash
# Generate
sha256sum dist/* > dist/checksums.txt

# Verify
sha256sum -c dist/checksums.txt
```

---

## 7. Performance Considerations

### 7.1 Performance Requirements

| Metric | Target | Measurement Method |
|--------|--------|-------------------|
| Input Latency | <50ms | Time from keystroke to UI update |
| Memory Footprint | 5-10MB | Runtime memory usage |
| Startup Time | <100ms | Time from launch to ready |
| UI Refresh Rate | 60 FPS | Screen updates per second |
| GC Pauses | <10ms | Garbage collection pause time |

### 7.2 Optimization Strategies

#### 7.2.1 Input Latency (<50ms)

**Technique**: Minimize processing in input handler
```go
func (ts *TrainingScreen) onInputCapture(event *tcell.EventKey) *tcell.EventKey {
    // Fast path: Only capture character
    char := event.Rune()

    // Offload to goroutine
    go func() {
        ts.processInput(char)
    }()

    return nil // Don't block
}
```

**Avoid**:
- Heavy computations in main event loop
- Synchronous I/O
- Complex string operations on each keystroke

#### 7.2.2 Memory Optimization

**Technique**: Reuse buffers and objects
```go
// Bad: Creates new slice on every call
func (s *Session) GetInput() []rune {
    return append([]rune{}, s.UserInput...)
}

// Good: Return slice view (caller can copy if needed)
func (s *Session) GetInput() []rune {
    return s.UserInput
}

// Object pooling for frequent allocations
var metricsPool = sync.Pool{
    New: func() interface{} {
        return &Metrics{}
    },
}
```

**Pre-allocate slices**:
```go
// Bad
var input []rune
for _, char := range source {
    input = append(input, char)
}

// Good
input := make([]rune, 0, len(source))
for _, char := range source {
    input = append(input, char)
}
```

#### 7.2.3 UI Rendering

**Technique**: Batch UI updates
```go
type pendingUpdates struct {
    mu      sync.Mutex
    updates []UIUpdate
}

func (p *pendingUpdates) add(update UIUpdate) {
    p.mu.Lock()
    p.updates = append(p.updates, update)
    p.mu.Unlock()
}

func (ts *TrainingScreen) flushUpdates() {
    ts.pending.mu.Lock()
    updates := ts.pending.updates
    ts.pending.updates = ts.pending.updates[:0] // Clear
    ts.pending.mu.Unlock()

    // Apply all at once
    ts.app.QueueUpdateDraw(func() {
        for _, update := range updates {
            update.Apply()
        }
    })
}
```

#### 7.2.4 Reduce GC Pressure

**Strategies**:
- Reuse buffers with `sync.Pool`
- Minimize heap allocations in hot paths
- Use value types for small structs
- Pre-allocate slices with known capacity

```go
// Use strings.Builder for string concatenation
func colorizeText(chars []rune, colors []Color) string {
    var builder strings.Builder
    builder.Grow(len(chars) * 20) // Estimate capacity

    for i, char := range chars {
        builder.WriteString(colors[i].Tag())
        builder.WriteRune(char)
        builder.WriteString("[white]")
    }

    return builder.String()
}
```

### 7.3 Profiling

**CPU Profiling**:
```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

**Memory Profiling**:
```bash
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof
```

**Runtime Profiling**:
```go
import _ "net/http/pprof"

// In development builds
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
// Access http://localhost:6060/debug/pprof/
```

### 7.4 Benchmarks

```go
func BenchmarkProcessInput(b *testing.B) {
    session := NewSession(LanguageEnglish, DifficultyIntermediate)
    manager := NewSessionManager()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        manager.ProcessInput(session, 'a')
    }
}

// Target: <100 ns/op for ProcessInput
```

---

## 8. Internationalization & RTL Support

### 8.1 Language Support

| Language | Script | Direction | Difficulty Levels |
|----------|--------|-----------|------------------|
| English | Latin | LTR | Beginner, Intermediate, Advanced |
| Arabic | Arabic | RTL | Beginner, Intermediate, Advanced |
| Hebrew | Hebrew | RTL | Beginner, Intermediate, Advanced |
| Persian | Arabic-Persian | RTL | Beginner, Intermediate, Advanced |

### 8.2 Text Direction Detection

```go
// Package: internal/i18n

import "golang.org/x/text/unicode/bidi"

// DetectDirection analyzes text and returns direction
func DetectDirection(text string) TextDirection {
    // Use Unicode Bidi algorithm
    for _, r := range text {
        switch bidi.Direction(r) {
        case bidi.R, bidi.AL: // Right-to-Left, Arabic Letter
            return DirectionRTL
        case bidi.L: // Left-to-Right
            return DirectionLTR
        }
    }
    return DirectionLTR // Default
}

// GetLanguageDirection returns direction for a language
func GetLanguageDirection(lang Language) TextDirection {
    switch lang {
    case LanguageArabic, LanguageHebrew, LanguagePersian:
        return DirectionRTL
    default:
        return DirectionLTR
    }
}
```

### 8.3 RTL Rendering

**tview Text Alignment**:
```go
// For RTL text
referencePane.SetTextAlign(tview.AlignRight)
inputPane.SetTextAlign(tview.AlignRight)

// For LTR text
referencePane.SetTextAlign(tview.AlignLeft)
inputPane.SetTextAlign(tview.AlignLeft)
```

**Unicode BiDi Markers**:
```go
const (
    RLM = '\u200F' // Right-to-Left Mark
    LRM = '\u200E' // Left-to-Right Mark
    RLE = '\u202B' // Right-to-Left Embedding
    LRE = '\u202A' // Left-to-Right Embedding
    PDF = '\u202C' // Pop Directional Formatting
)

// Wrap RTL text with embedding markers
func WrapRTL(text string) string {
    return string(RLE) + text + string(PDF)
}
```

### 8.4 Cursor Movement

**RTL Character Navigation**:
```go
func (ts *TrainingScreen) advanceCursor(session *Session) {
    position := len(session.UserInput)

    if session.Direction == DirectionRTL {
        // Visual position moves left (logical position increases)
        ts.updateHighlight(position, moveLeft)
    } else {
        // Visual position moves right (logical position increases)
        ts.updateHighlight(position, moveRight)
    }
}
```

### 8.5 Character Sets

**Arabic (Beginner)**:
```go
arabicBeginner := []rune{
    'ا', 'ب', 'ت', 'ث', 'ج', 'ح', 'خ', 'د', // Common letters
    'ذ', 'ر', 'ز', 'س', 'ش', 'ص', 'ض', 'ط',
    ' ', // Space
}
```

**Hebrew (Beginner)**:
```go
hebrewBeginner := []rune{
    'א', 'ב', 'ג', 'ד', 'ה', 'ו', 'ז', 'ח', // Aleph-Bet
    'ט', 'י', 'כ', 'ל', 'מ', 'נ', 'ס', 'ע',
    ' ',
}
```

**Persian (Beginner)**:
```go
persianBeginner := []rune{
    'ا', 'ب', 'پ', 'ت', 'ث', 'ج', 'چ', 'ح', // Persian-specific chars
    'خ', 'د', 'ذ', 'ر', 'ز', 'ژ', 'س', 'ش',
    ' ',
}
```

### 8.6 BiDi Algorithm

**Handling Mixed Content**:
```go
// Example: Arabic text with Latin numbers
// "مرحبا 123 العالم"

func ApplyBidiAlgorithm(text string, baseDirection TextDirection) string {
    // Use golang.org/x/text/unicode/bidi
    paragraph := bidi.Paragraph{}
    paragraph.SetString(text)

    ordering, err := paragraph.Order()
    if err != nil {
        return text // Fallback
    }

    // Reorder text according to BiDi rules
    return ordering.Display()
}
```

### 8.7 Terminal Compatibility

**Checking RTL Support**:
```go
func CheckRTLSupport() bool {
    // Check terminal capabilities
    term := os.Getenv("TERM")

    // Modern terminals generally support RTL
    supported := []string{
        "xterm-256color",
        "screen-256color",
        "tmux-256color",
    }

    for _, t := range supported {
        if strings.Contains(term, t) {
            return true
        }
    }

    return false
}

func ShowRTLWarning() {
    fmt.Println("Warning: Your terminal may not fully support RTL rendering.")
    fmt.Println("For best results, use a modern terminal emulator.")
}
```

---

## 9. Error Handling

### 9.1 Error Categories

| Category | Examples | Handling Strategy |
|----------|----------|------------------|
| User Errors | Invalid difficulty selection | Show error message, retry |
| System Errors | Terminal init failure | Log error, graceful exit |
| Runtime Errors | Panic in goroutine | Recover, log, continue |
| Resource Errors | Memory allocation failure | Log, attempt cleanup, exit |

### 9.2 Error Handling Patterns

```go
// Sentinel errors for expected conditions
var (
    ErrSessionComplete = errors.New("session already complete")
    ErrInvalidInput    = errors.New("invalid input character")
    ErrTerminalTooSmall = errors.New("terminal window too small")
)

// Wrapped errors for context
func (sm *SessionManager) Start(lang Language, diff Difficulty) (*Session, error) {
    text, err := sm.generator.Generate(lang, diff, 150)
    if err != nil {
        return nil, fmt.Errorf("failed to generate text: %w", err)
    }

    // ... create session
    return session, nil
}

// Graceful panic recovery in goroutines
func (ts *TrainingScreen) startTimer() {
    go func() {
        defer func() {
            if r := recover(); r != nil {
                log.Printf("Timer panic: %v\n%s", r, debug.Stack())
                // Attempt to continue
            }
        }()

        // ... timer logic
    }()
}
```

### 9.3 Logging

```go
import "log"

// Structured logging
type Logger struct {
    *log.Logger
}

func (l *Logger) Error(msg string, err error) {
    l.Printf("ERROR: %s: %v", msg, err)
}

func (l *Logger) Info(msg string) {
    l.Printf("INFO: %s", msg)
}

func (l *Logger) Debug(msg string) {
    if os.Getenv("DEBUG") == "true" {
        l.Printf("DEBUG: %s", msg)
    }
}
```

---

## 10. Security Considerations

### 10.1 Input Validation

- **Rune Validation**: Ensure all user input is valid UTF-8
- **Buffer Limits**: Cap user input at reference text length
- **Special Characters**: Sanitize before display in UI

```go
func validateRune(r rune) bool {
    return utf8.ValidRune(r)
}
```

### 10.2 Data Privacy

- **No Data Collection**: Application does not collect or transmit user data
- **No Network Access**: Standalone binary with no network operations
- **No Persistent Storage**: Session data exists only in memory

### 10.3 Terminal Escape Sequences

- **Sanitization**: tview handles escape sequence sanitization
- **No Raw Terminal Control**: All terminal operations via tview/tcell

---

## 11. Future Enhancements (Post-MVP)

### 11.1 Potential Features

1. **Persistent Progress Tracking**
   - Save session history to local database
   - Track improvement over time
   - Achievement system

2. **WPM Calculations**
   - Words per minute metric
   - Adjusted WPM (accounting for errors)

3. **Custom Text Import**
   - Load training text from files
   - Paste custom text

4. **Additional Languages**
   - Support for more scripts (Cyrillic, CJK, etc.)

5. **Configuration File**
   - User preferences (colors, difficulty defaults)
   - Custom key bindings

### 11.2 Architectural Considerations

- **Plugin System**: Define interfaces for extensibility
- **Data Layer**: Add persistence package when needed
- **API Layer**: Consider REST API for future web version

---

## 12. Glossary

| Term | Definition |
|------|------------|
| **BiDi** | Bidirectional text rendering (mixing LTR and RTL) |
| **tcell** | Terminal cell-based UI library (underlying tview) |
| **tview** | Terminal-based UI framework for Go |
| **Rune** | Go's type for a Unicode code point |
| **LTR** | Left-to-Right text direction |
| **RTL** | Right-to-Left text direction |
| **Goroutine** | Lightweight thread in Go |
| **Latency** | Time delay between input and response |

---

## 13. References

1. **Go Documentation**: https://golang.org/doc/
2. **tview**: https://github.com/rivo/tview
3. **tcell**: https://github.com/gdamore/tcell
4. **Unicode BiDi Algorithm**: https://www.unicode.org/reports/tr9/
5. **Go Concurrency Patterns**: https://go.dev/blog/pipelines
6. **PRD**: docs/prd.md v1.1

---

## Appendix A: API Reference

### A.1 Public Interfaces

```go
// Package session
type SessionManager interface {
    Start(lang Language, diff Difficulty) (*Session, error)
    ProcessInput(s *Session, char rune) error
    Complete(s *Session) error
    Abort(s *Session) error
    IsComplete(s *Session) bool
}

// Package generator
type Generator interface {
    Generate(lang Language, diff Difficulty, length int) (string, error)
    GetDirection(lang Language) TextDirection
}

// Package stats
type Calculator interface {
    Calculate(s *Session) *Metrics
    UpdateRealtime(s *Session) *Metrics
}
```

### A.2 Configuration

```go
// Default configuration
const (
    DefaultTextLength     = 150
    DefaultTimerInterval  = 100 * time.Millisecond
    MaxInputBufferSize    = 1000
    StatusBarUpdateRate   = 10 // Updates per second
)
```

---

**End of Architecture Document**
