package ui

import "github.com/charmbracelet/lipgloss"

// Theme groups every lipgloss.Style used across the menu, typing, and results
// screens into a single swappable value (AD-7). The active Theme lives on the
// root Model; screens read it from the root at render time via View(theme
// Theme) and never cache their own copy, so switching themes takes effect on
// the very next frame.
type Theme struct {
	// Name identifies the theme (e.g. for a future selector, Story 3.2).
	Name string

	// Menu styles (legacy menu.go:179-186).
	MenuTitle         lipgloss.Style
	MenuLabel         lipgloss.Style
	MenuFocused       lipgloss.Style
	MenuValue         lipgloss.Style
	MenuStart         lipgloss.Style
	MenuSelectedValue lipgloss.Style

	// Typing cell styles (legacy typing.go:33-38), feeding per-character
	// coloring via the single comparison predicate (AD-11).
	CellMatched    lipgloss.Style
	CellMismatched lipgloss.Style
	CellCursor     lipgloss.Style
	CellUntyped    lipgloss.Style

	// Typing pane border styles (legacy typing.go:207-220).
	TypingRefPane    lipgloss.Style
	TypingInputPane  lipgloss.Style
	TypingStatusPane lipgloss.Style

	// Results styles (legacy results.go:71-77).
	ResultsTitle          lipgloss.Style
	ResultsLine           lipgloss.Style
	ResultsButton         lipgloss.Style
	ResultsSelectedButton lipgloss.Style
}

// DefaultTheme reproduces today's original hardcoded ANSI-256 palette exactly
// (the same colors that were previously scattered across package-level vars
// in menu.go, typing.go, and results.go), so adopting the theme abstraction
// causes no visual regression.
var DefaultTheme = Theme{
	Name: "Default",

	MenuTitle:         lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1),
	MenuLabel:         lipgloss.NewStyle().Width(12),
	MenuFocused:       lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")),
	MenuValue:         lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
	MenuStart:         lipgloss.NewStyle().MarginTop(1),
	MenuSelectedValue: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),

	CellMatched:    lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	CellMismatched: lipgloss.NewStyle().Foreground(lipgloss.Color("196")),
	CellCursor:     lipgloss.NewStyle().Foreground(lipgloss.Color("226")),
	CellUntyped:    lipgloss.NewStyle().Foreground(lipgloss.Color("252")),

	TypingRefPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("42")).
		Padding(0, 1),
	TypingInputPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("39")).
		Padding(0, 1),
	TypingStatusPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("226")).
		Padding(0, 1),

	ResultsTitle:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1),
	ResultsLine:   lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
	ResultsButton: lipgloss.NewStyle().Padding(0, 2).Foreground(lipgloss.Color("252")),
	ResultsSelectedButton: lipgloss.NewStyle().Padding(0, 2).Bold(true).
		Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42")),
}

// MidnightTheme is a second predefined palette (cool blue/cyan accents in
// place of the default's pink/green) proving the Theme abstraction actually
// supports more than one value. Selecting it is out of scope for this story
// (Story 3.2 wires up the in-app selector); it exists here so the abstraction
// has something to select between.
var MidnightTheme = Theme{
	Name: "Midnight",

	MenuTitle:         lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).MarginBottom(1),
	MenuLabel:         lipgloss.NewStyle().Width(12),
	MenuFocused:       lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
	MenuValue:         lipgloss.NewStyle().Foreground(lipgloss.Color("246")),
	MenuStart:         lipgloss.NewStyle().MarginTop(1),
	MenuSelectedValue: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81")),

	CellMatched:    lipgloss.NewStyle().Foreground(lipgloss.Color("81")),
	CellMismatched: lipgloss.NewStyle().Foreground(lipgloss.Color("203")),
	CellCursor:     lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
	CellUntyped:    lipgloss.NewStyle().Foreground(lipgloss.Color("246")),

	TypingRefPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("81")).
		Padding(0, 1),
	TypingInputPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(0, 1),
	TypingStatusPane: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("220")).
		Padding(0, 1),

	ResultsTitle:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).MarginBottom(1),
	ResultsLine:   lipgloss.NewStyle().Foreground(lipgloss.Color("246")),
	ResultsButton: lipgloss.NewStyle().Padding(0, 2).Foreground(lipgloss.Color("246")),
	ResultsSelectedButton: lipgloss.NewStyle().Padding(0, 2).Bold(true).
		Foreground(lipgloss.Color("0")).Background(lipgloss.Color("81")),
}

// Themes lists every predefined theme in display order (Story 3.2's future
// selector iterates this slice). DefaultTheme is first, matching the value
// newModel() wires onto the root Model.
var Themes = []Theme{DefaultTheme, MidnightTheme}
