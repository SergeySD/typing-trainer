package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/siarheistsiapanau/typing-trainer/internal/session"
)

func TestCompare(t *testing.T) {
	if !compare('a', 'a') {
		t.Error("compare('a', 'a') = false, want true")
	}
	if compare('a', 'b') {
		t.Error("compare('a', 'b') = true, want false")
	}
}

// updateTyping sends a message to the typing model and returns the updated one.
func updateTyping(t *testing.T, m typingModel, msg tea.Msg) typingModel {
	t.Helper()
	updated, _ := m.Update(msg)
	got, ok := updated.(typingModel)
	if !ok {
		t.Fatalf("Update returned %T, expected typingModel", updated)
	}
	return got
}

// sameStyle reports whether two styles carry the same foreground color. Comparing
// foreground (not rendered output) keeps the assertion valid in the test's
// no-TTY environment, where lipgloss strips ANSI and all styles render alike.
func sameStyle(a, b lipgloss.Style) bool {
	return a.GetForeground() == b.GetForeground()
}

func TestStyleReferencePartialInput(t *testing.T) {
	refRunes := []rune("abc")
	input := []rune("ax") // 0 matches, 1 mismatches, 2 is the cursor position

	cells := styleReference(DefaultTheme, refRunes, input)
	if len(cells) != 3 {
		t.Fatalf("styleReference returned %d cells, want 3", len(cells))
	}

	tests := []struct {
		index int
		want  rune
		style lipgloss.Style
		name  string
	}{
		{0, 'a', DefaultTheme.CellMatched, "matched"},
		{1, 'b', DefaultTheme.CellMismatched, "mismatched"},
		{2, 'c', DefaultTheme.CellCursor, "cursor"},
	}
	for _, tt := range tests {
		cell := cells[tt.index]
		if cell.Index != tt.index {
			t.Errorf("%s: cell Index = %d, want %d", tt.name, cell.Index, tt.index)
		}
		if cell.Rune != tt.want {
			t.Errorf("%s: cell Rune = %q, want %q", tt.name, cell.Rune, tt.want)
		}
		if !sameStyle(cell.Style, tt.style) {
			t.Errorf("%s: cell %d style mismatch", tt.name, tt.index)
		}
	}
}

func TestStyleReferenceFullyTyped(t *testing.T) {
	refRunes := []rune("abc")
	input := []rune("abc") // fully typed: no cursor, all matched

	cells := styleReference(DefaultTheme, refRunes, input)
	if len(cells) != 3 {
		t.Fatalf("styleReference returned %d cells, want 3", len(cells))
	}
	for i, cell := range cells {
		if !sameStyle(cell.Style, DefaultTheme.CellMatched) {
			t.Errorf("cell %d: expected matched style when fully typed", i)
		}
		if sameStyle(cell.Style, DefaultTheme.CellCursor) {
			t.Errorf("cell %d: cursor style present after full typing", i)
		}
	}
}

func TestTypingUpdateAppendsRune(t *testing.T) {
	sess := session.NewSession("abc")
	m := newTypingModel(sess, 0, 0)

	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})

	if got := sess.GetUserInput(); got != "a" {
		t.Errorf("after typing 'a', GetUserInput() = %q, want %q", got, "a")
	}
}

func TestTypingUpdateAppendsSpace(t *testing.T) {
	sess := session.NewSession("a b")
	m := newTypingModel(sess, 0, 0)

	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeySpace})

	if got := sess.GetUserInput(); got != "a " {
		t.Errorf("after typing 'a' then space, GetUserInput() = %q, want %q", got, "a ")
	}
}

