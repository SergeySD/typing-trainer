package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

func TestNewMenuModelDefaults(t *testing.T) {
	m := newMenuModel()

	if got := languageOptions[m.langIndex]; got != textgen.English {
		t.Errorf("default language = %v, want English", got)
	}
	if got := difficultyOptions[m.difficultyIdx]; got != textgen.Beginner {
		t.Errorf("default difficulty = %v, want Beginner", got)
	}
	if got := wordCountOptions[m.wordCountIndex]; got != 50 {
		t.Errorf("default word count = %d, want 50", got)
	}
	if m.focus != fieldLanguage {
		t.Errorf("default focus = %d, want fieldLanguage", m.focus)
	}
}

// right sends a Right key press to the model and returns the updated menuModel.
func pressKey(t *testing.T, m menuModel, k tea.KeyMsg) menuModel {
	t.Helper()
	updated, _ := m.Update(k)
	got, ok := updated.(menuModel)
	if !ok {
		t.Fatalf("Update returned %T, expected menuModel", updated)
	}
	return got
}

func TestMenuCycleLanguageWrapsForward(t *testing.T) {
	m := newMenuModel() // focus on Language, index 0 = English
	right := tea.KeyMsg{Type: tea.KeyRight}

	m = pressKey(t, m, right)
	if got := languageOptions[m.langIndex]; got != textgen.Hebrew {
		t.Fatalf("after 1 Right, language = %v, want Hebrew", got)
	}
	m = pressKey(t, m, right)
	if got := languageOptions[m.langIndex]; got != textgen.Russian {
		t.Fatalf("after 2 Right, language = %v, want Russian", got)
	}
	m = pressKey(t, m, right)
	if got := languageOptions[m.langIndex]; got != textgen.English {
		t.Fatalf("after 3 Right (wrap), language = %v, want English", got)
	}
}

func TestMenuCycleLanguageWrapsBackward(t *testing.T) {
	m := newMenuModel() // focus on Language, index 0 = English
	left := tea.KeyMsg{Type: tea.KeyLeft}

	m = pressKey(t, m, left)
	if got := languageOptions[m.langIndex]; got != textgen.Russian {
		t.Fatalf("after 1 Left (wrap backward), language = %v, want Russian", got)
	}
}

func TestMenuFieldNavClampTop(t *testing.T) {
	m := newMenuModel() // focus on top field (Language)
	up := tea.KeyMsg{Type: tea.KeyUp}

	m = pressKey(t, m, up)
	if m.focus != fieldLanguage {
		t.Errorf("Up on top field changed focus to %d; want fieldLanguage (clamp)", m.focus)
	}
}

func TestMenuFieldNavClampBottom(t *testing.T) {
	m := newMenuModel()
	down := tea.KeyMsg{Type: tea.KeyDown}

	// Navigate to the bottom field (Start).
	for m.focus != fieldStart {
		m = pressKey(t, m, down)
	}
	// One more Down must clamp.
	m = pressKey(t, m, down)
	if m.focus != fieldStart {
		t.Errorf("Down on bottom field changed focus to %d; want fieldStart (clamp)", m.focus)
	}
}

func TestMenuStartEmitsStartSessionMsg(t *testing.T) {
	m := newMenuModel()
	down := tea.KeyMsg{Type: tea.KeyDown}

	// Navigate focus to Start, leaving default selections in place.
	for m.focus != fieldStart {
		m = pressKey(t, m, down)
	}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if _, ok := updated.(menuModel); !ok {
		t.Fatalf("Update returned %T, expected menuModel", updated)
	}
	if cmd == nil {
		t.Fatal("Enter on Start returned a nil command; expected a startSessionMsg emitter")
	}

	msg := cmd()
	start, ok := msg.(startSessionMsg)
	if !ok {
		t.Fatalf("command produced %T, expected startSessionMsg", msg)
	}
	if start.language != textgen.English {
		t.Errorf("start.language = %v, want English", start.language)
	}
	if start.difficulty != textgen.Beginner {
		t.Errorf("start.difficulty = %v, want Beginner", start.difficulty)
	}
	if start.wordCount != 50 {
		t.Errorf("start.wordCount = %d, want 50", start.wordCount)
	}
}

func TestMenuEnterOffStartIsNoOp(t *testing.T) {
	m := newMenuModel() // focus on Language, not Start

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Errorf("Enter off Start returned a non-nil command; expected no-op, got %T", cmd())
	}
}

// TestMenuStartUsesChangedSelection proves a NON-default selection propagates
// into startSessionMsg — the point of the explicit option slices (no iota==index
// coupling). Every other test uses index 0/0/1 (English/Beginner/50), so a
// mismatched slice→enum mapping would slip through them.
func TestMenuStartUsesChangedSelection(t *testing.T) {
	m := newMenuModel()

	// Language: English -> Hebrew.
	m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyRight})
	// Difficulty: Beginner -> Easy.
	m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyRight})
	// Length: 50 -> 75.
	m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyRight})

	for m.focus != fieldStart {
		m = pressKey(t, m, tea.KeyMsg{Type: tea.KeyDown})
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on Start returned a nil command; expected a startSessionMsg emitter")
	}
	start, ok := cmd().(startSessionMsg)
	if !ok {
		t.Fatalf("command produced %T, expected startSessionMsg", cmd())
	}
	if start.language != textgen.Hebrew {
		t.Errorf("start.language = %v, want Hebrew", start.language)
	}
	if start.difficulty != textgen.Easy {
		t.Errorf("start.difficulty = %v, want Easy", start.difficulty)
	}
	if start.wordCount != 75 {
		t.Errorf("start.wordCount = %d, want 75", start.wordCount)
	}
}
