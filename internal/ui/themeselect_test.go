package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/siarheistsiapanau/typing-trainer/internal/session"
)

// openThemeSelect drives the root from the menu into the theme-select screen
// by pressing "t" and then delivering the resulting openThemeSelectMsg command
// (mirroring startTyping's pattern for startSessionMsg), and returns the
// resulting Model.
func openThemeSelect(t *testing.T, m Model) Model {
	t.Helper()
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	if cmd == nil {
		t.Fatal("pressing 't' on the menu returned a nil command; expected one yielding openThemeSelectMsg")
	}
	msg := cmd()
	if _, ok := msg.(openThemeSelectMsg); !ok {
		t.Fatalf("expected openThemeSelectMsg from 't' command, got %T", msg)
	}
	updated, _ = m.Update(msg)
	m, ok = updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", updated)
	}
	if m.screen != screenThemeSelect {
		t.Fatalf("expected screenThemeSelect after 't', got %d", m.screen)
	}
	return m
}

// TestOpenThemeSelectPresetsCursorToActiveTheme covers the I/O matrix's "Open
// from menu" scenario: pressing "t" on the menu reaches screenThemeSelect
// with the list cursor preset to the currently active theme.
func TestOpenThemeSelectPresetsCursorToActiveTheme(t *testing.T) {
	m := newModel()
	m.theme = MidnightTheme

	m = openThemeSelect(t, m)

	idx := m.themeselect.list.Index()
	items := m.themeselect.list.Items()
	if idx < 0 || idx >= len(items) {
		t.Fatalf("themeselect list cursor index %d out of range for %d items", idx, len(items))
	}
	item, ok := items[idx].(themeItem)
	if !ok {
		t.Fatalf("themeselect list item at cursor is %T, want themeItem", items[idx])
	}
	if item.theme.Name != MidnightTheme.Name {
		t.Errorf("themeselect cursor preset to %q, want active theme %q", item.theme.Name, MidnightTheme.Name)
	}
}

// TestThemeSelectEnterAppliesThemeAndReturnsToMenu covers the I/O matrix's
// "Select a theme" scenario: Enter on a non-active entry sets m.theme and
// returns to screenMenu with prior menu selections intact.
func TestThemeSelectEnterAppliesThemeAndReturnsToMenu(t *testing.T) {
	m := newModel() // DefaultTheme active

	// Change a menu selection before opening the theme-select screen, so we
	// can assert it survives the round trip.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	wantLangIndex := m.menu.langIndex
	if wantLangIndex == 0 {
		t.Fatal("test setup: expected langIndex to change after KeyRight")
	}

	m = openThemeSelect(t, m)

	// Move the cursor down to a non-active entry (Themes[0] is DefaultTheme,
	// the currently active theme; Themes has >= 2 entries per
	// TestAtLeastTwoPredefinedThemesExist).
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	idx := m.themeselect.list.Index()
	wantItem, ok := m.themeselect.list.Items()[idx].(themeItem)
	if !ok {
		t.Fatalf("themeselect list item at cursor is not a themeItem")
	}
	if wantItem.theme.Name == DefaultTheme.Name {
		t.Fatalf("test setup: cursor still on the active theme %q after KeyDown", DefaultTheme.Name)
	}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("Enter on theme-select returned a nil command; expected one yielding themeSelectedMsg")
	}
	msg := cmd()
	sel, ok := msg.(themeSelectedMsg)
	if !ok {
		t.Fatalf("expected themeSelectedMsg from Enter command, got %T", msg)
	}

	updated, _ = m.Update(sel)
	m = updated.(Model)

	if m.screen != screenMenu {
		t.Errorf("after Enter+themeSelectedMsg: screen = %d, want %d (menu)", m.screen, screenMenu)
	}
	if m.theme.Name != wantItem.theme.Name {
		t.Errorf("m.theme.Name = %q, want %q", m.theme.Name, wantItem.theme.Name)
	}
	if m.menu.langIndex != wantLangIndex {
		t.Errorf("prior menu selection not preserved: langIndex = %d, want %d", m.menu.langIndex, wantLangIndex)
	}
}