// TestTypingViewStatusBarZeroed asserts the status bar shows all four labels
// with zeroed values before any keystroke (elapsed 0, empty input).
func TestTypingViewStatusBarZeroed(t *testing.T) {
	sess := session.NewSession("abc")
	m := newTypingModel(sess, 0, 0)

	view := m.View(DefaultTheme)
	for _, want := range []string{"Time", "Progress", "Accuracy", "WPM"} {
		if !strings.Contains(view, want) {
			t.Errorf("View() missing status label %q", want)
		}
	}
	for _, want := range []string{"00:00", "0/3", "0.0%", "WPM: 0"} {
		if !strings.Contains(view, want) {
			t.Errorf("View() missing zeroed status value %q; got:\n%s", want, view)
		}
	}
}

// TestTypingViewStatusBarUpdatesProgress asserts the status bar reflects the
// live session snapshot: after appending a rune via Update, Progress advances.
func TestTypingViewStatusBarUpdatesProgress(t *testing.T) {
	sess := session.NewSession("abc")
	m := newTypingModel(sess, 0, 0)

	if before := m.View(DefaultTheme); !strings.Contains(before, "0/3") {
		t.Fatalf("View() before typing missing Progress 0/3; got:\n%s", before)
	}

	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})

	after := m.View(DefaultTheme)
	if !strings.Contains(after, "1/3") {
		t.Errorf("View() after typing 'a' missing Progress 1/3; got:\n%s", after)
	}
}

// TestTypingViewStatusBarNilSession asserts the nil-sess guard renders a zeroed
// bar (keeps TestViewNonEmptyPerScreen's typing screen non-empty and safe).
func TestTypingViewStatusBarNilSession(t *testing.T) {
	m := newTypingModel(nil, 0, 0)

	view := m.View(DefaultTheme)
	for _, want := range []string{"Time: 00:00", "Progress: 0/0", "Accuracy: 0.0%", "WPM: 0"} {
		if !strings.Contains(view, want) {
			t.Errorf("nil-sess View() missing %q; got:\n%s", want, view)
		}
	}
}

// firstRuneOffsets returns, for each given rune, the byte offset of its first
// occurrence in s, or -1 when absent. Used to assert visual (rendered) ordering.
func firstRuneOffsets(s string, runes []rune) []int {
	offsets := make([]int, len(runes))
	for i, r := range runes {
		offsets[i] = strings.IndexRune(s, r)
	}
	return offsets
}

// reverseRunes returns s with its runes in reverse order. Used to compute the
// expected visual form of an isolated RTL run (a Hebrew word with no internal
// spaces or combining marks reverses byte-for-byte under ComputeBidi).
func reverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// paneContentLines returns the content rows (excluding the top/bottom border
// rows, but keeping the left/right border+padding columns) of the
// paneIndex-th bordered pane block in a rendered View() output (0 = reference
// pane, 1 = input pane, 2 = status pane), located by counting rows starting
// with the rounded border's top-left corner "╭".
func paneContentLines(t *testing.T, view string, paneIndex int) []string {
	t.Helper()
	lines := strings.Split(view, "\n")
	block := -1
	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "╭") {
			block++
			if block == paneIndex {
				for j := i + 1; j < len(lines); j++ {
					if strings.HasPrefix(lines[j], "╰") {
						return lines[i+1 : j]
					}
				}
				t.Fatalf("pane %d: no closing border found in view:\n%s", paneIndex, view)
			}
		}
	}
	t.Fatalf("pane %d: not found in view (found %d pane(s))\n%s", paneIndex, block+1, view)
	return nil
}

