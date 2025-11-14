package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/siarheistsiapanau/typing-trainer/internal/session"
	"github.com/siarheistsiapanau/typing-trainer/internal/stats"
	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

// App represents the main typing trainer application
type App struct {
	tviewApp      *tview.Application
	layout        *tview.Flex
	referencePane *tview.TextView
	inputPane     *tview.TextView
	statusBar     *StatusBar
	session       *session.Session
	calculator    *stats.Calculator
	formatter     *Formatter
	textGenerator *textgen.Generator
	rtlHandler    *RTLHandler
	isRTLSession  bool // Track if current session is RTL
}

// NewApp creates and initializes a new typing trainer application
func NewApp() *App {
	app := &App{
		tviewApp:      tview.NewApplication(),
		calculator:    stats.NewCalculator(),
		formatter:     NewFormatter(),
		statusBar:     NewStatusBar(),
		textGenerator: textgen.NewGenerator(),
		rtlHandler:    NewRTLHandler(),
	}

	app.setupUI()
	return app
}

// setupUI creates the split-pane layout
func (a *App) setupUI() {
	// Create reference text pane (top)
	a.referencePane = tview.NewTextView().
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(true).
		SetScrollable(false).
		SetWrap(true).
		SetWordWrap(true)

	a.referencePane.
		SetBorder(true).
		SetTitle(" Reference Text ").
		SetBorderColor(tcell.ColorGreen)

	// Set placeholder text
	a.referencePane.SetText("This is where the reference text will be displayed.\nYou will type this text in the input pane below.")

	// Create user input pane (bottom)
	a.inputPane = tview.NewTextView().
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(true).
		SetScrollable(false).
		SetWrap(true).
		SetWordWrap(true)

	a.inputPane.
		SetBorder(true).
		SetTitle(" Your Typing ").
		SetBorderColor(tcell.ColorBlue)

	// Set placeholder text
	a.inputPane.SetText("Your typed text will appear here...")

	// Create vertical flex layout with status bar at bottom
	a.layout = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.referencePane, 0, 1, false). // Reference pane (flex weight 1)
		AddItem(a.inputPane, 0, 1, false). // Input pane (flex weight 1)
		AddItem(a.statusBar.GetTextView(), 3, 0, false) // Status bar (fixed 3 lines)
}

// handleCharacterInput processes a character input from the user
func (a *App) handleCharacterInput(char rune) {
	if a.session == nil || !a.session.IsActive {
		return
	}

	// Add character to session
	a.session.AddCharacter(char)

	// Get user input and current position
	userInput := a.session.GetUserInput()
	currentPos := a.session.GetProgress()

	// Format with original (non-reversed) text for correct comparison
	var formattedReference, formattedInput string

	if a.isRTLSession {
		// For RTL: format first, then reverse the result
		// Position is from the right, so calculate from end
		displayPos := len([]rune(a.session.ReferenceText)) - currentPos - 1
		if displayPos < 0 {
			displayPos = 0
		}

		formattedReference = a.formatter.FormatReferenceTextRTL(a.session.ReferenceText, userInput, currentPos)
		formattedInput = a.formatter.FormatInputTextRTL(a.session.ReferenceText, userInput)
	} else {
		// For LTR: normal formatting
		formattedReference = a.formatter.FormatReferenceText(a.session.ReferenceText, userInput, currentPos)
		formattedInput = a.formatter.FormatInputText(a.session.ReferenceText, userInput)
	}

	a.referencePane.SetText(formattedReference)
	a.inputPane.SetText(formattedInput)

	// Update status bar with real-time statistics
	a.updateStatusBar()

	// Check if session is complete
	if a.session.IsComplete() {
		a.session.IsActive = false
		a.showResults()
	}
}

// updateStatusBar updates the status bar with current session statistics
func (a *App) updateStatusBar() {
	if a.session == nil {
		return
	}

	// Calculate correct characters count
	refRunes := []rune(a.session.ReferenceText)
	inputRunes := a.session.UserInput
	correctCount := 0

	minLen := len(refRunes)
	if len(inputRunes) < minLen {
		minLen = len(inputRunes)
	}

	for i := 0; i < minLen; i++ {
		if refRunes[i] == inputRunes[i] {
			correctCount++
		}
	}

	// Build status stats
	stats := StatusStats{
		Progress:          a.session.GetProgress(),
		Total:             a.session.GetTotalCharacters(),
		CorrectCharacters: correctCount,
		TotalTyped:        len(inputRunes),
		ElapsedSeconds:    a.session.GetElapsedTime().Seconds(),
	}

	a.statusBar.Update(stats)
}

