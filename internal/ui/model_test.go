package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	if got != m {
		t.Errorf("ordinary key mutated the model: before %+v, after %+v", m, got)
	}
}