// TestTypingViewRTLBidiVisualOrder asserts an RTL (Hebrew) reference is
// rendered in ComputeBidi's visual order (not a whole-string reversal) and
// right-aligned within its pane. Comparison/scoring stay logical; only
// rendering projects through the mapping.
func TestTypingViewRTLBidiVisualOrder(t *testing.T) {
	ref := "אבגדה" // all-unique Hebrew runes: ComputeBidi classifies this as RTL
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionRTL {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionRTL", ref, bidi.Direction)
	}
	sess := session.NewSession(ref)
	// A pane width much wider than the 5-rune reference makes right-alignment
	// padding visible in the rendered line (a left-aligned or unaligned render
	// would place the content flush against the single Padding(0,1) column
	// instead).
	m := newTypingModel(sess, 40, 20)

	view := m.View(DefaultTheme)

	offs := firstRuneOffsets(view, bidi.Visual)
	for i, off := range offs {
		if off < 0 {
			t.Fatalf("View() missing visual rune %q (visual position %d)\n%s", bidi.Visual[i], i, view)
		}
	}
	for i := 1; i < len(offs); i++ {
		if offs[i-1] >= offs[i] {
			t.Errorf("View() rune order does not match ComputeBidi visual order: rune %q (visual %d) offset %d not before rune %q (visual %d) offset %d",
				bidi.Visual[i-1], i-1, offs[i-1], bidi.Visual[i], i, offs[i])
		}
	}

	// Right-alignment: find the reference pane's content line (identified by
	// containing the first visual rune) and assert that rune is preceded by
	// more than the single border+padding column, i.e. right-justification
	// pushed it away from the left edge rather than leaving it flush left.
	line := ""
	for _, l := range strings.Split(view, "\n") {
		if strings.ContainsRune(l, bidi.Visual[0]) {
			line = l
			break
		}
	}
	if line == "" {
		t.Fatalf("could not find reference pane line in view:\n%s", view)
	}
	lineRunes := []rune(line)
	firstContentIdx := -1
	for i, r := range lineRunes {
		if r == bidi.Visual[0] {
			firstContentIdx = i
			break
		}
	}
	// Index 0 is the left border ("│"), index 1 is the single Padding(0,1)
	// column, so unaligned/left-aligned content would start at index 2.
	// Right-aligned content inside a wider-than-content pane starts later.
	if firstContentIdx <= 2 {
		t.Errorf("reference pane not right-aligned: first visual rune at column %d, want > 2\nline: %q", firstContentIdx, line)
	}
}

// TestTypingViewRTLPartialInputProjectsSubsetOrder asserts that, with partial
// Hebrew input, the input pane's runes appear in the same relative visual
// sub-order they would occupy in the full reference's bidi mapping (the
// projectToVisual contract exercised end-to-end through View(), not just via
// a hand-built BidiMapping).
func TestTypingViewRTLPartialInputProjectsSubsetOrder(t *testing.T) {
	ref := "אבגדה" // all-unique Hebrew runes
	refRunes := []rune(ref)
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionRTL {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionRTL", ref, bidi.Direction)
	}

	sess := session.NewSession(ref)
	m := newTypingModel(sess, 40, 20)
	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: refRunes[:2]}) // partial: first 2 of 5 typed

	view := m.View(DefaultTheme)
	lines := strings.Split(view, "\n")

	// The reference pane (all 5 runes) renders first; locate its content line,
	// then search subsequent lines for the input pane's content line so the two
	// panes' overlapping runes (input is a prefix of the reference) aren't
	// conflated.
	refLineIdx := -1
	for i, l := range lines {
		if strings.ContainsRune(l, bidi.Visual[0]) {
			refLineIdx = i
			break
		}
	}
	if refLineIdx < 0 {
		t.Fatalf("could not find reference pane line in view:\n%s", view)
	}

	// Expected visual sub-order for the typed prefix (logical indices 0,1):
	// walk VisualToLogical and keep logical indices < 2, in visual order.
	var wantRunes []rune
	for _, logicalIdx := range bidi.VisualToLogical {
		if logicalIdx < 2 {
			wantRunes = append(wantRunes, refRunes[logicalIdx])
		}
	}
	if len(wantRunes) != 2 {
		t.Fatalf("test setup: expected 2 runes in projected subset, got %d", len(wantRunes))
	}

	inputLineIdx := -1
	for i := refLineIdx + 1; i < len(lines); i++ {
		if strings.ContainsRune(lines[i], wantRunes[0]) || strings.ContainsRune(lines[i], wantRunes[1]) {
			inputLineIdx = i
			break
		}
	}
	if inputLineIdx < 0 {
		t.Fatalf("could not find input pane line in view:\n%s", view)
	}

	offs := firstRuneOffsets(lines[inputLineIdx], wantRunes)
	if offs[0] < 0 || offs[1] < 0 {
		t.Fatalf("input pane line missing projected runes; got offsets %v, line: %q", offs, lines[inputLineIdx])
	}
	if offs[0] >= offs[1] {
		t.Errorf("input pane runes not in expected visual sub-order: %q at %d not before %q at %d",
			wantRunes[0], offs[0], wantRunes[1], offs[1])
	}
}

