package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/siarheistsiapanau/typing-trainer/internal/session"
)

// StyledCell is the formatter→renderer intermediate (AD-9): a single reference
// (or input) rune carried in logical order alongside its logical index and the
// lipgloss style chosen for it. It is styled purely in logical order; bidi
// projection into visual order happens afterward via projectToVisual (AD-6).
type StyledCell struct {
	Rune  rune
	Index int
	Style lipgloss.Style
}

// compare is the single comparison predicate feeding all per-character coloring
// (AD-11). No second equality check may exist.
func compare(ref, in rune) bool {
	return ref == in
}

// Package-level cell styles, echoing menu.go's ANSI-256 palette: matched green
// ("42"), mismatched red ("196"), cursor yellow ("226"), untyped dim ("252").
var (
	cellMatchedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	cellMismatchedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	cellCursorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	cellUntypedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
)

// styleReference maps each reference rune to a StyledCell in logical order:
// typed cells win over the cursor — index i is matched/mismatched when
// i < len(input), the cursor (yellow) at i == len(input), and untyped beyond.
// Mirrors legacy formatter.go ordering exactly.
func styleReference(refRunes []rune, input []rune) []StyledCell {
	cells := make([]StyledCell, len(refRunes))
	for i, r := range refRunes {
		var style lipgloss.Style
		switch {
		case i < len(input):
			if compare(r, input[i]) {
				style = cellMatchedStyle
			} else {
				style = cellMismatchedStyle
			}
		case i == len(input):
			style = cellCursorStyle
		default:
			style = cellUntypedStyle
		}
		cells[i] = StyledCell{Rune: r, Index: i, Style: style}
	}
	return cells
}

// styleInput maps each typed rune to a StyledCell in logical order: green when
// it matches the reference at the same index, red when it mismatches, and red
// for excess beyond the reference length. No cursor. Mirrors legacy
// FormatInputText.
func styleInput(refRunes []rune, input []rune) []StyledCell {
	cells := make([]StyledCell, len(input))
	for i, r := range input {
		style := cellMismatchedStyle
		if i < len(refRunes) && compare(refRunes[i], r) {
			style = cellMatchedStyle
		}
		cells[i] = StyledCell{Rune: r, Index: i, Style: style}
	}
	return cells
}

// projectToVisual projects a logical-order []StyledCell into visual order via
// the given BidiMapping (AD-6): it walks mapping.VisualToLogical in visual
// order and appends cells[logicalIdx] whenever logicalIdx < len(cells). This
// lets a shorter, partially-typed inputCells slice project correctly against
// a mapping computed from the full reference text -- visual slots whose
// logical index hasn't been typed yet are simply skipped, so the rendered
// prefix keeps the same relative visual ordering it will have once typing
// completes. Each cell keeps its own style, so per-character colors travel
// with their runes through the projection. Render-only: scoring/comparison
// stays on logical order.
func projectToVisual(cells []StyledCell, mapping BidiMapping) []StyledCell {
	projected := make([]StyledCell, 0, len(cells))
	for _, logicalIdx := range mapping.VisualToLogical {
		if logicalIdx < len(cells) {
			projected = append(projected, cells[logicalIdx])
		}
	}
	return projected
}

// renderCells projects a []StyledCell to a string by rendering each cell's rune
// with its style, in order.
func renderCells(cells []StyledCell) string {
	var builder strings.Builder
	for _, cell := range cells {
		builder.WriteString(cell.Style.Render(string(cell.Rune)))
	}
	return builder.String()
}

// typingKeyMap holds the informational key bindings shown in the typing footer
// (bubbles/key). Input itself is handled directly in Update; these bindings
// document the always-available global control (AD-3: Ctrl+C at the root).
type typingKeyMap struct {
	Type key.Binding
	Quit key.Binding
}

// defaultTypingKeyMap returns the typing screen's help bindings.
func defaultTypingKeyMap() typingKeyMap {
	return typingKeyMap{
		Type: key.NewBinding(
			key.WithKeys(""),
			key.WithHelp("type", "match the reference"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
	}
}

// ShortHelp implements help.KeyMap.
func (k typingKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Type, k.Quit}
}

// FullHelp implements help.KeyMap.
func (k typingKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Type}, {k.Quit}}
}

// typingModel is the typing screen. It implements the screen interface (AD-2),
// appends printable input to the shared *session.Session via AddCharacter, and
// never flips the screen enum — the root is the sole completion authority
// (AD-5).
type typingModel struct {
	sess *session.Session

	keys typingKeyMap
	help help.Model

	width, height int
}

// newTypingModel constructs the typing screen bound to the given session, seeded
// with the terminal dimensions the root already knows (the initial
// WindowSizeMsg arrives on the menu screen, before this model exists, so the
// size must be passed in for View to wrap the panes to width from the start).
func newTypingModel(sess *session.Session, width, height int) typingModel {
	h := help.New()
	h.Width = width
	return typingModel{
		sess:   sess,
		keys:   defaultTypingKeyMap(),
		help:   h,
		width:  width,
		height: height,
	}
}

