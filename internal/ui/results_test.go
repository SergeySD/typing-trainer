package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// fixedSnapshot is the results I/O-matrix snapshot: elapsed 90s, correct 40,
// errors 5, accuracy 88.9%.
func fixedSnapshot() uiMetrics {
	return uiMetrics{
		Elapsed:  90 * time.Second,
		Typed:    45,
		Total:    45,
		Correct:  40,
		Errors:   5,
		Accuracy: 88.9,
		WPM:      42.0,
	}
}

func TestResultsViewContainsParityLabels(t *testing.T) {
	m := newResultsModel(fixedSnapshot(), 1, 80, 24)
	view := m.View(DefaultTheme)

	wants := []string{
		"Session Complete!",
		"Total Time: 90.0 seconds",
		"Correct Characters: 40",
		"Errors: 5",
		"Accuracy: 88.9%",
		"New Session",
		"Exit",
	}
	for _, want := range wants {
		if !strings.Contains(view, want) {
			t.Errorf("results View() missing %q\ngot:\n%s", want, view)
		}
	}
}

func TestResultsViewOmitsWPM(t *testing.T) {
	m := newResultsModel(fixedSnapshot(), 1, 80, 24)
	if strings.Contains(m.View(DefaultTheme), "WPM") {
		t.Errorf("results View() should not show WPM (legacy parity), got:\n%s", m.View(DefaultTheme))
	}
}

func TestResultsZeroValueViewNonEmpty(t *testing.T) {
	var m resultsModel
	if m.View(DefaultTheme) == "" {
		t.Error("zero-value resultsModel View() returned empty string")
	}
}

func TestResultsEnterChoice0EmitsReturnToMenu(t *testing.T) {
	m := newResultsModel(fixedSnapshot(), 1, 80, 24) // choice defaults to 0

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on choice 0 returned a nil command; expected returnToMenuMsg")
	}
	if _, ok := cmd().(returnToMenuMsg); !ok {
		t.Errorf("expected returnToMenuMsg from Enter on choice 0, got %T", cmd())
	}
}

func TestResultsEnterChoice1Quits(t *testing.T) {
	m := newResultsModel(fixedSnapshot(), 1, 80, 24)

	// Move selection to Exit (choice 1).
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(resultsModel)
	if m.choice != 1 {
		t.Fatalf("expected choice 1 after Right, got %d", m.choice)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on choice 1 returned a nil command; expected tea.Quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg from Enter on choice 1, got %T", cmd())
	}
}

func TestResultsNavigationTogglesChoice(t *testing.T) {
	cases := []struct {
		name string
		key  tea.KeyMsg
	}{
		{"left", tea.KeyMsg{Type: tea.KeyLeft}},
		{"right", tea.KeyMsg{Type: tea.KeyRight}},
		{"tab", tea.KeyMsg{Type: tea.KeyTab}},
		{"shift+tab", tea.KeyMsg{Type: tea.KeyShiftTab}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newResultsModel(fixedSnapshot(), 1, 80, 24) // choice 0

			updated, _ := m.Update(tc.key)
			m = updated.(resultsModel)
			if m.choice != 1 {
				t.Errorf("%s did not toggle choice to 1, got %d", tc.name, m.choice)
			}

			updated, _ = m.Update(tc.key)
			m = updated.(resultsModel)
			if m.choice != 0 {
				t.Errorf("%s did not toggle choice back to 0, got %d", tc.name, m.choice)
			}
		})
	}
}

func TestResultsStoresWindowSize(t *testing.T) {
	var m resultsModel
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	got := updated.(resultsModel)
	if got.width != 120 || got.height != 40 {
		t.Errorf("expected dimensions 120x40, got %dx%d", got.width, got.height)
	}
}

func TestResultsIgnoresOtherKeys(t *testing.T) {
	m := newResultsModel(fixedSnapshot(), 1, 80, 24)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	got := updated.(resultsModel)
	if cmd != nil {
		t.Errorf("ordinary key returned a non-nil command; expected nil")
	}
	if got.choice != 0 {
		t.Errorf("ordinary key changed choice from 0 to %d; expected no-op", got.choice)
	}
}