// TestTypingViewLTRKeepsLogicalOrder asserts an LTR reference renders in logical
// (unreversed) order: the first logical rune appears before the last.
func TestTypingViewLTRKeepsLogicalOrder(t *testing.T) {
	ref := "abcdef"
	sess := session.NewSession(ref)
	m := newTypingModel(sess, 0, 0)

	view := m.View(DefaultTheme)
	offs := firstRuneOffsets(view, []rune{'a', 'f'})
	if offs[0] < 0 || offs[1] < 0 {
		t.Fatalf("View() missing reference runes; a=%d f=%d\n%s", offs[0], offs[1], view)
	}
	if offs[0] >= offs[1] {
		t.Errorf("LTR reference not in logical order: 'a' offset %d not before 'f' offset %d", offs[0], offs[1])
	}
}

// TestTypingViewLTRBaseWithEmbeddedRTLIslandProjectsVisualOrder asserts that
// Story 2.3's fix (unconditional projectToVisual in View()) actually reaches
// an LTR-base reference containing an embedded RTL (Hebrew) island: the
// island must render in ComputeBidi's visual order (its runes reversed),
// not in raw logical order, even though the overall reference resolves LTR
// and stays left-aligned.
func TestTypingViewLTRBaseWithEmbeddedRTLIslandProjectsVisualOrder(t *testing.T) {
	ref := "Hello שלום"
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionLTR {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionLTR", ref, bidi.Direction)
	}
	sess := session.NewSession(ref)
	// Width generous enough that the single-line reference never soft-wraps,
	// so the reference pane's content occupies exactly one line.
	m := newTypingModel(sess, 40, 20)

	view := m.View(DefaultTheme)
	lines := strings.Split(view, "\n")
	if len(lines) < 2 {
		t.Fatalf("View() has too few lines to contain a reference pane content row:\n%s", view)
	}
	// lines[0] is the pane's top border, lines[1] its single content row
	// (Padding(0,1) adds no vertical padding, so the content is exactly one
	// row for this single-line, non-wrapping reference).
	refLine := lines[1]

	wantVisual := string(bidi.Visual)
	if !strings.Contains(refLine, wantVisual) {
		t.Errorf("reference pane does not contain ComputeBidi visual order %q; got line %q\nfull view:\n%s", wantVisual, refLine, view)
	}

	// Guard against the pre-fix regression directly: raw logical order would
	// render "...שלום" (ש before ם) rather than the visual-order "...םולש"
	// (ם before ש). Since the two strings share the "Hello " prefix but
	// diverge in the island, this distinguishes visual from logical order.
	if ref != wantVisual && strings.Contains(refLine, ref) {
		t.Errorf("reference pane appears to render raw logical order %q instead of visual order %q; got line %q", ref, wantVisual, refLine)
	}

	// The overall pane must stay left-aligned (only alignment is gated on
	// Direction; an LTR-base reference must not be right-aligned): content
	// starts immediately after the left border + single padding column.
	if !strings.HasPrefix(refLine, "│ "+wantVisual) {
		t.Errorf("LTR reference pane not left-aligned or content mismatched: got line %q, want prefix %q", refLine, "│ "+wantVisual)
	}
}

