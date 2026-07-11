package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// themeSelectedMsg is emitted by the theme-select screen when the user
// presses Enter on a highlighted entry (AD-5/AD-12: origin-named, unique).
// The root Model (sole transition authority) consumes it to replace the
// active theme and return to the menu.
type themeSelectedMsg struct {
	theme Theme
}

// themeItem adapts a Theme to bubbles/list's Item interface (keyed by Name)
// and to DefaultItem, so it renders via list.NewDefaultDelegate.
type themeItem struct {
	theme Theme
}

// Title implements list.DefaultItem.
func (i themeItem) Title() string { return i.theme.Name }

// Description implements list.DefaultItem. Always empty: the delegate is
// constructed with ShowDescription = false, so this is never displayed.
func (i themeItem) Description() string { return "" }

// FilterValue implements list.Item.
func (i themeItem) FilterValue() string { return i.theme.Name }

// themeSelectModel is the theme-select screen (AD-7/CAP-4): a bubbles/list
// listing every predefined Theme by name. It implements the screen interface
// (AD-2). It deliberately has no width/height fields of its own -- unlike
// menuModel/typingModel/resultsModel -- because list.Model already owns and
// manages its own size via SetSize, and this screen does no custom layout
// math on top of it.
type themeSelectModel struct {
	list list.Model
}

// newThemeSelectModel builds the theme-select list from the package-level
// Themes slice (theme.go), one themeItem per entry, presetting the cursor to
// whichever entry's Name matches the currently active theme.
func newThemeSelectModel(active Theme, width, height int) themeSelectModel {
	items := make([]list.Item, len(Themes))
	activeIndex := 0
	for i, th := range Themes {
		items[i] = themeItem{theme: th}
		if th.Name == active.Name {
			activeIndex = i
		}
	}

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetHeight(1)

	l := list.New(items, delegate, width, height)
	l.Title = "Select Theme"

	// bubbles/list's default KeyMap.Quit is bound to "q" and would otherwise
	// call tea.Quit from inside list.Model.Update -- disable it, since
	// quitting from this screen is not a documented control anywhere else in
	// the app.
	l.DisableQuitKeybindings()

	// Themes is a short, fixed list -- filtering (bound to "/" by default)
	// has no use here, and leaving it enabled collides with root's global
	// Backspace-swallow (a filter typo becomes uncorrectable), root's
	// KeyEsc-always-returns-to-menu handling, and this screen's own
	// unconditional Enter interception below.
	l.SetFilteringEnabled(false)

	l.Select(activeIndex)

	helpKeys := func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		}
	}
	l.AdditionalShortHelpKeys = helpKeys
	l.AdditionalFullHelpKeys = helpKeys

	return themeSelectModel{list: l}
}

// Update implements the screen interface. list.Model has no built-in "choose"
// action, so Enter is intercepted here and emits themeSelectedMsg carrying
// the selected theme; tea.WindowSizeMsg resizes the embedded list (mirroring
// every other screen's resize handling); every other message -- including
// plain up/down navigation -- is forwarded to m.list.Update.
func (m themeSelectModel) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
		return m, nil
	case tea.KeyMsg:
		if msg.Type == tea.KeyEnter {
			if item, ok := m.list.SelectedItem().(themeItem); ok {
				selected := item.theme
				return m, func() tea.Msg { return themeSelectedMsg{theme: selected} }
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View implements the screen interface. Per the spec's Never clause, this
// screen renders via list.Model's own built-in title/item/help styling (an
// accepted third-party-default precedent, same as the existing unthemed help
// footer), not hand-styled lipgloss -- so the theme parameter is
// intentionally unused.
func (m themeSelectModel) View(theme Theme) string {
	return m.list.View()
}

// ensure themeSelectModel satisfies the screen interface at compile time.
var _ screen = themeSelectModel{}
