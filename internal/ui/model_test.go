package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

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

// TestUpdateTypingCompletionTransitionsToResults verifies the root (sole
// completion authority, AD-5) flips screenTyping -> screenResults once every
// reference rune has been typed.
func TestUpdateTypingCompletionTransitionsToResults(t *testing.T) {
	m := startTyping(t, newModel())

	for _, r := range []rune(m.session.ReferenceText) {
		var key tea.KeyMsg
		if r == ' ' {
			key = tea.KeyMsg{Type: tea.KeySpace}
		} else {
			key = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		}
		updated, _ := m.Update(key)
		got, ok := updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, expected Model", updated)
		}
		m = got
	}

	if m.screen != screenResults {
		t.Errorf("after typing the full reference text, screen = %d, want %d (results)", m.screen, screenResults)
	}
}
