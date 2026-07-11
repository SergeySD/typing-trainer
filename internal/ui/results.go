package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// resultsTickMsg is the epoch-guarded auto-advance tick emitted by the tea.Tick
// scheduled at the typing→results transition (AD-8/AD-12: origin-named, unique).
// The root ignores any tick whose epoch differs from its current epoch, so
// choosing an option (which bumps the epoch) cancels the pending auto-return.
type resultsTickMsg struct {
	epoch int
}

// returnToMenuMsg is emitted by the results screen when the user chooses
// "New Session" (AD-5/AD-12: origin-named, unique). The results screen owns no
// transition; the root consumes this to reset to the difficulty menu — mirroring
// menu.go emitting startSessionMsg.
type returnToMenuMsg struct{}

// resultsModel renders an immutable metrics snapshot captured at completion
// (AD-5) and offers "New Session"/"Exit" buttons. It implements the screen
// interface (AD-2). It never reads the live session and never self-transitions;
// it emits messages the root consumes.
type resultsModel struct {
	metrics       uiMetrics
	epoch         int
	choice        int // 0 = New Session, 1 = Exit
	width, height int
}

// newResultsModel builds a results screen from the immutable snapshot captured
// at the typing→results transition, carrying the epoch token and dimensions.
func newResultsModel(m uiMetrics, epoch, w, h int) resultsModel {
	return resultsModel{
		metrics: m,
		epoch:   epoch,
		choice:  0,
		width:   w,
		height:  h,
	}
}

// Update implements the screen interface. Left/Right and Tab/Shift+Tab toggle
// the selected button; Enter emits returnToMenuMsg (choice 0) or quits (choice
// 1). WindowSizeMsg dimensions are stored. Other keys are ignored (AD-3/AD-5).
func (m resultsModel) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyLeft, tea.KeyRight, tea.KeyTab, tea.KeyShiftTab:
			m.choice = 1 - m.choice
			return m, nil
		case tea.KeyEnter:
			if m.choice == 0 {
				return m, func() tea.Msg { return returnToMenuMsg{} }
			}
			return m, tea.Quit
		}
	}
	return m, nil
}

var (
	resultsTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	resultsLineStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	resultsButtonStyle   = lipgloss.NewStyle().Padding(0, 2).Foreground(lipgloss.Color("252"))
	resultsSelectedStyle = lipgloss.NewStyle().Padding(0, 2).Bold(true).
				Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42"))
)

// View implements the screen interface. It is a pure lipgloss composition (AD-9)
// of legacy-parity labels from the immutable snapshot plus the two buttons with a
// visible highlight on the selected one. Non-empty even for a zero-value model.
// WPM is intentionally omitted (legacy parity).
func (m resultsModel) View() string {
	title := resultsTitleStyle.Render("Session Complete!")

	stats := lipgloss.JoinVertical(
		lipgloss.Left,
		resultsLineStyle.Render(fmt.Sprintf("Total Time: %.1f seconds", m.metrics.Elapsed.Seconds())),
		resultsLineStyle.Render(fmt.Sprintf("Correct Characters: %d", m.metrics.Correct)),
		resultsLineStyle.Render(fmt.Sprintf("Errors: %d", m.metrics.Errors)),
		resultsLineStyle.Render(fmt.Sprintf("Accuracy: %.1f%%", m.metrics.Accuracy)),
	)

	newSession := "New Session"
	exit := "Exit"
	if m.choice == 0 {
		newSession = resultsSelectedStyle.Render(newSession)
		exit = resultsButtonStyle.Render(exit)
	} else {
		newSession = resultsButtonStyle.Render(newSession)
		exit = resultsSelectedStyle.Render(exit)
	}
	buttons := lipgloss.JoinHorizontal(lipgloss.Top, newSession, "  ", exit)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		stats,
		"",
		buttons,
	)
}

// ensure resultsModel satisfies the screen interface at compile time.
var _ screen = resultsModel{}
