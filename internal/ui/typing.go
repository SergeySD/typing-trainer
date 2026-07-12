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

// styleReference maps each reference rune to a StyledCell in logical order:
// typed cells win over the cursor — index i is matched/mismatched when
// i < len(input), the cursor at i == len(input), and untyped beyond. Mirrors
// legacy formatter.go ordering exactly. Cell styles are sourced from the
// given theme (AD-7) rather than any hardcoded color.
func styleReference(theme Theme, refRunes []rune, input []rune) []StyledCell {
	cells := make([]StyledCell, len(refRunes))
	for i, r := range refRunes {
		var style lipgloss.Style
		switch {
		case i < len(input):
			if compare(r, input[i]) {
				style = theme.CellMatched
			} else {
				style = theme.CellMismatched
			}
		case i == len(input):
			style = theme.CellCursor
		default:
			style = theme.CellUntyped
		}
		cells[i] = StyledCell{Rune: r, Index: i, Style: style}
	}
	return cells
}

// styleInput maps each typed rune to a StyledCell in logical order: matched
// when it equals the reference at the same index, mismatched otherwise
// (including excess beyond the reference length). No cursor. Mirrors legacy
// FormatInputText. Cell styles are sourced from the given theme (AD-7).
func styleInput(theme Theme, refRunes []rune, input []rune) []StyledCell {
	cells := make([]StyledCell, len(input))
	for i, r := range input {
		style := theme.CellMismatched
		if i < len(refRunes) && compare(refRunes[i], r) {
			style = theme.CellMatched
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

// lineRange is a half-open [start, end) logical index range identifying the
// cells belonging to a single wrapped line, keyed off StyledCell.Index (which
// styleReference/styleInput populate 1:1 with array position).
type lineRange struct {
	start, end int
}

// widthOfCells sums the rendered column width (lipgloss.Width per rune) of
// the given cells.
func widthOfCells(cells []StyledCell) int {
	total := 0
	for _, c := range cells {
		total += lipgloss.Width(string(c.Rune))
	}
	return total
}

// wrapLogicalCells splits cells -- in logical order, before any bidi
// projection -- into line index ranges that each fit within width columns
// (measured via lipgloss.Width per rune). It breaks at spaces, dropping the
// separating space at the break, and hard-breaks a single word wider than
// width so no line ever overflows the budget. Computing line boundaries on
// logical order (rather than an already visually-reordered string) ensures
// line N always covers a later logical range than line N-1 regardless of the
// text's resolved base direction: it is the root-cause fix for stacking
// wrapped RTL lines in reverse reading order (DW-2) and for slicing a
// directional run mid-column in long mixed-direction LTR-base text (DW-3).
//
// A non-positive width or empty cells slice degenerates to a single line
// spanning the whole input, matching the pre-wrap fallback behavior used
// when the pane's content width is undetermined.
func wrapLogicalCells(cells []StyledCell, width int) []lineRange {
	n := len(cells)
	if width <= 0 || n == 0 {
		return []lineRange{{start: 0, end: n}}
	}

	var lines []lineRange
	lineStart := 0
	col := 0
	lastSpace := -1 // index of the most recent space cell in the current line; -1 if none

	i := 0
	for i < n {
		rw := lipgloss.Width(string(cells[i].Rune))
		if col+rw > width {
			if lastSpace >= lineStart {
				// Break before the space that no longer fits, dropping it.
				lines = append(lines, lineRange{start: lineStart, end: lastSpace})
				lineStart = lastSpace + 1
				lastSpace = -1
				col = widthOfCells(cells[lineStart:i])
				continue
			}
			if col == 0 {
				// A single rune already wider than the budget: place it alone
				// so the loop still makes forward progress.
				lines = append(lines, lineRange{start: lineStart, end: i + 1})
				lineStart = i + 1
				lastSpace = -1
				col = 0
				i++
				continue
			}
			// No space to break at within this line: hard-break the overlong
			// word exactly at the width boundary.
			lines = append(lines, lineRange{start: lineStart, end: i})
			lineStart = i
			lastSpace = -1
			col = 0
			continue
		}
		if cells[i].Rune == ' ' {
			lastSpace = i
		}
		col += rw
		i++
	}
	lines = append(lines, lineRange{start: lineStart, end: n})
	return lines
}

// projectRangeToVisual projects the logical index range [start, end) of
// cells into visual order via the reference's single whole-text BidiMapping
// (AD-6): it walks mapping.VisualToLogical in visual order and appends
// cells[logicalIdx] whenever start <= logicalIdx < end, mirroring
// projectToVisual's existing filter idiom but range-bounded. This lets a
// single wrapped line be reordered independently, using the same
// already-computed mapping, without recomputing ComputeBidi per line.
// projectToVisual itself is untouched -- this is separate, new logic for the
// per-line case.
func projectRangeToVisual(cells []StyledCell, mapping BidiMapping, start, end int) []StyledCell {
	projected := make([]StyledCell, 0, end-start)
	for _, logicalIdx := range mapping.VisualToLogical {
		if logicalIdx >= start && logicalIdx < end && logicalIdx < len(cells) {
			projected = append(projected, cells[logicalIdx])
		}
	}
	return projected
}

// wrapAndRenderPane wraps cells (logical order) to fit within width columns,
// projects each resulting line's cells to visual order independently via
// mapping, renders each line, and joins the per-line strings with "\n". This
// is the shared bidi-aware wrap pipeline both the reference and input panes
// go through in View().
func wrapAndRenderPane(cells []StyledCell, mapping BidiMapping, width int) string {
	ranges := wrapLogicalCells(cells, width)
	lines := make([]string, len(ranges))
	for i, r := range ranges {
		lines[i] = renderCells(projectRangeToVisual(cells, mapping, r.start, r.end))
	}
	return strings.Join(lines, "\n")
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
// and a help footer, styled exclusively via the theme passed in at render time
// (AD-7). Reference and input are styled in logical order; line boundaries are
// then computed on that logical order (word-wrap by rendered width) before
// any bidi reordering, and each resulting line is independently projected
// into visual order via ComputeBidi's single whole-text mapping (AD-6; a
// no-op for pure-LTR text with no embedded opposite-direction run) and
// rendered, so top-to-bottom line stacking always follows natural reading
// order regardless of base direction. Only alignment (right for an RTL
// reference) is gated on the resolved base direction, computed once per
// render rather than per line. When the terminal width is undetermined, both
// panes fall back to a single unwrapped, whole-text-projected line instead of
// wrapping.
func (m typingModel) View(theme Theme) string {
	var refRunes, input []rune
	var bidi BidiMapping
	if m.sess != nil {
		refRunes = []rune(m.sess.ReferenceText)
		input = m.sess.UserInput
		// ComputeBidi is the sole direction/ordering authority (AD-6),
		// computed once per render from the whole reference text and reused
		// for both panes' per-line projections below -- never recomputed
		// per line. Right-alignment stays gated on the resolved base
		// direction, computed once here rather than per line.
		bidi = ComputeBidi(m.sess.ReferenceText)
	}

	refStyle, inputStyle, statusStyle := theme.TypingRefPane, theme.TypingInputPane, theme.TypingStatusPane
	if bidi.Direction == DirectionRTL {
		refStyle = refStyle.Align(lipgloss.Right)
		inputStyle = inputStyle.Align(lipgloss.Right)
	}

	// Cells are styled purely in logical order; bidi projection into visual
	// order happens afterward, either per-line (below, when the pane's
	// content width is known) or across the whole text (fallback, when it
	// isn't). Projection is render-only -- comparison/scoring stay on
	// logical order.
	refCells := styleReference(theme, refRunes, input)
	inputCells := styleInput(theme, refRunes, input)

	var refContent, inputContent string
	if m.width > paneFrameWidth {
		content := m.width - paneFrameWidth
		refStyle = refStyle.Width(content)
		inputStyle = inputStyle.Width(content)
		statusStyle = statusStyle.Width(content)

		// Line boundaries are computed on the logical-order cells (word-wrap
		// by rendered width, breaking on spaces, hard-breaking an overlong
		// word) before any bidi reordering, so top-to-bottom line stacking
		// follows natural reading order regardless of base direction
		// (DW-2/DW-3). Each line then projects to visual order
		// independently via the single whole-text mapping computed above.
		// The wrap budget subtracts the pane's own horizontal padding so
		// lipgloss's internal wrap pass over the joined multi-line string
		// (below) is a no-op.
		refContent = wrapAndRenderPane(refCells, bidi, content-refStyle.GetHorizontalPadding())
		inputContent = wrapAndRenderPane(inputCells, bidi, content-inputStyle.GetHorizontalPadding())
	} else {
		// Content width undetermined: fall back to today's behavior -- no
		// Width() constraint, single unwrapped line via the whole-text
		// projection.
		refContent = renderCells(projectToVisual(refCells, bidi))
		inputContent = renderCells(projectToVisual(inputCells, bidi))
	}

	refPane := refStyle.Render(refContent)
	inputPane := inputStyle.Render(inputContent)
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
