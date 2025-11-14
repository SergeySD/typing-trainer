# Typing Trainer Product Requirements Document (PRD)

## Goals and Background Context

### Goals
- Enable users to improve typing speed and accuracy through progressive training
- Provide immediate performance feedback (correct characters, errors, time)
- Offer training progression from simple to complex text exercises
- Deliver a lightweight, distraction-free CLI-based typing trainer
- Support international users with RTL language training (Arabic, Hebrew, Persian)

### Background Context

Touch typing is a fundamental skill for developers, writers, and knowledge workers. While many web-based typing trainers exist, there's a gap in the market for a lightweight, terminal-based solution that developers can access directly from their workflow without context switching to a browser.

This CLI typing trainer addresses this need by providing a simple, performant Golang application that runs entirely in the terminal. It features progressive difficulty levels that help users build muscle memory systematically, starting with simple character patterns and advancing to complex text. The split-screen interface (reference text above, typed input below) provides clear visual feedback, while post-session metrics enable users to track improvement over time. Built with Golang's tview library, it delivers a responsive, modern terminal UI experience.

### Change Log

| Date | Version | Description | Author |
|------|---------|-------------|--------|
| 2025-11-13 | v1.0 | Initial PRD creation | John (PM Agent) |
| 2025-11-13 | v1.1 | Added RTL language support (FR12, Story 2.7) | John (PM Agent) |
| 2025-11-14 | v2.0 | Updated to reflect current implementation: 4 difficulty levels including Beginner finger-pair training, English/Hebrew/Russian languages, yellow position marker, ESC for statistics | Development Team |

## Requirements

### Functional Requirements

**FR1:** The application shall generate training texts with four progressive difficulty levels:
- **Beginner**: Finger pair training patterns (e.g., "fj fjfj jjff") for building muscle memory
- **Easy**: Common, simple words for basic typing practice
- **Medium**: Moderate complexity words
- **Hard**: Complex words with punctuation and special characters

**FR2:** The application shall display a horizontally split terminal UI with the reference text in the top section and the user's typed text in the bottom section

**FR3:** The application shall display a status bar showing real-time statistics including: elapsed time, accuracy percentage, current error count, and correct character count

**FR4:** The application shall track user input character-by-character in real-time during training sessions

**FR5:** The application shall terminate the training session automatically when the user has typed text matching the length of the reference text

**FR6:** The application shall calculate and display final session results including: correct character count, error count, and total time elapsed

**FR7:** The application shall provide a selection interface allowing users to choose difficulty levels before starting a training session

**FR8:** The application shall color-code typed characters in real-time: green for correctly typed characters and red for incorrectly typed characters

**FR9:** The application shall highlight the current character position in yellow color in the reference text and advance this highlight as the user progresses through typing

**FR10:** The application shall show statistics and results when the user presses ESC (if progress > 0), or exit the application if no progress has been made

**FR11:** The application shall automatically return to the difficulty selection menu after displaying session results, with a 5-second auto-advance timer

**FR12:** The application shall support three languages with proper text handling:
- **English**: Left-to-right (LTR) text direction
- **Hebrew**: Right-to-left (RTL) text direction with proper character reversal for display
- **Russian**: Left-to-right (LTR) text direction

**FR13:** The application shall provide word wrapping for long text to prevent text from going off-screen

### Non-Functional Requirements

**NFR1:** The application must be implemented in Golang with cross-platform terminal compatibility (Linux, macOS, Windows)

**NFR2:** The application shall use the tview library for terminal UI rendering and interaction

**NFR3:** The terminal UI must be responsive and update in real-time with minimal latency (<50ms) during character input

**NFR4:** The application shall be installable as a standalone binary with no runtime dependencies

**NFR5:** The application code shall follow Go best practices and include proper error handling

## User Interface Design Goals

### Overall UX Vision

