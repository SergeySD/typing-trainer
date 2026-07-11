package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

// startSessionMsg is emitted by the menu screen when the user chooses "Start".
// The root Model (sole owner of the screen transition and *session.Session,
// AD-5) consumes it to generate text and begin a typing session (AD-12:
// origin-named, unique).
type startSessionMsg struct {
	language   textgen.Language
	difficulty textgen.DifficultyLevel
	wordCount  int
}

// openThemeSelectMsg is emitted by the menu screen when the user presses the
// Themes key. The root Model (sole transition authority, AD-5) consumes it to
// construct the theme-select screen and switch to it; the menu never flips
// m.screen itself (AD-12: origin-named, unique).
type openThemeSelectMsg struct{}

// focusField enumerates the menu's selectable fields in top-to-bottom order.
type focusField int

const (
	fieldLanguage focusField = iota
	fieldDifficulty
	fieldLength
	fieldStart
)

// Explicit option slices. Values are stored and indexed directly so the menu
// never relies on iota==index coupling between focus order and the textgen
// enums.
var (
	languageOptions   = []textgen.Language{textgen.English, textgen.Hebrew, textgen.Russian}
	difficultyOptions = []textgen.DifficultyLevel{textgen.Beginner, textgen.Easy, textgen.Medium, textgen.Hard}
	wordCountOptions  = []int{25, 50, 75, 100}
)

// menuKeyMap holds the key bindings for the menu screen (bubbles/key).
type menuKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Left   key.Binding
	Right  key.Binding
	Start  key.Binding
	Themes key.Binding
}

// defaultMenuKeyMap returns the menu key bindings. Up/Down (and Tab) move field
// focus; Left/Right cycle the focused selector; Enter starts the session; "t"
// opens the theme-select screen.
func defaultMenuKeyMap() menuKeyMap {
	return menuKeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "shift+tab"),
			key.WithHelp("↑", "prev field"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "tab"),
			key.WithHelp("↓/tab", "next field"),
		),
		Left: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "prev option"),
		),
		Right: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "next option"),
		),
		Start: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "start"),
		),
		Themes: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "themes"),
		),
	}
}

// ShortHelp implements help.KeyMap.
func (k menuKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Left, k.Right, k.Start, k.Themes}
}

// FullHelp implements help.KeyMap.
func (k menuKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Up, k.Down}, {k.Left, k.Right}, {k.Start}, {k.Themes}}
}

// menuModel is the difficulty/language/length selection screen. It implements
// the screen interface (AD-2) and only emits startSessionMsg; it never creates
// the session or flips the screen itself (AD-5).
type menuModel struct {
	langIndex      int
	difficultyIdx  int
	wordCountIndex int

	focus focusField

	keys menuKeyMap
	help help.Model

	width, height int
}

// newMenuModel constructs the menu with legacy-matching defaults: English,
// Beginner, and word count 50 (index 1).
func newMenuModel() menuModel {
	return menuModel{
		langIndex:      0, // English
		difficultyIdx:  0, // Beginner
		wordCountIndex: 1, // 50
		focus:          fieldLanguage,
		keys:           defaultMenuKeyMap(),
		help:           help.New(),
	}
}

// Update implements the screen interface. Focus moves with clamp (no wrap
// across fields); option cycling wraps (mod len). Enter on "Start" returns a
// command emitting startSessionMsg. Unmapped keys are a no-op.
func (m menuModel) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.focus > fieldLanguage {
				m.focus--
			}
			return m, nil
		case key.Matches(msg, m.keys.Down):
			if m.focus < fieldStart {
				m.focus++
			}
			return m, nil
		case key.Matches(msg, m.keys.Left):
			m.cycleOption(-1)
			return m, nil
		case key.Matches(msg, m.keys.Right):
			m.cycleOption(1)
			return m, nil
		case key.Matches(msg, m.keys.Start):
			if m.focus == fieldStart {
				sel := startSessionMsg{
					language:   languageOptions[m.langIndex],
					difficulty: difficultyOptions[m.difficultyIdx],
					wordCount:  wordCountOptions[m.wordCountIndex],
				}
				return m, func() tea.Msg { return sel }
			}
			return m, nil
		case key.Matches(msg, m.keys.Themes):
			// Available from any focus field; the menu never flips m.screen
			// itself (AD-5) -- it only emits the request.
			return m, func() tea.Msg { return openThemeSelectMsg{} }
		}
	}
	return m, nil
}

// cycleOption advances the focused selector's index by delta, wrapping mod len.
// It has no effect when focus is on a non-selector field (e.g. Start).
func (m *menuModel) cycleOption(delta int) {
	switch m.focus {
	case fieldLanguage:
		m.langIndex = wrapIndex(m.langIndex+delta, len(languageOptions))
	case fieldDifficulty:
		m.difficultyIdx = wrapIndex(m.difficultyIdx+delta, len(difficultyOptions))
	case fieldLength:
		m.wordCountIndex = wrapIndex(m.wordCountIndex+delta, len(wordCountOptions))
	}
}

// wrapIndex returns i modulo n, normalized into [0, n).
func wrapIndex(i, n int) int {
	return ((i % n) + n) % n
}

// View implements the screen interface. It is a pure lipgloss composition (AD-9)
// of a title, three labeled selectors, a Start action, and a help footer,
// styled exclusively via the theme passed in at render time (AD-7).
func (m menuModel) View(theme Theme) string {
	title := theme.MenuTitle.Render("Typing Trainer")

	langRow := m.selectorRow(theme, "Language", textgen.GetLanguageName(languageOptions[m.langIndex]), m.focus == fieldLanguage)
	diffRow := m.selectorRow(theme, "Difficulty", textgen.GetDifficultyName(difficultyOptions[m.difficultyIdx]), m.focus == fieldDifficulty)
	lenRow := m.selectorRow(theme, "Length", fmt.Sprintf("%d words", wordCountOptions[m.wordCountIndex]), m.focus == fieldLength)

	start := "Start"
	if m.focus == fieldStart {
		start = theme.MenuFocused.Render("> Start <")
	} else {
		start = theme.MenuValue.Render("  Start")
	}
	startRow := theme.MenuStart.Render(start)

	footer := m.help.View(m.keys)

	body := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		langRow,
		diffRow,
		lenRow,
		startRow,
		"",
		footer,
	)

	return body
}

// selectorRow renders a single labeled selector: "Label  ‹ value ›". The value
// is highlighted when its field is focused. Styles are sourced from the given
// theme (AD-7).
func (m menuModel) selectorRow(theme Theme, label, value string, focused bool) string {
	labelStyle := theme.MenuLabel
	if focused {
		labelStyle = labelStyle.Bold(theme.MenuFocused.GetBold()).Foreground(theme.MenuFocused.GetForeground())
	}

	var rendered string
	if focused {
		rendered = theme.MenuFocused.Render("‹ ") + theme.MenuSelectedValue.Render(value) + theme.MenuFocused.Render(" ›")
	} else {
		rendered = theme.MenuValue.Render("  " + value)
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render(label),
		rendered,
	)
}

// ensure menuModel satisfies the screen interface at compile time.
var _ screen = menuModel{}