// showResults calculates and displays session results
func (a *App) showResults() {
	if a.session == nil {
		return
	}

	// Calculate metrics
	metrics := a.calculator.Calculate(
		a.session.ReferenceText,
		a.session.GetUserInput(),
		a.session.GetElapsedTime(),
	)

	// Create results screen with new session and exit options
	resultsScreen := NewResultsScreen(metrics,
		func() {
			// On "New Session" - show difficulty menu
			a.ShowDifficultyMenu()
		},
		func() {
			// On "Exit" - stop the application
			a.tviewApp.Stop()
		},
	)

	// Show the modal
	a.tviewApp.SetRoot(resultsScreen.GetModal(), true)

	// Start auto-exit timer (5 seconds) - will go to difficulty menu
	resultsScreen.StartAutoExit(a.tviewApp)
}

// Run starts the application
func (a *App) Run() error {
	// Set input capture on the application (global)
	a.tviewApp.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Handle special keys
		switch event.Key() {
		case tcell.KeyCtrlC:
			// Exit application on Ctrl+C
			a.tviewApp.Stop()
			return nil

		case tcell.KeyEscape:
			// On ESC: show results if session is active, otherwise exit
			if a.session != nil && a.session.IsActive && a.session.GetProgress() > 0 {
				// Show results with current progress
				a.session.IsActive = false
				a.showResults()
			} else {
				// Exit application
				a.tviewApp.Stop()
			}
			return nil

		case tcell.KeyBackspace:
			// Capture backspace but don't modify text (per requirements)
			return nil

		case tcell.KeyRune:
			// Handle regular character input
			char := event.Rune()
			a.handleCharacterInput(char)
			return nil
		}

		return event
	})

	// Don't set root here - it should already be set by ShowDifficultyMenu or StartSession
	return a.tviewApp.Run()
}

// Stop stops the application
func (a *App) Stop() {
	a.tviewApp.Stop()
}

// GetReferencePane returns the reference text pane
func (a *App) GetReferencePane() *tview.TextView {
	return a.referencePane
}

// GetInputPane returns the input text pane
func (a *App) GetInputPane() *tview.TextView {
	return a.inputPane
}

// SetReferenceText sets the text in the reference pane
func (a *App) SetReferenceText(text string) {
	a.referencePane.SetText(text)
}

// SetInputText sets the text in the input pane
func (a *App) SetInputText(text string) {
	a.inputPane.SetText(text)
}

// StartSession initializes a new typing session with the given reference text
func (a *App) StartSession(referenceText string) {
	// Detect text direction and set alignment
	a.isRTLSession = a.rtlHandler.IsRTL(referenceText)
	if a.isRTLSession {
		a.referencePane.SetTextAlign(tview.AlignRight)
		a.inputPane.SetTextAlign(tview.AlignRight)
	} else {
		a.referencePane.SetTextAlign(tview.AlignLeft)
		a.inputPane.SetTextAlign(tview.AlignLeft)
	}

	// Create session with original reference text (not reversed)
	a.session = session.NewSession(referenceText)

	// Show initial reference text with first character highlighted
	var formattedReference string
	if a.isRTLSession {
		formattedReference = a.formatter.FormatReferenceTextRTL(referenceText, "", 0)
	} else {
		formattedReference = a.formatter.FormatReferenceText(referenceText, "", 0)
	}
	a.referencePane.SetText(formattedReference)
	a.inputPane.SetText("") // Clear input pane

	// Initialize status bar with zero stats
	initialStats := StatusStats{
		Progress:          0,
		Total:             a.session.GetTotalCharacters(),
		CorrectCharacters: 0,
		TotalTyped:        0,
		ElapsedSeconds:    0,
	}
	a.statusBar.Update(initialStats)

	// Switch to main layout
	a.tviewApp.SetRoot(a.layout, true)

	// Ensure application is focused on the layout for input
	a.tviewApp.SetFocus(a.layout)
}

// ShowDifficultyMenu displays the difficulty selection menu
func (a *App) ShowDifficultyMenu() {
	menu := NewDifficultyMenu(func(sel DifficultySelection) {
		// Generate text based on selection
		generatedText := a.textGenerator.Generate(sel.Language, sel.Difficulty, sel.WordCount)

		// Start session with generated text
		a.StartSession(generatedText)
	})

	a.tviewApp.SetRoot(menu.GetForm(), true)
}

// StartSessionWithGeneration starts a session with generated text
func (a *App) StartSessionWithGeneration(language textgen.Language, difficulty textgen.DifficultyLevel, wordCount int) {
	generatedText := a.textGenerator.Generate(language, difficulty, wordCount)
	a.StartSession(generatedText)
}
