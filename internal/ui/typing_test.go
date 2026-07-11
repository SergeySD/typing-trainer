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

	cells := styleReference(refRunes, input)
	if len(cells) != 3 {
		t.Fatalf("styleReference returned %d cells, want 3", len(cells))
	}

	tests := []struct {
		index int
		want  rune
		style lipgloss.Style
		name  string
	}{
		{0, 'a', cellMatchedStyle, "matched"},
		{1, 'b', cellMismatchedStyle, "mismatched"},
		{2, 'c', cellCursorStyle, "cursor"},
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

	cells := styleReference(refRunes, input)
	if len(cells) != 3 {
		t.Fatalf("styleReference returned %d cells, want 3", len(cells))
	}
	for i, cell := range cells {
		if !sameStyle(cell.Style, cellMatchedStyle) {
			t.Errorf("cell %d: expected matched style when fully typed", i)
		}
		if sameStyle(cell.Style, cellCursorStyle) {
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

	view := m.View()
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

	if before := m.View(); !strings.Contains(before, "0/3") {
		t.Fatalf("View() before typing missing Progress 0/3; got:\n%s", before)
	}

	m = updateTyping(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})

	after := m.View()
	if !strings.Contains(after, "1/3") {
		t.Errorf("View() after typing 'a' missing Progress 1/3; got:\n%s", after)
	}
}

// TestTypingViewStatusBarNilSession asserts the nil-sess guard renders a zeroed
// bar (keeps TestViewNonEmptyPerScreen's typing screen non-empty and safe).
func TestTypingViewStatusBarNilSession(t *testing.T) {
	m := newTypingModel(nil, 0, 0)

	view := m.View()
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

	view := m.View()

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

	view := m.View()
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

	view := m.View()
	offs := firstRuneOffsets(view, []rune{'a', 'f'})
	if offs[0] < 0 || offs[1] < 0 {
		t.Fatalf("View() missing reference runes; a=%d f=%d\n%s", offs[0], offs[1], view)
	}
	if offs[0] >= offs[1] {
		t.Errorf("LTR reference not in logical order: 'a' offset %d not before 'f' offset %d", offs[0], offs[1])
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
		{Rune: 'a', Index: 0, Style: cellMatchedStyle},
		{Rune: 'b', Index: 1, Style: cellMismatchedStyle},
		{Rune: 'c', Index: 2, Style: cellCursorStyle},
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