The typing trainer prioritizes **minimalism and focus**. The interface removes all distractions, presenting only essential information: the text to type, the user's progress, and performance metrics. The terminal-based design aligns with developer workflows and emphasizes functionality over decoration. Visual feedback is immediate and intuitive through color-coding and position highlighting, creating a tight feedback loop that accelerates learning.

### Key Interaction Paradigms

**Real-time Character-by-Character Interaction:**
- Single primary interaction mode: typing
- No mouse interaction required
- Keyboard-only navigation and control
- Immediate visual feedback for every keystroke

**Session-Based Flow:**
- Clear start → train → results → continue/exit pattern
- Minimal navigation menus (difficulty selection only)
- Focus on getting users into training quickly

**Progressive Disclosure:**
- Statistics visible during training (status bar) but non-intrusive
- Detailed results shown only at session completion
- Difficulty selection presented once at session start

### Core Screens and Views

1. **Difficulty Selection Screen:** Menu to choose training difficulty level
2. **Training Screen:** Split-pane interface with reference text, typed input, and status bar
3. **Results Screen:** Session summary with performance metrics
4. **Continue/Exit Prompt:** Simple choice to restart or quit

### Accessibility

**None** - As an MVP CLI application, formal WCAG compliance is not targeted. However, basic considerations include:
- Clear color differentiation (green/red) for feedback
- Text-based interface inherently compatible with screen readers
- No reliance on mouse or complex gestures
- RTL language support for Arabic, Hebrew, Persian, and other right-to-left scripts

### Branding

**Minimalist Terminal Aesthetic:**
- Clean, uncluttered terminal UI
- Standard terminal colors (green for success, red for errors)
- No ASCII art or decorative elements in MVP
- Professional, tool-like appearance

### Target Device and Platforms

**Cross-Platform Terminal (Desktop Only):**
- Linux terminals (bash, zsh, etc.)
- macOS Terminal/iTerm
- Windows Command Prompt/PowerShell/Windows Terminal
- Not targeting mobile or tablet devices
- Assumes standard terminal with color support (256-color or better)

## Technical Assumptions

### Repository Structure

**Monorepo** - Single repository containing the complete typing trainer application. This is appropriate for a self-contained CLI tool with no microservices or separate components.

### Service Architecture

**Monolithic CLI Application** - The entire application runs as a single Golang binary with no network services, APIs, or distributed components. All functionality (text generation, UI rendering, statistics calculation) is contained within the single executable.

**Rationale:** CLI tools are inherently monolithic. Golang's compilation to native binaries ensures fast startup and execution. No need for service separation or client-server architecture.

### Testing Requirements

**Unit + Integration Testing:**
- **Unit tests:** Core logic components (text generation, statistics calculation, input validation)
- **Integration tests:** UI components and event handling flows
- **Manual testing:** Essential for terminal UI visual verification across different platforms
- **Test framework:** Go's standard `testing` package with `testify` for assertions
- **Coverage target:** >80% for business logic
- **Table-driven tests:** Leverage Go's idiomatic testing patterns

**Rationale:** Go's built-in testing framework is robust and well-suited for this application. Manual testing remains important for visual UI verification.

### Additional Technical Assumptions and Requests

**Programming Language & Version:**
- Go 1.21+ (modern Go with improved performance and standard library features)
- Go modules for dependency management
- Cross-compilation support for Linux, macOS, Windows binaries