// TestTypingViewRTLBaseWithInterleavedRuns asserts an RTL-base reference
// containing interleaved digit, Latin-word, and punctuation runs (in
// addition to the Hebrew run) renders each run in ComputeBidi's visual
// order, and that per-character color/cursor still maps to the correct
// logical index after projection (AD-6/AD-11: styling stays keyed to the
// logical rune, projection only moves cells to their visual position).
func TestTypingViewRTLBaseWithInterleavedRuns(t *testing.T) {
	ref := "שלום 123 world!"
	refRunes := []rune(ref)
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionRTL {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionRTL", ref, bidi.Direction)
	}

	sess := session.NewSession(ref)
	// Type a prefix that includes a mismatch so both matched and mismatched
	// styles are exercised: "שלום 123 " matches, "x" mismatches "w".
	typed := []rune("שלום 123 x")
	m := newTypingModel(sess, 60, 20)
	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: typed})

	view := m.View(DefaultTheme)
	lines := strings.Split(view, "\n")
	if len(lines) < 5 {
		t.Fatalf("View() has too few lines to contain reference and input pane content rows:\n%s", view)
	}
	// lines[1] is the reference pane's single content row, lines[4] the
	// input pane's (each bordered pane occupies 3 rows: top border,
	// one content row since Padding(0,1) is horizontal-only and the
	// generous 60-column width keeps this single-line reference from
	// soft-wrapping, and bottom border).
	refLine := lines[1]

	// Each directional run (Hebrew, digits, Latin word, punctuation) must be
	// ordered exactly per ComputeBidi's visual order, right-aligned in the
	// pane (RTL base).
	wantVisual := string(bidi.Visual)
	if !strings.HasSuffix(refLine, wantVisual+" │") {
		t.Errorf("RTL reference pane not right-aligned or content mismatched: got line %q, want suffix %q", refLine, wantVisual+" │")
	}

	// The mismatched logical index (9, 'w' typed as 'x') must be styled
	// mismatched (red) in the reference pane; verify by re-deriving the
	// expected cells and confirming a mismatch style exists among the
	// projected reference cells at that logical index.
	refCells := styleReference(DefaultTheme, refRunes, typed)
	if refCells[9].Rune != 'w' {
		t.Fatalf("test setup: refCells[9] = %q, want 'w'", refCells[9].Rune)
	}
	if !sameStyle(refCells[9].Style, DefaultTheme.CellMismatched) {
		t.Fatalf("test setup: refCells[9] style not mismatched")
	}
	projected := projectToVisual(refCells, bidi)
	found := false
	for _, c := range projected {
		if c.Index == 9 {
			found = true
			if !sameStyle(c.Style, DefaultTheme.CellMismatched) {
				t.Errorf("projected cell for logical index 9 lost its mismatched style")
			}
		}
	}
	if !found {
		t.Fatalf("projected reference cells missing logical index 9")
	}
}

// TestTypingViewInjectedRLMDoesNotPanicOrCorruptPane asserts a reference
// containing an injected RLM control character renders without panicking
// and without corrupting the width-constrained pane (no missing/garbled
// border, matching the plain-rune contract: control characters flow through
// renderCells as ordinary runes rather than being stripped or filtered).
func TestTypingViewInjectedRLMDoesNotPanicOrCorruptPane(t *testing.T) {
	ref := "‏שלום" // RLM (U+200F) followed by Hebrew
	sess := session.NewSession(ref)
	m := newTypingModel(sess, 30, 20)

	var view string
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("View() panicked on RLM-injected reference: %v", r)
			}
		}()
		view = m.View(DefaultTheme)
	}()

	if view == "" {
		t.Fatal("View() returned empty string for RLM-injected reference")
	}

	// The pane border must remain intact: every non-empty line inside the
	// bordered pane region should still carry the rounded-border corner/edge
	// characters, i.e. the frame wasn't shredded by width miscalculation.
	if !strings.Contains(view, "╭") || !strings.Contains(view, "╮") || !strings.Contains(view, "╰") || !strings.Contains(view, "╯") {
		t.Errorf("View() missing expected pane border corners after RLM-injected reference:\n%s", view)
	}

	// All lines must stay within the configured pane width (no overflow that
	// would indicate the RLM was mis-measured as a wide/visible rune).
	maxWidth := 0
	for _, l := range strings.Split(view, "\n") {
		if w := lipgloss.Width(l); w > maxWidth {
			maxWidth = w
		}
	}
	if maxWidth > m.width {
		t.Errorf("View() line width %d exceeds pane width %d for RLM-injected reference", maxWidth, m.width)
	}
}

