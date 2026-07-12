package ui

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestAtLeastTwoPredefinedThemesExist covers the story AC "at least two
// predefined themes exist" (spec I/O matrix + Tasks & Acceptance).
func TestAtLeastTwoPredefinedThemesExist(t *testing.T) {
	if len(Themes) < 2 {
		t.Fatalf("len(Themes) = %d, want at least 2 predefined themes", len(Themes))
	}
}

// TestPredefinedThemesAreDistinct asserts every pair of predefined themes
// differs in at least one style, so a future selector (Story 3.2) actually
// has something to switch between.
func TestPredefinedThemesAreDistinct(t *testing.T) {
	for i := 0; i < len(Themes); i++ {
		for j := i + 1; j < len(Themes); j++ {
			a, b := Themes[i], Themes[j]
			if themesEqual(a, b) {
				t.Errorf("Themes[%d] (%s) and Themes[%d] (%s) are not distinct", i, a.Name, j, b.Name)
			}
		}
	}
}

// themesEqual reports whether two themes render identically across every
// style field, comparing each field's full lipgloss.Style value (not just a
// subset of properties) so a theme differing only in, say, Bold or Padding is
// still correctly detected as distinct.
func themesEqual(a, b Theme) bool {
	af := themeStyleFields(a)
	bf := themeStyleFields(b)
	for name, sa := range af {
		sb := bf[name]
		if !reflect.DeepEqual(sa, sb) {
			return false
		}
	}
	return true
}

// themeStyleFields returns every named lipgloss.Style field on a Theme, so
// tests can iterate them without hand-maintaining a parallel field list.
func themeStyleFields(th Theme) map[string]lipgloss.Style {
	return map[string]lipgloss.Style{
		"MenuTitle":             th.MenuTitle,
		"MenuLabel":             th.MenuLabel,
		"MenuFocused":           th.MenuFocused,
		"MenuValue":             th.MenuValue,
		"MenuStart":             th.MenuStart,
		"MenuSelectedValue":     th.MenuSelectedValue,
		"CellMatched":           th.CellMatched,
		"CellMismatched":        th.CellMismatched,
		"CellCursor":            th.CellCursor,
		"CellUntyped":           th.CellUntyped,
		"TypingRefPane":         th.TypingRefPane,
		"TypingInputPane":       th.TypingInputPane,
		"TypingStatusPane":      th.TypingStatusPane,
		"ResultsTitle":          th.ResultsTitle,
		"ResultsLine":           th.ResultsLine,
		"ResultsButton":         th.ResultsButton,
		"ResultsSelectedButton": th.ResultsSelectedButton,
	}
}

// TestPredefinedThemesCompleteNoZeroValueStyles asserts every predefined
// theme supplies a complete set of styles: no style field is left at its
// lipgloss.Style zero value (which would silently fall back to no styling).
func TestPredefinedThemesCompleteNoZeroValueStyles(t *testing.T) {
	zero := lipgloss.NewStyle()
	for _, th := range Themes {
		for name, s := range themeStyleFields(th) {
			if reflect.DeepEqual(s, zero) {
				t.Errorf("theme %q: style %s is the zero-value lipgloss.Style (missing/unset)", th.Name, name)
			}
		}
	}
}

// TestDefaultThemeMatchesOriginalColors asserts DefaultTheme reproduces
// today's exact original hardcoded ANSI-256 palette (menu.go:179-186,
// typing.go:33-38/207-220, results.go:71-77), so adopting the theme
// abstraction causes no visual regression.
func TestDefaultThemeMatchesOriginalColors(t *testing.T) {
	tests := []struct {
		name  string
		got   lipgloss.Style
		want  lipgloss.Style
		field string
	}{
		{"MenuTitle", DefaultTheme.MenuTitle, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1), "foreground 205"},
		{"MenuFocused", DefaultTheme.MenuFocused, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")), "foreground 205"},
		{"MenuValue", DefaultTheme.MenuValue, lipgloss.NewStyle().Foreground(lipgloss.Color("252")), "foreground 252"},
		{"MenuSelectedValue", DefaultTheme.MenuSelectedValue, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")), "foreground 42"},
		{"CellMatched", DefaultTheme.CellMatched, lipgloss.NewStyle().Foreground(lipgloss.Color("42")), "foreground 42"},
		{"CellMismatched", DefaultTheme.CellMismatched, lipgloss.NewStyle().Foreground(lipgloss.Color("196")), "foreground 196"},
		{"CellCursor", DefaultTheme.CellCursor, lipgloss.NewStyle().Foreground(lipgloss.Color("226")), "foreground 226"},
		{"CellUntyped", DefaultTheme.CellUntyped, lipgloss.NewStyle().Foreground(lipgloss.Color("252")), "foreground 252"},
		{"TypingRefPane", DefaultTheme.TypingRefPane, lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("42")).Padding(0, 1), "border foreground 42"},
		{"TypingInputPane", DefaultTheme.TypingInputPane, lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("39")).Padding(0, 1), "border foreground 39"},
		{"TypingStatusPane", DefaultTheme.TypingStatusPane, lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("226")).Padding(0, 1), "border foreground 226"},
		{"ResultsTitle", DefaultTheme.ResultsTitle, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1), "foreground 205"},
		{"ResultsLine", DefaultTheme.ResultsLine, lipgloss.NewStyle().Foreground(lipgloss.Color("252")), "foreground 252"},
		{"ResultsButton", DefaultTheme.ResultsButton, lipgloss.NewStyle().Padding(0, 2).Foreground(lipgloss.Color("252")), "foreground 252"},
		{"ResultsSelectedButton", DefaultTheme.ResultsSelectedButton, lipgloss.NewStyle().Padding(0, 2).Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42")), "foreground 0 / background 42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.Render("x") != tt.want.Render("x") {
				t.Errorf("DefaultTheme.%s does not render like the original hardcoded style (%s): got %q, want %q",
					tt.name, tt.field, tt.got.Render("x"), tt.want.Render("x"))
			}
		})
	}
}

// TestDefaultThemeIsRootDefault asserts newModel() wires up DefaultTheme as
// the root Model's active theme, per the startup-default I/O matrix entry.
func TestDefaultThemeIsRootDefault(t *testing.T) {
	m := newModel()
	if m.theme.Name != DefaultTheme.Name {
		t.Errorf("newModel().theme.Name = %q, want %q", m.theme.Name, DefaultTheme.Name)
	}
}

// TestThemesHaveDistinctNames asserts every entry in Themes has a distinct
// Name. Story 3.2's theme-select screen keys/matches themes by Name (preset
// cursor on open, apply-on-Enter), so a duplicate Name would make selection
// ambiguous; this invariant was previously unenforced (deferred-work.md's
// Theme.Name item) and this story is the first consumer that depends on it.
func TestThemesHaveDistinctNames(t *testing.T) {
	seen := make(map[string]int, len(Themes))
	for i, th := range Themes {
		if first, ok := seen[th.Name]; ok {
			t.Errorf("Themes[%d] and Themes[%d] share the same Name %q; names must be distinct", first, i, th.Name)
			continue
		}
		seen[th.Name] = i
	}
}