**Terminal UI Library:**
- **Primary:** `tview` (https://github.com/rivo/tview) - Rich terminal UI framework built on tcell
- **Foundation:** `tcell` (tview's underlying library) - Cross-platform terminal handling
- **Benefits:**
  - Excellent widget system (TextView, InputField, Flex layouts)
  - Built-in color support and styling
  - Event-driven architecture perfect for real-time typing feedback
  - Strong cross-platform support including Windows
  - Active maintenance and community

**Project Structure:**
```
typing-trainer/
├── cmd/
│   └── typing-trainer/
│       └── main.go          # Entry point
├── internal/
│   ├── ui/                  # tview UI components
│   ├── generator/           # Text generation logic
│   ├── session/             # Training session management
│   └── stats/               # Statistics calculation
├── go.mod
├── go.sum
└── README.md
```

**Text Generation Strategy:**
- Difficulty levels: Beginner (common letters), Intermediate (all letters + common punctuation), Advanced (full character set + special chars)
- Text sources: Embedded string templates using Go's `embed` package (no external file dependencies)
- Random text generation with weighted character frequency for realistic practice
- RTL language support: Separate text generation for Arabic, Hebrew, Persian with appropriate character sets and direction markers
- Unicode handling: Full UTF-8 support for international character sets

**Build & Distribution:**
- `go build` for local development
- Cross-compilation via `GOOS` and `GOARCH` environment variables
- Distribution options:
  - GitHub Releases with pre-built binaries for each platform
  - `go install` for direct installation from source
  - Homebrew formula (future consideration)

**Development Tools:**
- Dependency management: Go modules (go.mod)
- Code formatting: `gofmt` / `goimports` (standard)
- Linting: `golangci-lint` (comprehensive linter suite)
- Pre-commit hooks for code quality

**Cross-Platform Considerations:**
- tview/tcell handles platform differences automatically
- Test on all three major platforms (Linux, macOS, Windows)
- Windows: Full ANSI color support via tcell
- Terminal compatibility: Works with modern terminals (xterm-256color compatible)

**Performance Constraints:**
- Character input latency <50ms (per NFR3) - Go's performance makes this easily achievable
- Goroutines for concurrent UI updates and event handling
- Minimal memory footprint (~5-10MB runtime)
- Zero garbage collection pauses during active typing (achieved through object pooling if needed)

**Key Go Advantages for This Project:**
- Single binary deployment (no runtime dependencies)
- Fast startup time (<10ms)
- Excellent concurrency support for UI responsiveness
- Cross-compilation simplicity
- Strong standard library

## Epic List

### Epic 1: Foundation & Basic Typing Trainer
Establish the Go project infrastructure and deliver a minimal viable typing trainer with core functionality: split-pane terminal UI, text display, character-by-character input tracking, and basic session results.

### Epic 2: Enhanced Feedback & Training Progression
Add visual feedback systems (color-coded characters, position highlighting, real-time statistics), difficulty progression, session management features (ESC abort, continue/exit prompts), and RTL language support to create a polished, production-ready, internationally-accessible training experience.

## Epic 1: Foundation & Basic Typing Trainer

**Epic Goal:** Establish the Go project infrastructure with tview integration and deliver a minimal viable typing trainer that allows users to type against a reference text, tracks their input character-by-character, and displays session results upon completion. This epic delivers a working end-to-end typing trainer experience, proving the core concept even without advanced features.

### Story 1.1: Project Setup and Dependency Configuration

**As a** developer,
**I want** to initialize the Go project structure with tview dependencies,
**so that** I have a solid foundation to build the typing trainer application.

#### Acceptance Criteria

1. Go module initialized with `go mod init` using appropriate module path
2. tview dependency added to go.mod (`github.com/rivo/tview`)
3. Project structure created following Go conventions:
   - `cmd/typing-trainer/main.go` for application entry point
   - `internal/ui/` directory for UI components
   - `internal/session/` directory for session management logic
   - `internal/stats/` directory for statistics calculation
4. Basic main.go created that imports tview and verifies compilation succeeds
5. README.md created with project description and build instructions
6. .gitignore configured for Go projects (binaries, IDE files)
7. Project builds successfully with `go build ./cmd/typing-trainer`

### Story 1.2: Basic Split-Pane Terminal UI Layout

**As a** user,
**I want** to see a terminal interface with two distinct sections,
**so that** I can clearly distinguish between the reference text and my typed input.

#### Acceptance Criteria

1. tview Application created and initialized in main.go
2. Flex layout configured with vertical orientation (top/bottom split)
3. Top TextView widget created for displaying reference text with:
   - Border enabled with title "Reference Text"
   - Dynamic height allocation (e.g., 50% of terminal height)
   - Word wrap disabled
4. Bottom TextView widget created for displaying typed input with:
   - Border enabled with title "Your Typing"
   - Dynamic height allocation (e.g., 50% of terminal height)
   - Word wrap disabled
5. Application runs and displays the split-pane layout correctly
6. Layout responds correctly to terminal resize events
7. Application can be exited with Ctrl+C
8. UI renders correctly on Linux, macOS, and Windows terminals

### Story 1.3: Text Display and Character Input Handling

**As a** user,
**I want** to see training text and have my keystrokes captured and displayed in real-time,
**so that** I can practice typing the displayed text.

#### Acceptance Criteria

1. Sample training text (hard-coded for MVP) displayed in the top reference TextView on application start
2. Sample text is 2-3 sentences (approximately 100-150 characters)
3. Bottom TextView captures keyboard input character-by-character in real-time
4. Each keystroke immediately appears in the bottom pane with <50ms latency
5. Typed characters displayed in the bottom TextView match the order of input
6. Special characters (spaces, punctuation) are captured and displayed correctly
7. Input focus set to bottom TextView on application start
8. Backspace key is captured but does not modify text (typing is forward-only per requirements)
9. Application remains responsive during typing with no UI lag
10. Session timer starts when the first character is typed

### Story 1.4: Session Completion and Results Display

**As a** user,
**I want** to see my performance results when I complete typing the reference text,
**so that** I can understand my typing accuracy and speed.

#### Acceptance Criteria

1. Session automatically terminates when typed text length equals reference text length
2. Elapsed time calculated from first keystroke to session completion
3. Correct character count calculated by comparing typed text to reference text position-by-position
4. Error count calculated as (total characters - correct characters)
5. Accuracy percentage calculated as (correct characters / total characters * 100)
6. Results screen displays the following statistics:
   - Total time (in seconds with 1 decimal precision)
   - Correct characters count
   - Error count
   - Accuracy percentage
7. Results displayed in a modal or new screen overlaying the training UI
8. Application automatically exits 5 seconds after showing results OR immediately when any key is pressed
9. All statistics are accurate within testing verification
10. Edge case handled: If user types nothing, appropriate message shown instead of division-by-zero errors

## Epic 2: Enhanced Feedback & Training Progression

**Epic Goal:** Transform the basic typing trainer into a polished, production-ready, internationally-accessible application by adding comprehensive visual feedback systems (color-coded characters, position highlighting, real-time statistics display), difficulty progression with text generation, enhanced session management (abort capability, session continuation), and RTL language support. This epic delivers a professional training experience that guides users effectively and supports extended practice sessions in multiple languages and text directions.

### Story 2.1: Color-Coded Character Feedback

**As a** user,
**I want** to see my typed characters displayed in green when correct and red when incorrect,
**so that** I receive immediate visual feedback on my typing accuracy.

#### Acceptance Criteria

1. Each typed character compared to the corresponding position in reference text in real-time
2. Correctly typed characters displayed in green color in the bottom TextView
3. Incorrectly typed characters displayed in red color in the bottom TextView
4. Color rendering uses tview's color tag system (e.g., `[green]char[white]`, `[red]char[white]`)
5. Colors remain visible and distinguishable across different terminal color schemes
6. Color updates occur with <50ms latency after keystroke
7. Previously typed characters retain their color (green/red) as user continues typing
8. Color-coding works correctly for special characters (spaces, punctuation, numbers)
9. Statistics calculation updated to use real-time correctness tracking
10. Color-coded feedback tested on Linux, macOS, and Windows terminals

### Story 2.2: Current Position Highlighting in Reference Text

**As a** user,
**I want** to see which character I should type next highlighted in the reference text,
**so that** I can easily track my position and avoid getting lost.

#### Acceptance Criteria

1. Current character position initialized to index 0 (first character) at session start
2. Current character in reference text highlighted with distinct visual treatment (e.g., background color, brackets, or underline)
3. Highlighting uses tview styling that's clearly visible (e.g., `[::r]char[::-]` for reverse video)
4. Current position advances by one character after each keystroke
5. Highlight moves smoothly through the reference text as user types
6. Highlighting correctly handles special characters (spaces show as highlighted space)
7. When session completes (typed length = reference length), highlighting removed or moved to end
8. Highlight position updates with <50ms latency after keystroke
9. Reference text with highlighting re-renders correctly without flickering
10. Highlighting tested and visible on Linux, macOS, and Windows terminals

### Story 2.3: Real-Time Statistics Status Bar

**As a** user,
**I want** to see my typing statistics (time, accuracy, errors, correct count) updated in real-time during the session,
**so that** I can monitor my performance as I type.

#### Acceptance Criteria

1. Status bar added to UI layout (positioned at top or bottom of screen, outside main split panes)
2. Status bar displays four metrics in clear format:
   - Elapsed time (format: "Time: 12.3s")
   - Accuracy percentage (format: "Accuracy: 95.5%")
   - Correct character count (format: "Correct: 42")
   - Error count (format: "Errors: 3")
3. Elapsed time starts at 0.0s when first character is typed
4. Elapsed time updates every 100ms during active typing
5. Accuracy percentage calculated as (correct chars / total typed chars * 100)
6. Correct character count increments for each green character
7. Error count increments for each red character
8. All statistics update in real-time with <50ms latency after keystroke
9. Status bar styled clearly (e.g., distinct background color or border)
10. Status bar layout responsive to terminal resize
11. Edge case: Accuracy shows "100%" or "0%" appropriately when typed count is 0

### Story 2.4: Text Generation with Difficulty Levels

**As a** developer,
**I want** to implement a text generator that produces training texts at different difficulty levels,
**so that** users can progressively challenge themselves from simple to complex exercises.

#### Acceptance Criteria

1. Text generator module created in `internal/generator/` package
2. Three difficulty levels implemented:
   - **Beginner:** Common lowercase letters only (a-z, high-frequency letters like e, t, a, o weighted higher)
   - **Intermediate:** All letters (uppercase and lowercase) plus common punctuation (. , ! ? ' ")
   - **Advanced:** Full character set including numbers, special characters (@#$%^&*), and all punctuation
3. Generator produces texts of configurable length (default: 100-150 characters)
4. Generated text for Beginner level uses simple word-like patterns (e.g., "the cat sat on the mat")
5. Generated text for Intermediate level forms proper sentences with capitalization and punctuation
6. Generated text for Advanced level includes complex sentences with numbers and special characters
7. Generator uses Go's `math/rand` with appropriate seeding for variety
8. Each difficulty level can generate multiple unique text samples
9. Unit tests verify each difficulty level produces expected character sets
10. Generator API documented with examples

### Story 2.5: Difficulty Selection Menu

**As a** user,
**I want** to choose my training difficulty level before starting a session,
**so that** I can practice at an appropriate level for my skill.

#### Acceptance Criteria

1. Difficulty selection menu displayed at application startup (before training session)
2. Menu shows three options clearly:
   - "1. Beginner - Common letters only"
   - "2. Intermediate - All letters + punctuation"
   - "3. Advanced - Full character set"
3. Menu implemented using tview's List or Form widget
4. User can select difficulty using number keys (1, 2, 3) or arrow keys + Enter
5. Selected difficulty passed to text generator
6. Generated text for selected difficulty displayed in reference text pane
7. Menu transitions smoothly to training session after selection
8. Menu includes instruction text: "Select difficulty level and press Enter"
9. Invalid input (e.g., pressing '4') ignored or shows brief error message
10. Menu rendering tested on all target platforms

### Story 2.6: Session Management and Control Flow

**As a** user,
**I want** to abort a session with ESC and choose to continue training or exit after completing a session,
**so that** I have full control over my training flow.

#### Acceptance Criteria

1. ESC key captured during active typing session
2. Pressing ESC immediately aborts the current session and displays results (with "Session Aborted" indicator)
3. Results screen shows all statistics calculated up to the abort point
4. After results display (both completed and aborted sessions), prompt shown:
   - "Press 'N' for new session or 'Q' to quit"
5. Pressing 'N' returns user to difficulty selection menu for a new session
6. Pressing 'Q' gracefully exits the application
7. Invalid keys during prompt are ignored (no action)
8. Session state properly reset when starting new session:
   - Timer reset
   - Statistics reset
   - Input buffer cleared
   - New text generated
9. Application flow tested: Start → Select → Type → Complete → New Session → Type → Abort (ESC) → Quit
10. All control flow transitions are smooth with no UI artifacts or crashes

### Story 2.7: Right-to-Left (RTL) Language Support

**As a** user who types in RTL languages,
**I want** the application to properly display and handle RTL text direction,
**so that** I can practice typing in Arabic, Hebrew, Persian, and other RTL languages naturally.

#### Acceptance Criteria

1. Text direction detection: Application automatically detects RTL vs LTR based on first strong directional character in generated text
2. RTL text generation added for three RTL languages:
   - Arabic: Common Arabic letters and diacritics
   - Hebrew: Hebrew alphabet including final forms
   - Persian: Persian-specific characters and letters
3. Difficulty selection menu expanded to include language choice:
   - "Select Language: 1. English (LTR) | 2. Arabic | 3. Hebrew | 4. Persian"
   - Then difficulty selection for chosen language
4. Reference text (top pane) renders with correct text direction:
   - RTL text aligned to right edge of pane
   - Text flows right-to-left
5. User input (bottom pane) renders with correct text direction matching reference text
6. Current position highlighting works correctly in RTL mode:
   - Highlight starts at rightmost character
   - Highlight moves right-to-left as user types
7. Color-coded character feedback (green/red) works correctly for RTL text
8. Status bar statistics display correctly regardless of text direction
9. Bidirectional (Bidi) text handling: Mixed LTR/RTL content (e.g., numbers in Arabic text) renders correctly per Unicode Bidi algorithm
10. RTL support tested on all target platforms (Linux, macOS, Windows)
11. Terminal compatibility: RTL rendering works in terminals with proper Unicode support
12. Edge case: Application gracefully handles terminals without RTL support (shows warning message)

## Checklist Results Report

### Executive Summary

**Overall PRD Completeness:** 80% (GOOD)

**MVP Scope Appropriateness:** Just Right - Well-balanced MVP with clear value delivery in 2 epics

**Readiness for Architecture Phase:** **READY** with minor recommendations

**Strengths:**
- Excellent functional requirements and epic/story structure
- Outstanding technical guidance and constraints
- Well-defined user experience and flows
- Appropriately sized stories for AI agent execution

**Areas for Enhancement:**
- Missing quantifiable success metrics
- No explicit MVP validation approach
- Scope boundaries (what's OUT) not documented

### Category Analysis

| Category                         | Status  | Critical Issues                                    |
| -------------------------------- | ------- | -------------------------------------------------- |
| 1. Problem Definition & Context  | PARTIAL | Missing quantifiable success metrics/KPIs          |
| 2. MVP Scope Definition          | PARTIAL | No explicit out-of-scope section or validation plan |
| 3. User Experience Requirements  | PASS    | None                                               |
| 4. Functional Requirements       | PASS    | None                                               |
| 5. Non-Functional Requirements   | PASS    | None                                               |
| 6. Epic & Story Structure        | PASS    | None                                               |
| 7. Technical Guidance            | PASS    | None                                               |
| 8. Cross-Functional Requirements | PASS    | None (appropriate for CLI app)                     |
| 9. Clarity & Communication       | PARTIAL | Stakeholder alignment not documented               |

### Top Issues by Priority

#### MEDIUM Priority (Would improve clarity)

**M1: Missing Success Metrics**
- Missing quantifiable KPIs for MVP success
- Recommendation: Add measurable success criteria (e.g., cross-platform builds succeed, users complete sessions without issues)

**M2: No Explicit Scope Boundaries**
- What's OUT of scope not documented
- Recommendation: Document deferred features (no persistent profiles, no WPM calculations, no file import, no leaderboards)

**M3: No MVP Validation Approach**
- No plan for validating MVP meets goals
- Recommendation: Define testing and acceptance criteria

#### LOW Priority (Nice to have)

**L1: Stakeholder Alignment** - Not critical for open-source/personal project
**L2: Visual Flow Diagram** - Current description is clear enough

### MVP Scope Assessment

**✅ Scope is Well-Calibrated:**
- Epic 1 delivers working MVP (basic trainer)
- Epic 2 adds polish and international accessibility
- All features directly support core goal
- Stories appropriately sized (2-4 hours each, Story 2.7 may be 4-6 hours due to RTL complexity)

**Timeline Estimate:** 36-40 hours / 4-6 development days (Realistic with RTL support)

### Technical Readiness

**✅ Excellent Technical Clarity:**
- Go 1.21+ with tview clearly specified
- Project structure well-defined
- Build and distribution documented
- Performance constraints realistic
- Cross-platform considerations addressed

**Identified Technical Risks:** LOW-MEDIUM
- tview/tcell handles cross-platform complexity
- Go's performance easily meets requirements
- RTL rendering depends on terminal Unicode/BiDi support (moderate complexity, well-documented in Unicode spec)

### Final Decision

**✅ READY FOR ARCHITECT**

The PRD provides comprehensive functional requirements, excellent user experience design, and outstanding technical guidance. While success metrics and scope boundaries could be enhanced, these gaps are not blockers for architecture work to begin.

## Next Steps

### UX Expert Prompt

Review the User Interface Design Goals section of this PRD and create detailed UX specifications for the Typing Trainer CLI application. Focus on:

1. Terminal UI layouts and component positioning (status bar, split panes, menus)
2. Visual feedback patterns (color schemes, highlighting, real-time updates)
3. User flow diagrams for all screens (language selection → difficulty selection → training → results → continue/exit)
4. Interaction patterns and keyboard controls
5. RTL language considerations (text alignment, cursor movement, visual hierarchy)
6. Error states and edge cases

Reference the functional requirements (FR1-FR12) and ensure all UI elements support the minimalist, developer-focused, internationally-accessible experience described in the UX Vision.

### Architect Prompt

Create a comprehensive technical architecture document for the Typing Trainer CLI application based on this PRD. Key areas to address:

1. **System Architecture:** Go 1.21+ monolithic binary using tview/tcell for terminal UI
2. **Module Design:** Define interfaces and responsibilities for internal packages (ui/, generator/, session/, stats/)
3. **Data Flow:** Character input → validation → statistics → UI updates
4. **Concurrency Model:** Goroutines for real-time UI updates and timer management
5. **Testing Strategy:** Unit tests for business logic, integration tests for UI components, manual cross-platform verification
6. **Build & Deployment:** Cross-compilation approach, binary distribution via GitHub Releases
7. **Performance Considerations:** <50ms latency requirements, memory footprint optimization
8. **Internationalization:** RTL language support (Arabic, Hebrew, Persian) with Unicode BiDi handling and text direction detection

Reference the Technical Assumptions section and ensure the architecture supports all functional requirements (FR1-FR12) and non-functional requirements (NFR1-NFR5). Pay special attention to real-time UI updates, cross-platform compatibility, and RTL text rendering.

