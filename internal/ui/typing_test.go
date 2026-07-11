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

// TestTypingViewRTLReversesReference asserts an RTL (Hebrew) reference is rendered
// in reversed visual order: the last logical rune appears before the first in the
// output (carried-over stopgap). Comparison/scoring stay logical; only rendering
// reverses.
func TestTypingViewRTLReversesReference(t *testing.T) {
	ref := "אבגדה" // all-unique Hebrew runes: IsRTL classifies this as RTL
	if !rtlHandler.IsRTL(ref) {
		t.Fatalf("test precondition failed: IsRTL(%q) = false", ref)
	}
	sess := session.NewSession(ref)
	m := newTypingModel(sess, 0, 0)

	view := m.View()
	refRunes := []rune(ref)
	first, last := refRunes[0], refRunes[len(refRunes)-1]

	offs := firstRuneOffsets(view, []rune{first, last})
	if offs[0] < 0 || offs[1] < 0 {
		t.Fatalf("View() missing reference runes; first=%d last=%d\n%s", offs[0], offs[1], view)
	}
	if offs[1] >= offs[0] {
		t.Errorf("RTL reference not reversed: last rune offset %d not before first rune offset %d", offs[1], offs[0])
	}
}

// TestTypingViewLTRKeepsLogicalOrder asserts an LTR reference renders in logical
// (unreversed) order: the first logical rune appears before the last.
func TestTypingViewLTRKeepsLogicalOrder(t *testing.T) {
	ref := "abcdef"
	if rtlHandler.IsRTL(ref) {
		t.Fatalf("test precondition failed: IsRTL(%q) = true", ref)
	}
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

// TestReverseCells asserts the pure RTL projection helper (used for both the
// reference and input panes): it reverses cell order while each cell keeps its
// own logical Index and Style, so per-character colors travel with their runes.
func TestReverseCells(t *testing.T) {
	cells := []StyledCell{
		{Rune: 'a', Index: 0, Style: cellMatchedStyle},
		{Rune: 'b', Index: 1, Style: cellMismatchedStyle},
		{Rune: 'c', Index: 2, Style: cellCursorStyle},
	}
	got := reverseCells(cells)

	if len(got) != len(cells) {
		t.Fatalf("reverseCells changed length: got %d, want %d", len(got), len(cells))
	}
	// lipgloss.Style is not comparable with ==, so check Rune/Index directly and
	// the Style via its rendered output.
	for i, want := range []StyledCell{cells[2], cells[1], cells[0]} {
		if got[i].Rune != want.Rune || got[i].Index != want.Index {
			t.Errorf("reverseCells[%d] = {%q,%d}, want {%q,%d} (Index must survive reversal)", i, got[i].Rune, got[i].Index, want.Rune, want.Index)
		}
		if got[i].Style.Render("x") != want.Style.Render("x") {
			t.Errorf("reverseCells[%d] Style not preserved through reversal", i)
		}
	}
	// Input must be an untouched copy, not reversed in place.
	if cells[0].Rune != 'a' {
		t.Errorf("reverseCells mutated its input: cells[0].Rune = %q", cells[0].Rune)
	}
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