// Update implements the screen interface. Printable runes (tea.KeyRunes) and
// space (tea.KeySpace) append to the session via AddCharacter. ESC and Backspace
// never reach here — they are resolved at the root before per-screen forwarding
// (AD-3). The screen never transitions — the root reads IsComplete() (AD-5).
func (m typingModel) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyRunes:
			// Bubble Tea coalesces fast typing / paste into one multi-rune event;
			// stop at completion so excess runes never enter the shared session.
			for _, r := range msg.Runes {
				if m.sess.IsComplete() {
					break
				}
				m.sess.AddCharacter(r)
			}
		case tea.KeySpace:
			m.sess.AddCharacter(' ')
		}
		return m, nil
	}
	return m, nil
}

// paneFrameWidth is the horizontal overhead each pane style adds around its
// content: the rounded border (1 col each side) plus the padding (1 col each
// side).
const paneFrameWidth = 4

var (
	typingRefPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("42")).
				Padding(0, 1)
	typingInputPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("39")).
				Padding(0, 1)
	typingStatusPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("226")).
				Padding(0, 1)
)

// renderStatusBar formats the live statistics line from the derived-metrics
// helper (AD-10): Time (MM:SS), Progress (typed/total), Accuracy, and WPM.
// Formatting mirrors legacy status_bar.go parity ("%.1f%%" accuracy, "%.0f"
// WPM). When sess is nil the bar renders zeroed (Time 00:00, Progress 0/0,
// Accuracy 0.0%, WPM 0), preserving the nil-sess guard so
// TestViewNonEmptyPerScreen stays green.
func (m typingModel) renderStatusBar() string {
	var mx uiMetrics
	if m.sess != nil {
		mx = deriveMetrics(m.sess.ReferenceText, m.sess.GetUserInput(), m.sess.GetElapsedTime())
	}

	return fmt.Sprintf(
		"Time: %s   Progress: %d/%d   Accuracy: %.1f%%   WPM: %.0f",
		formatMMSS(mx.Elapsed),
		mx.Typed,
		mx.Total,
		mx.Accuracy,
		mx.WPM,
	)
}

// View implements the screen interface. It is a pure lipgloss composition (AD-9)
// of a bordered reference pane (per-character coloring), a bordered input pane,
// and a help footer. Reference and input are styled in logical order, then
// unconditionally projected into visual order via ComputeBidi (AD-6; a no-op
// for pure-LTR text with no embedded opposite-direction run); only alignment
// (right for an RTL reference) is gated on the resolved base direction. When
// the terminal width is known, both panes are constrained so the (single-line)
// reference and input soft-wrap inside the border instead of overflowing and
// shredding the frame.
func (m typingModel) View() string {
	var refRunes, input []rune
	if m.sess != nil {
		refRunes = []rune(m.sess.ReferenceText)
		input = m.sess.UserInput
	}

	refStyle, inputStyle, statusStyle := typingRefPaneStyle, typingInputPaneStyle, typingStatusPaneStyle
	if m.width > paneFrameWidth {
		content := m.width - paneFrameWidth
		refStyle = refStyle.Width(content)
		inputStyle = inputStyle.Width(content)
		statusStyle = statusStyle.Width(content)
	}

	// Bidi-driven path (AD-6): ComputeBidi is the sole direction/ordering
	// authority. Projection into visual order runs unconditionally for both
	// LTR- and RTL-base references, so an LTR-base reference with an
	// embedded RTL island still renders in ComputeBidi's visual order
	// instead of raw logical order (for pure-LTR text with no embedded
	// opposite-direction run, ComputeBidi's mapping is the identity
	// permutation, so projection is a no-op). Right-alignment stays gated on
	// the resolved base direction. Projection is render-only —
	// comparison/scoring stay on logical order.
	refCells := styleReference(refRunes, input)
	inputCells := styleInput(refRunes, input)
	if m.sess != nil {
		bidi := ComputeBidi(m.sess.ReferenceText)
		refCells = projectToVisual(refCells, bidi)
		inputCells = projectToVisual(inputCells, bidi)
		if bidi.Direction == DirectionRTL {
			refStyle = refStyle.Align(lipgloss.Right)
			inputStyle = inputStyle.Align(lipgloss.Right)
		}
	}

	refPane := refStyle.Render(renderCells(refCells))
	inputPane := inputStyle.Render(renderCells(inputCells))
	statusPane := statusStyle.Render(m.renderStatusBar())
	footer := m.help.View(m.keys)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		refPane,
		inputPane,
		statusPane,
		"",
		footer,
	)
}

// ensure typingModel satisfies the screen interface at compile time.
var _ screen = typingModel{}