// TestProjectToVisual asserts the pure bidi projection helper (used for both
// the reference and input panes): given a known BidiMapping it walks
// VisualToLogical in visual order and appends cells[logicalIdx] whenever
// logicalIdx is in range. Covers both a full-length cells slice (every visual
// slot has a match) and a shorter, partial-input slice (visual slots beyond
// the typed prefix are skipped).
func TestProjectToVisual(t *testing.T) {
	cells := []StyledCell{
		{Rune: 'a', Index: 0, Style: DefaultTheme.CellMatched},
		{Rune: 'b', Index: 1, Style: DefaultTheme.CellMismatched},
		{Rune: 'c', Index: 2, Style: DefaultTheme.CellCursor},
	}
	// Mapping simulates a fully-reversed 3-rune RTL run: visual position 0
	// shows logical index 2, visual 1 shows logical 1, visual 2 shows logical 0.
	mapping := BidiMapping{
		VisualToLogical: []int{2, 1, 0},
		Direction:       DirectionRTL,
	}

	t.Run("full length slice", func(t *testing.T) {
		got := projectToVisual(cells, mapping)
		if len(got) != len(cells) {
			t.Fatalf("projectToVisual changed length: got %d, want %d", len(got), len(cells))
		}
		for i, want := range []StyledCell{cells[2], cells[1], cells[0]} {
			if got[i].Rune != want.Rune || got[i].Index != want.Index {
				t.Errorf("projectToVisual[%d] = {%q,%d}, want {%q,%d}", i, got[i].Rune, got[i].Index, want.Rune, want.Index)
			}
			if got[i].Style.Render("x") != want.Style.Render("x") {
				t.Errorf("projectToVisual[%d] Style not preserved through projection", i)
			}
		}
		// Input must be an untouched copy, not reordered in place.
		if cells[0].Rune != 'a' {
			t.Errorf("projectToVisual mutated its input: cells[0].Rune = %q", cells[0].Rune)
		}
	})

	t.Run("shorter partial-input slice", func(t *testing.T) {
		// Only the first logical rune has been typed so far; visual slots
		// mapping to logical indices 1 and 2 (not yet typed) must be skipped,
		// leaving only the visual slot for logical index 0.
		partial := cells[:1]
		got := projectToVisual(partial, mapping)
		if len(got) != 1 {
			t.Fatalf("projectToVisual(partial) returned %d cells, want 1", len(got))
		}
		if got[0].Rune != 'a' || got[0].Index != 0 {
			t.Errorf("projectToVisual(partial)[0] = {%q,%d}, want {%q,%d}", got[0].Rune, got[0].Index, 'a', 0)
		}
	})
}

// TestTypingUpdateDoesNotOvershoot guards the multi-rune cap: a single coalesced
// KeyRunes event longer than the reference (fast typing / paste) must not push
// phantom characters past the end into the shared session.
func TestTypingUpdateDoesNotOvershoot(t *testing.T) {
	sess := session.NewSession("ab")
	m := newTypingModel(sess, 0, 0)

	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("abcdef")})

	if got := sess.GetUserInput(); got != "ab" {
		t.Errorf("overshoot not capped: GetUserInput() = %q, want %q", got, "ab")
	}
}

