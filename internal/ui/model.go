package ui

import (
	"time"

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
// View takes the active Theme as a render-time argument (AD-7): screens read
// it from the root on every call and never cache their own copy.
type screen interface {
	Update(tea.Msg) (screen, tea.Cmd)
	View(theme Theme) string
}

// Model is the single root tea.Model that runs the program (AD-1). It holds the
// current screen-state enum, the last known terminal dimensions, each screen's
// state, the single active Theme (AD-7), and — as sole owner (AD-5) — the text
// generator and active session.
type Model struct {
	screen        screenID
	width, height int
	theme         Theme

	menu        menuModel
	typing      typingModel
	results     resultsModel
	themeselect themeSelectModel
	gen         *textgen.Generator
	session     *session.Session

	// epoch is a monotonic token guarding the results auto-advance (AD-8). It is
	// incremented on every entry into and exit out of the results screen; a
	// scheduled resultsTickMsg carries the epoch value at schedule time and is
	// ignored on arrival if it no longer matches, cancelling stale auto-returns.
	epoch int
}

// newModel constructs the initial root model routed to the menu screen.
func newModel() Model {
	return Model{
		screen: screenMenu,
		theme:  DefaultTheme,
		menu:   newMenuModel(),
		gen:    textgen.NewGenerator(),
	}
}

// Init implements tea.Model. No startup command is needed yet.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model. Global keys are resolved at the root before
// per-screen forwarding (AD-3): Ctrl+C quits; ESC shows results (typing screen
// with progress) or otherwise quits; Backspace is swallowed. Window resizes
// update the stored dimensions.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Store on the root, then fall through to forward to the active screen
		// so it can size itself.
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		// Global keys are resolved at the root before per-screen forwarding (AD-3),
		// with the root the sole transition authority (AD-5).
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			// ESC shows results only on the typing screen with progress typed
			// (parity with the retired build); everywhere else it quits.
			if m.screen == screenTyping && m.session != nil && m.session.GetProgress() > 0 {
				return m.transitionToResults()
			}
			if m.screen == screenThemeSelect {
				m.screen = screenMenu
				return m, nil
			}
			return m, tea.Quit
		case tea.KeyBackspace:
			// Backspace is captured and swallowed at the root: no correction, no
			// session mutation, no screen change.
			return m, nil
		}
	case startSessionMsg:
		// Root is the sole owner of the transition and the session (AD-5).
		text := m.gen.Generate(msg.language, msg.difficulty, msg.wordCount)
		m.session = session.NewSession(text)
		m.typing = newTypingModel(m.session, m.width, m.height)
		m.screen = screenTyping
		return m, nil
	case openThemeSelectMsg:
		// Root is the sole transition authority (AD-5); the menu only asked.
		// Screen-guard for symmetry with returnToMenuMsg: if the screen already
		// moved on (e.g. a race with startSessionMsg), this stale request is a
		// no-op rather than yanking the user out of whatever they're now doing.
		if m.screen != screenMenu {
			return m, nil
		}
		m.themeselect = newThemeSelectModel(m.theme, m.width, m.height)
		m.screen = screenThemeSelect
		return m, nil
	case themeSelectedMsg:
		// Replace the active theme and return to the menu; existing m.menu
		// state (language/difficulty/length selections) is left untouched.
		// Screen-guard for symmetry with returnToMenuMsg: if the user already
		// left the theme-select screen (e.g. ESC raced this message), the
		// stale selection is dropped rather than silently reapplied.
		if m.screen != screenThemeSelect {
			return m, nil
		}
		m.theme = msg.theme
		m.screen = screenMenu
		return m, nil
	case resultsTickMsg:
		// Epoch-guarded auto-advance (AD-8): drop stale ticks whose epoch no
		// longer matches (an option was already chosen), otherwise return to menu.
		if msg.epoch != m.epoch {
			return m, nil
		}
		return m.resetToMenu()
	case returnToMenuMsg:
		// "New Session" chosen on the results screen (AD-5). The root performs
		// the actual reset; bumping the epoch cancels the pending auto-return.
		// Screen-guard for symmetry with the epoch-guarded tick: if a matching
		// auto-advance tick already reset us to the menu (both were queued when
		// Enter landed at ~t=5s), this stale message is a no-op — never a second
		// reset that would discard the just-built menu.
		if m.screen != screenResults {
			return m, nil
		}
		return m.resetToMenu()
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
		// forwarding and flip to results when the session is done, via the shared
		// transition helper (also used by the ESC path).
		if m.session != nil && m.session.IsComplete() {
			return m.transitionToResults()
		}
		return m, cmd
	case screenResults:
		updated, cmd := m.results.Update(msg)
		m.results = updated.(resultsModel)
		return m, cmd
	case screenThemeSelect:
		updated, cmd := m.themeselect.Update(msg)
		m.themeselect = updated.(themeSelectModel)
		return m, cmd
	}
	return m, nil
}

// transitionToResults captures an immutable metrics snapshot of the current
// session (AD-10), bumps the epoch, builds the results screen, and schedules the
// 5-second epoch-guarded auto-advance (AD-8). It is the single completion
// transition shared by the IsComplete() path and the ESC path (AD-5), so the
// snapshot/epoch/tick logic is never duplicated.
func (m Model) transitionToResults() (tea.Model, tea.Cmd) {
	snap := deriveMetrics(m.session.ReferenceText, m.session.GetUserInput(), m.session.GetElapsedTime())
	m.epoch++
	ep := m.epoch
	m.results = newResultsModel(snap, ep, m.width, m.height)
	m.screen = screenResults
	return m, tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return resultsTickMsg{epoch: ep}
	})
}

// resetToMenu returns the root to the difficulty menu: a fresh menu, cleared
// session, and a bumped epoch so any pending results auto-advance tick is
// dropped as stale (AD-5/AD-8).
func (m Model) resetToMenu() (tea.Model, tea.Cmd) {
	m.screen = screenMenu
	m.menu = newMenuModel()
	m.session = nil
	m.epoch++
	return m, nil
}

// View implements tea.Model and is pure (AD-9): it renders the full frame from
// Model state with no side effects. The active theme is threaded into every
// screen's View() as a render-time argument (AD-7) — screens never cache
// their own copy.
func (m Model) View() string {
	switch m.screen {
	case screenMenu:
		return m.menu.View(m.theme)
	case screenTyping:
		return m.typing.View(m.theme)
	case screenResults:
		return m.results.View(m.theme)
	case screenThemeSelect:
		return m.themeselect.View(m.theme)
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
