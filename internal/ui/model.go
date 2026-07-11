package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/siarheistsiapanau/typing-trainer/internal/session"
	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

// screenID identifies which screen the root Model is currently routing to.
type screenID int

const (
	screenMenu screenID = iota
	screenTyping
	screenResults
	screenThemeSelect
)

// screen is the composition shape every per-screen struct implements (AD-2).
// Only placeholder screens exist this story; real screens land in later stories.
type screen interface {
	Update(tea.Msg) (screen, tea.Cmd)
	View() string
}

// Model is the single root tea.Model that runs the program (AD-1). It holds the
// current screen-state enum, the last known terminal dimensions, each screen's
// state, and — as sole owner (AD-5) — the text generator and active session.
type Model struct {
	screen        screenID
	width, height int

	menu    menuModel
	typing  typingModel
	gen     *textgen.Generator
	session *session.Session
}

// newModel constructs the initial root model routed to the menu screen.
func newModel() Model {
	return Model{
		screen: screenMenu,
		menu:   newMenuModel(),
		gen:    textgen.NewGenerator(),
	}
}

// Init implements tea.Model. No startup command is needed yet.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model. Global keys are resolved at the root (AD-3):
// Ctrl+C quits. Window resizes update the stored dimensions.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Store on the root, then fall through to forward to the active screen
		// so it can size itself.
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
	case startSessionMsg:
		// Root is the sole owner of the transition and the session (AD-5).
		text := m.gen.Generate(msg.language, msg.difficulty, msg.wordCount)
		m.session = session.NewSession(text)
		m.typing = newTypingModel(m.session, m.width, m.height)
		m.screen = screenTyping
		return m, nil
	}

	// Forward any non-consumed message to the active screen, routed by the
	// current screen enum.
	switch m.screen {
	case screenMenu:
		updated, cmd := m.menu.Update(msg)
		m.menu = updated.(menuModel)
		return m, cmd
	case screenTyping:
		updated, cmd := m.typing.Update(msg)
		m.typing = updated.(typingModel)
		// Root is the sole completion authority (AD-5): read IsComplete() after
		// forwarding and flip to results when the session is done.
		if m.session != nil && m.session.IsComplete() {
			m.screen = screenResults
		}
		return m, cmd
	}
	return m, nil
}

// View implements tea.Model and is pure (AD-9): it renders the full frame from
// Model state with no side effects. Real screens replace these placeholders.
func (m Model) View() string {
	switch m.screen {
	case screenMenu:
		return m.menu.View()
	case screenTyping:
		return m.typing.View()
	case screenResults:
		return "[results]"
	case screenThemeSelect:
		return "[theme select]"
	default:
		return "[menu]"
	}
}

// Run boots the Bubble Tea program with the root model and blocks until quit.
func Run() error {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
