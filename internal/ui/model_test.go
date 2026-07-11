package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/siarheistsiapanau/typing-trainer/internal/session"
	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

func TestUpdateCtrlCQuits(t *testing.T) {
	m := newModel()

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("Update on Ctrl+C returned a nil command; expected tea.Quit")
	}

	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg from returned command, got %T", msg)
	}
}

func TestViewNonEmptyPerScreen(t *testing.T) {
	tests := []struct {
		name   string
		screen screenID
	}{
		{"menu", screenMenu},
		{"typing", screenTyping},
		{"results", screenResults},
		{"themeselect", screenThemeSelect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Model{screen: tt.screen}
			if got := m.View(); got == "" {
				t.Errorf("View() for %s returned empty string", tt.name)
			}
		})
	}
}

func TestViewDefaultMenuNonEmpty(t *testing.T) {
	m := newModel()
	if got := m.View(); got == "" {
		t.Error("View() for default screenMenu returned empty string")
	}
}

// TestViewReflectsActiveThemeSwap covers the spec's "Theme swap" I/O matrix
// scenario at the Model level: replacing m.theme changes the very next
// View() call's rendered styling, proving the theme is read fresh from the
// root each frame rather than cached by a screen or hardcoded in View(). The
// matrix explicitly promises panes, borders, the status bar, and the results
// view (not just the menu) reflect the swap, so every real screen is exercised
// here — a regression that dropped the theme in the typing or results dispatch
// would otherwise slip through. The color profile is forced to ANSI256 for
// this test because lipgloss auto-detects "not a terminal" under `go test` and
// strips color codes, which would make any two themes render identically
// regardless of the bug this test exists to catch.
func TestViewReflectsActiveThemeSwap(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	defer lipgloss.SetColorProfile(prev)

	// A model positioned on each real screen with that screen populated, so
	// its View() dispatch actually renders themed content.
	newScreenModel := func(s screenID) Model {
		m := newModel()
		m.screen = s
		m.typing = newTypingModel(session.NewSession("abc"), 80, 24)
		m.results = newResultsModel(fixedSnapshot(), 1, 80, 24)
		return m
	}

	for _, s := range []screenID{screenMenu, screenTyping, screenResults} {
		m := newScreenModel(s)

		m.theme = DefaultTheme
		defaultView := m.View()

		m.theme = MidnightTheme
		midnightView := m.View()

		if defaultView == midnightView {
			t.Errorf("screen %v: View() rendered identically after swapping m.theme from DefaultTheme to MidnightTheme", s)
		}
	}
}

func TestUpdateWindowSizeStoresDimensions(t *testing.T) {
	m := newModel()

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}

	if got.width != 80 || got.height != 24 {
		t.Errorf("expected dimensions 80x24, got %dx%d", got.width, got.height)
	}
	if got.screen != m.screen {
		t.Errorf("WindowSizeMsg changed screen from %d to %d; expected preservation", m.screen, got.screen)
	}
}

func TestUpdateOrdinaryKeyIsNoOp(t *testing.T) {
	m := newModel()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if cmd != nil {
		t.Errorf("ordinary key returned a non-nil command; expected nil, got %T", cmd())
	}
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	// Model is non-comparable once it embeds menuModel (which holds lipgloss
	// styles), so assert the intent directly: an ordinary key is a root no-op
	// (forwarded to the menu, which ignores unmapped keys).
	if got.screen != screenMenu {
		t.Errorf("ordinary key changed screen from %d to %d; expected no-op", screenMenu, got.screen)
	}
}

func TestUpdateStartSessionTransitionsToTyping(t *testing.T) {
	m := newModel()

	updated, _ := m.Update(startSessionMsg{
		language:   textgen.English,
		difficulty: textgen.Beginner,
		wordCount:  50,
	})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}

	if got.screen != screenTyping {
		t.Errorf("expected screen %d (typing) after startSessionMsg, got %d", screenTyping, got.screen)
	}
	if got.session == nil {
		t.Fatal("expected a non-nil session after startSessionMsg")
	}
	if got.session.GetTotalCharacters() <= 0 {
		t.Errorf("expected a non-empty session, got %d total characters", got.session.GetTotalCharacters())
	}
}

// TestUpdateForwardsKeyToMenu confirms the root actually routes non-global keys
// into the active menu screen (model.Update -> menu.Update), not just that the
// menu works in isolation.
func TestUpdateForwardsKeyToMenu(t *testing.T) {
	m := newModel() // menu focus on Language, index 0 (English)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	if got.menu.langIndex != 1 {
		t.Errorf("root did not forward Right to the menu: langIndex = %d, want 1", got.menu.langIndex)
	}
}

// startTyping drives the root from the menu into a started typing session and
// returns the resulting Model.
func startTyping(t *testing.T, m Model) Model {
	t.Helper()
	updated, _ := m.Update(startSessionMsg{
		language:   textgen.English,
		difficulty: textgen.Beginner,
		wordCount:  50,
	})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	if got.screen != screenTyping || got.session == nil {
		t.Fatalf("expected a started typing session; screen=%d session=%v", got.screen, got.session)
	}
	return got
}

// typeRune feeds a single printable rune through the root Update and returns the
// resulting Model.
func typeRune(t *testing.T, m Model, r rune) Model {
	t.Helper()
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	return got
}

// TestUpdateEscOnTypingWithProgressShowsResults verifies ESC mid-session (typing
// screen, progress > 0) transitions to results via the shared completion helper
// and schedules the epoch-guarded auto-advance tick (AD-3/AD-5/AD-8).
func TestUpdateEscOnTypingWithProgressShowsResults(t *testing.T) {
	m := typeRune(t, startTyping(t, newModel()), 'z')

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}

	if got.screen != screenResults {
		t.Errorf("ESC with progress: screen = %d, want %d (results)", got.screen, screenResults)
	}
	if cmd == nil {
		t.Fatal("ESC with progress returned a nil command; expected a tea.Tick yielding resultsTickMsg")
	}
	msg := cmd()
	if _, ok := msg.(resultsTickMsg); !ok {
		t.Fatalf("expected resultsTickMsg from ESC command, got %T", msg)
	}
}

