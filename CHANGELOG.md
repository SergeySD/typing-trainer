# Changelog

All notable changes to the Typing Trainer project will be documented in this file.

## [1.0.0] - 2025-11-14

### Added
- **Four Difficulty Levels**:
  - **Beginner**: Finger pair training with random patterns (e.g., "fj fjfj jjff") using two keys
    - 12 different finger pairs per language for systematic practice
    - Patterns of 2-7 characters generated randomly
  - **Easy**: Common, simple words for basic typing practice
  - **Medium**: Moderate complexity words
  - **Hard**: Complex words with punctuation

- **Multi-Language Support**:
  - English with QWERTY keyboard finger pairs
  - Hebrew with Hebrew keyboard finger pairs and RTL text direction
  - Russian with Russian keyboard (йцукен layout) finger pairs

- **RTL (Right-to-Left) Support**:
  - Automatic text direction detection for Hebrew
  - Proper character reversal for RTL display
  - Right-aligned text for RTL languages
  - Correct color coding and position highlighting in RTL mode

- **Visual Feedback**:
  - Yellow color highlighting for current character position (no underline)
  - Green color for correctly typed characters
  - Red color for incorrectly typed characters
  - Real-time statistics: WPM, accuracy, progress, time elapsed

- **User Interface**:
  - Split-pane layout (reference text / user input)
  - Status bar with real-time metrics
  - Difficulty selection menu with language, difficulty, and word count options
  - Results screen with session statistics
  - Word wrapping for long text (up to 100 words)

- **Session Management**:
  - ESC key shows statistics if progress > 0, otherwise exits
  - Ctrl+C immediately exits the application
  - Auto-advance to difficulty menu after 5 seconds on results screen
  - Session timing starts on first keystroke

- **Cross-Platform**:
  - Works on Linux, macOS, and Windows
  - Single binary with no runtime dependencies
  - Built with Go 1.21+ and tview terminal UI framework

### Technical Details
- Package structure:
  - `internal/ui`: All UI components including formatters, RTL handler, status bar
  - `internal/session`: Session state management
  - `internal/textgen`: Text generation for all languages and difficulty levels
  - `internal/stats`: WPM and accuracy calculations
- Full test coverage with unit tests for all packages
- Color formatting using tview's tag system
- Unicode support for international characters

### Changed
- Current position marker changed from filled box to yellow text color
- Default difficulty changed to Beginner level

### Fixed
- Input focus properly set after menu selection
- Underline bleeding to characters right of current position
- RTL text now properly reversed for display while maintaining logical order for comparison
- Menu correctly displays before training session starts