// TestThemeSelectEscReturnsToMenuWithoutChangingTheme covers the I/O matrix's
// "Cancel without selecting" scenario.
func TestThemeSelectEscReturnsToMenuWithoutChangingTheme(t *testing.T) {
	m := newModel()
	wantTheme := m.theme.Name

	m = openThemeSelect(t, m)

	// Navigate without pressing Enter.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)

	if m.screen != screenMenu {
		t.Errorf("ESC on theme-select: screen = %d, want %d (menu)", m.screen, screenMenu)
	}
	if m.theme.Name != wantTheme {
		t.Errorf("ESC on theme-select changed theme to %q, want unchanged %q", m.theme.Name, wantTheme)
	}
	if cmd != nil {
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Error("ESC on theme-select returned tea.Quit; expected a return to the menu, not quit")
		}
	}
}

// TestThemeSelectStrayQuitKeyIsNoOp covers the I/O matrix's "Stray quit-like
// key" scenario: "q" must not fire the embedded list's own quit keybinding.
func TestThemeSelectStrayQuitKeyIsNoOp(t *testing.T) {
	m := newModel()

	m = openThemeSelect(t, m)

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = updated.(Model)

	if m.screen != screenThemeSelect {
		t.Errorf("'q' on theme-select: screen = %d, want %d (themeselect, no-op)", m.screen, screenThemeSelect)
	}
	if cmd != nil {
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Error("'q' on theme-select returned tea.Quit; DisableQuitKeybindings() should have prevented this")
		}
	}
}

// TestOpenThemeSelectAvailableFromNonDefaultFocusField proves the Themes ("t")
// binding opens the theme-select screen regardless of which menu field is
// focused, not just the default fieldLanguage -- menuModel.Update's Themes
// case sits in the same flat key.Matches switch as Up/Down/Left/Right/Start,
// unguarded by m.focus.
func TestOpenThemeSelectAvailableFromNonDefaultFocusField(t *testing.T) {
	m := newModel()

	// Move focus off the default fieldLanguage before opening theme-select.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.menu.focus == fieldLanguage {
		t.Fatal("test setup: expected focus to move off fieldLanguage after two KeyDown presses")
	}

	m = openThemeSelect(t, m)

	if m.screen != screenThemeSelect {
		t.Errorf("'t' with focus on field %d: screen = %d, want %d (themeselect)", m.menu.focus, m.screen, screenThemeSelect)
	}
}

// TestThemeSelectWindowSizeResizesList proves tea.WindowSizeMsg reaches
// themeSelectModel.Update and resizes the embedded list, mirroring every
// other screen's resize handling.
func TestThemeSelectWindowSizeResizesList(t *testing.T) {
	m := newModel()
	m = openThemeSelect(t, m)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = updated.(Model)

	w, h := m.themeselect.list.Width(), m.themeselect.list.Height()
	if w != 100 || h != 40 {
		t.Errorf("themeselect list size after WindowSizeMsg = (%d, %d), want (100, 40)", w, h)
	}
}

// TestThemeSelectEnterFlowRerendersOtherScreens covers the acceptance
// criterion end-to-end (not just m.theme's value): a theme picked via the
// picker's Enter flow changes what the typing and results screens actually
// render, not only what TestViewReflectsActiveThemeSwap already proves in
// isolation about m.theme swaps in general.
func TestThemeSelectEnterFlowRerendersOtherScreens(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	defer lipgloss.SetColorProfile(prev)

	m := newModel()
	m.theme = DefaultTheme
	m.typing = newTypingModel(session.NewSession("abc"), 80, 24)
	m.results = newResultsModel(fixedSnapshot(), 1, 80, 24)

	beforeTyping := m.typing.View(m.theme)
	beforeResults := m.results.View(m.theme)

	m = openThemeSelect(t, m)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown}) // move off the active (Default) entry
	m = updated.(Model)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("Enter on theme-select returned a nil command; expected one yielding themeSelectedMsg")
	}
	updated, _ = m.Update(cmd())
	m = updated.(Model)

	if m.theme.Name == DefaultTheme.Name {
		t.Fatalf("test setup: expected a non-default theme to be applied, got %q", m.theme.Name)
	}

	afterTyping := m.typing.View(m.theme)
	afterResults := m.results.View(m.theme)

	if afterTyping == beforeTyping {
		t.Error("typing screen View() unchanged after picking a new theme via the theme-select screen")
	}
	if afterResults == beforeResults {
		t.Error("results screen View() unchanged after picking a new theme via the theme-select screen")
	}
}