// TestUpdateEscOnTypingWithoutProgressQuits verifies ESC before any keystroke
// (typing screen, progress == 0) exits the app (AD-3, legacy-build parity).
func TestUpdateEscOnTypingWithoutProgressQuits(t *testing.T) {
	m := startTyping(t, newModel())

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("ESC with no progress returned a nil command; expected tea.Quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg from ESC command, got %T", cmd())
	}
}

// TestUpdateBackspaceIsSwallowed verifies Backspace is captured at the root with
// no screen change and no session mutation (AD-3).
func TestUpdateBackspaceIsSwallowed(t *testing.T) {
	m := typeRune(t, startTyping(t, newModel()), 'z')
	before := m.session.GetUserInput()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}

	if cmd != nil {
		t.Errorf("Backspace returned a non-nil command; expected nil, got %T", cmd())
	}
	if got.screen != screenTyping {
		t.Errorf("Backspace changed screen from %d to %d; expected no-op", screenTyping, got.screen)
	}
	if after := got.session.GetUserInput(); after != before {
		t.Errorf("Backspace mutated session input: %q -> %q; expected unchanged", before, after)
	}
}

// TestUpdateForwardsKeyToTyping confirms the root routes a printable key into
// the active typing screen, which appends it to the shared session (AD-5).
func TestUpdateForwardsKeyToTyping(t *testing.T) {
	m := startTyping(t, newModel())

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	if input := got.session.GetUserInput(); input != "z" {
		t.Errorf("root did not forward the rune to the typing screen: GetUserInput() = %q, want %q", input, "z")
	}
}

// completeSession types the full reference text and returns the resulting Model
// plus the command returned by the final (completing) Update.
func completeSession(t *testing.T, m Model) (Model, tea.Cmd) {
	t.Helper()
	var lastCmd tea.Cmd
	for _, r := range []rune(m.session.ReferenceText) {
		var key tea.KeyMsg
		if r == ' ' {
			key = tea.KeyMsg{Type: tea.KeySpace}
		} else {
			key = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		}
		updated, cmd := m.Update(key)
		got, ok := updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, expected Model", updated)
		}
		m = got
		lastCmd = cmd
	}
	return m, lastCmd
}

// TestUpdateTypingCompletionTransitionsToResults verifies the root (sole
// completion authority, AD-5) flips screenTyping -> screenResults once every
// reference rune has been typed, captures a populated metrics snapshot (AD-10),
// and schedules the epoch-guarded auto-advance tick (AD-8).
func TestUpdateTypingCompletionTransitionsToResults(t *testing.T) {
	m := startTyping(t, newModel())

	m, cmd := completeSession(t, m)

	if m.screen != screenResults {
		t.Errorf("after typing the full reference text, screen = %d, want %d (results)", m.screen, screenResults)
	}
	if m.results.metrics.Total <= 0 {
		t.Errorf("expected a populated results snapshot, got Total = %d", m.results.metrics.Total)
	}
	if m.results.metrics.Correct != m.results.metrics.Total {
		t.Errorf("expected all characters correct, got Correct = %d, Total = %d", m.results.metrics.Correct, m.results.metrics.Total)
	}
	if cmd == nil {
		t.Fatal("completing a session returned a nil command; expected a tea.Tick yielding resultsTickMsg")
	}
	msg := cmd()
	tick, ok := msg.(resultsTickMsg)
	if !ok {
		t.Fatalf("expected resultsTickMsg from completion command, got %T", msg)
	}
	if tick.epoch != m.epoch {
		t.Errorf("scheduled tick epoch = %d, want current epoch %d", tick.epoch, m.epoch)
	}
}

// TestUpdateCurrentEpochTickReturnsToMenu verifies a resultsTickMsg matching the
// current epoch auto-returns to the difficulty menu and clears the session (AD-8).
func TestUpdateCurrentEpochTickReturnsToMenu(t *testing.T) {
	m := startTyping(t, newModel())
	m, _ = completeSession(t, m)

	updated, _ := m.Update(resultsTickMsg{epoch: m.epoch})
	got := updated.(Model)

	if got.screen != screenMenu {
		t.Errorf("current-epoch tick: screen = %d, want %d (menu)", got.screen, screenMenu)
	}
	if got.session != nil {
		t.Error("current-epoch tick: expected session to be cleared, got non-nil")
	}
}

// TestUpdateStaleEpochTickIgnored verifies a resultsTickMsg whose epoch no longer
// matches (an option was already chosen via returnToMenuMsg) is dropped and does
// not disturb the current screen (AD-8).
func TestUpdateStaleEpochTickIgnored(t *testing.T) {
	m := startTyping(t, newModel())
	m, _ = completeSession(t, m)

	staleEpoch := m.epoch

	// Choose "New Session" -> root resets to menu and bumps the epoch.
	updated, _ := m.Update(returnToMenuMsg{})
	m = updated.(Model)
	if m.screen != screenMenu {
		t.Fatalf("after returnToMenuMsg, screen = %d, want %d (menu)", m.screen, screenMenu)
	}

	// The now-stale tick must be a no-op: screen unchanged.
	updated, _ = m.Update(resultsTickMsg{epoch: staleEpoch})
	got := updated.(Model)
	if got.screen != screenMenu {
		t.Errorf("stale tick changed screen from %d to %d; expected no-op", screenMenu, got.screen)
	}
}