// TestTypingViewRTLMultiLineWrapStacksLogicalOrder asserts the DW-2 fix: a
// long Hebrew (RTL-base) reference that wraps across several lines in a
// narrow pane stacks those lines top-to-bottom in natural reading (logical)
// order -- line 1 holds the earliest word, line 2 the next, etc. -- with
// each individual line right-aligned and internally right-to-left, rather
// than the pre-fix behavior of reversing the whole visual-order string
// before column-wrapping (which would stack wrapped lines in reverse
// reading order).
func TestTypingViewRTLMultiLineWrapStacksLogicalOrder(t *testing.T) {
	// Six Hebrew "words" built from disjoint runs of the alphabet so each is
	// unambiguously identifiable and none share a rune with another.
	ref := "אבגד הוזח טיכל מנסע פצקר שת"
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionRTL {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionRTL", ref, bidi.Direction)
	}

	sess := session.NewSession(ref)
	// content = width - paneFrameWidth(4) = 8; wrap budget = content -
	// horizontal padding(2) = 6, exactly wide enough for one 4-rune word
	// (plus its trailing space) per line but not two, forcing one word per
	// wrapped line.
	m := newTypingModel(sess, 12, 20)

	view := m.View(DefaultTheme)
	lines := paneContentLines(t, view, 0)

	wantWords := []string{"אבגד", "הוזח", "טיכל", "מנסע", "פצקר", "שת"}
	if len(lines) != len(wantWords) {
		t.Fatalf("reference pane has %d content lines, want %d (one per word):\nview:\n%s", len(lines), len(wantWords), view)
	}
	for i, word := range wantWords {
		wantSuffix := reverseRunes(word) + " │"
		if !strings.HasSuffix(lines[i], wantSuffix) {
			t.Errorf("line %d (want word %q in logical position %d): got %q, want suffix %q (right-aligned, internally RTL)",
				i, word, i, lines[i], wantSuffix)
		}
	}
}

// TestTypingViewLTRBaseEmbeddedIslandNotSplitAcrossWrap asserts the DW-3 fix:
// a long LTR-base reference with an embedded RTL (Hebrew) island, soft-wrapped
// in a pane narrow enough that the wrap point falls at/near the island,
// renders the island's runes in ComputeBidi's correct visual order on
// whichever line they land, wholly intact -- never split mid-run or
// scrambled across the wrap boundary (word-level wrapping on logical cells
// treats the island as a single indivisible token, unlike the pre-fix
// column-based wrap over an already visually-reordered string).
func TestTypingViewLTRBaseEmbeddedIslandNotSplitAcrossWrap(t *testing.T) {
	ref := "one two three four שלום six seven eight"
	bidi := ComputeBidi(ref)
	if bidi.Direction != DirectionLTR {
		t.Fatalf("test precondition failed: ComputeBidi(%q).Direction = %v, want DirectionLTR", ref, bidi.Direction)
	}

	sess := session.NewSession(ref)
	// content = 18 - 4 = 14; wrap budget = 14 - 2 = 12, which places the
	// wrap boundary immediately before the island (verified: line reads
	// "four שלום six" pre-wrap, splitting into "... four" / "שלום six ...").
	m := newTypingModel(sess, 18, 20)

	view := m.View(DefaultTheme)
	lines := paneContentLines(t, view, 0)

	islandVisual := reverseRunes("שלום")
	found := -1
	for i, l := range lines {
		if strings.Contains(l, islandVisual) {
			found = i
			break
		}
	}
	if found < 0 {
		t.Fatalf("reference pane missing visually-projected island %q; got lines %v\nview:\n%s", islandVisual, lines, view)
	}

	// The island's line must contain it as a contiguous run immediately
	// followed by "six" (the next logical word), i.e. the wrap fell on the
	// space/word boundary, not mid-run.
	if !strings.Contains(lines[found], islandVisual+" six") {
		t.Errorf("island wrap did not fall on a word boundary: line %q does not contain %q", lines[found], islandVisual+" six")
	}

	// Neither adjacent line may contain any of the island's runes -- a
	// mid-run split would leak part of the island onto the wrong line.
	for _, adjIdx := range []int{found - 1, found + 1} {
		if adjIdx < 0 || adjIdx >= len(lines) {
			continue
		}
		for _, r := range []rune(islandVisual) {
			if strings.ContainsRune(lines[adjIdx], r) {
				t.Errorf("adjacent line %d contains island rune %q -- island appears split across the wrap: %q", adjIdx, r, lines[adjIdx])
			}
		}
	}

	// The overall pane stays left-aligned (LTR base; alignment is gated on
	// the resolved base direction, unchanged by wrapping).
	if !strings.HasPrefix(lines[0], "│ one two") {
		t.Errorf("LTR reference pane not left-aligned: first line = %q", lines[0])
	}
}

// TestTypingViewOverlongWordHardBreaksAcrossLines asserts a "word" (rune run
// with no space) wider than the pane's content width hard-breaks across
// multiple lines instead of overflowing the pane border.
func TestTypingViewOverlongWordHardBreaksAcrossLines(t *testing.T) {
	ref := "abcdefghijklmnopqrst" // 20-rune single "word", no spaces
	sess := session.NewSession(ref)
	// content = 14 - 4 = 10; wrap budget = 10 - 2 = 8, less than the
	// 20-rune word, forcing a hard break.
	m := newTypingModel(sess, 14, 20)

	view := m.View(DefaultTheme)
	lines := paneContentLines(t, view, 0)
	if len(lines) < 2 {
		t.Fatalf("expected the overlong word to hard-break across multiple lines, got %d line(s):\nview:\n%s", len(lines), view)
	}

	// No rendered line may exceed the configured pane width -- the hard
	// break must actually prevent border overflow.
	for i, l := range strings.Split(view, "\n") {
		if w := lipgloss.Width(l); w > m.width {
			t.Errorf("view line %d width %d exceeds pane width %d: %q", i, w, m.width, l)
		}
	}

	// Concatenating the hard-broken lines' trimmed content must reproduce
	// the original word verbatim and in order -- no rune dropped,
	// duplicated, or reordered.
	var got strings.Builder
	for _, l := range lines {
		trimmed := strings.TrimPrefix(l, "│")
		trimmed = strings.TrimSuffix(trimmed, "│")
		got.WriteString(strings.TrimSpace(trimmed))
	}
	if got.String() != ref {
		t.Errorf("hard-broken lines concatenate to %q, want %q\nlines: %v", got.String(), ref, lines)
	}
}

// TestTypingViewUndersizedWidthFallsBackToUnwrappedSingleLine asserts the
// m.width <= paneFrameWidth edge case: with the pane's content width
// undetermined, View() falls back to today's pre-wrap behavior -- no
// Width() constraint and a single unwrapped line via the whole-text
// projectToVisual + renderCells path -- rather than invoking the new wrap
// logic with a nonsensical (zero or negative) budget.
func TestTypingViewUndersizedWidthFallsBackToUnwrappedSingleLine(t *testing.T) {
	ref := "אבגד הוזח טיכל מנסע פצקר שת" // long enough to wrap at any real content width
	bidi := ComputeBidi(ref)
	sess := session.NewSession(ref)
	m := newTypingModel(sess, paneFrameWidth, 20) // m.width == paneFrameWidth: not > paneFrameWidth

	view := m.View(DefaultTheme)
	lines := paneContentLines(t, view, 0)
	if len(lines) != 1 {
		t.Fatalf("undersized width must fall back to a single unwrapped line, got %d lines:\nview:\n%s", len(lines), view)
	}

	wantVisual := string(bidi.Visual)
	if !strings.Contains(lines[0], wantVisual) {
		t.Errorf("fallback line missing whole-text visual-order projection %q; got %q", wantVisual, lines[0])
	}
}
