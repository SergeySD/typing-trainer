package ui

import (
	"reflect"
	"testing"
)

func TestComputeBidi(t *testing.T) {
	tests := []struct {
		name                string
		text                string
		wantVisual          string
		wantLogicalToVisual []int
		wantDirection       Direction
	}{
		{
			name:                "pure LTR",
			text:                "hello",
			wantVisual:          "hello",
			wantLogicalToVisual: []int{0, 1, 2, 3, 4},
			wantDirection:       DirectionLTR,
		},
		{
			name:                "pure RTL hebrew",
			text:                "שלום",
			wantVisual:          "םולש",
			wantLogicalToVisual: []int{3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Base+marks inside a multi-letter RTL word: the base rune ש
			// is followed by two combining marks (qamats U+05B8,
			// shin-dot U+05C1), which must stay attached to it in visual
			// order rather than being reversed independently.
			name:                "RTL word with base+combining-marks cluster mid-word",
			text:                "שָׁלום",
			wantVisual:          "םולשָׁ",
			wantLogicalToVisual: []int{3, 4, 5, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Two base+mark clusters in a single RTL word (fully
			// vocalized "שלום"): ש+qamats+shin-dot and ו+holam are each a
			// distinct cluster. The group order reverses while each
			// cluster's base-then-marks order is preserved, so no mark
			// leaks onto a neighboring base. This is the core L2+L3
			// interaction; the other cases only exercise one cluster per
			// run.
			name:                "RTL word with multiple base+mark clusters",
			text:                "שָׁלוֹם",
			wantVisual:          "םוֹלשָׁ",
			wantLogicalToVisual: []int{4, 5, 6, 3, 1, 2, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// A single base+mark cluster with no other letters: the whole
			// run is one group, so visual order is unchanged.
			name:                "single base+mark cluster, no other letters",
			text:                "שָ",
			wantVisual:          "שָ",
			wantLogicalToVisual: []int{0, 1},
			wantDirection:       DirectionRTL,
		},
		{
			// Mark-free RTL text (no-regression check): identical to the
			// pre-fix rune-by-rune reversal behavior.
			name:                "mark-free RTL text (no-regression check)",
			text:                "שלום",
			wantVisual:          "םולש",
			wantLogicalToVisual: []int{3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Mark-preserving reversal composed with a trailing digit
			// run: the RTL Hebrew run (with its combining-mark cluster
			// intact) and the following EN digit run must each land in
			// the correct visual position relative to each other.
			name:                "RTL base+marks cluster composed with a trailing digit run",
			text:                "שָׁלום 123",
			wantVisual:          "123 םולשָׁ",
			wantLogicalToVisual: []int{7, 8, 9, 6, 5, 4, 3, 0, 1, 2},
			wantDirection:       DirectionRTL,
		},
		{
			// Mark-preserving reversal composed with an LTR base
			// direction and surrounding Latin islands: the interior
			// RTL run (with its combining-mark cluster intact) is
			// reversed in place while the LTR base direction keeps
			// overall run order unchanged.
			name:                "RTL base+marks cluster composed with surrounding LTR islands",
			text:                "abc שָׁלום def",
			wantVisual:          "abc םולשָׁ def",
			wantLogicalToVisual: []int{0, 1, 2, 3, 7, 8, 9, 6, 5, 4, 10, 11, 12, 13},
			wantDirection:       DirectionLTR,
		},
		{
			name:                "mixed RTL and digits",
			text:                "שלום 123",
			wantVisual:          "123 םולש",
			wantLogicalToVisual: []int{7, 6, 5, 4, 3, 0, 1, 2},
			wantDirection:       DirectionRTL,
		},
		{
			name:                "mixed RTL and punctuation",
			text:                "שלום, עולם!",
			wantVisual:          "!םלוע ,םולש",
			wantLogicalToVisual: []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// The digit run precedes the Hebrew run in logical order here
			// (as opposed to the "mixed RTL and digits" case above, where it
			// follows). Base direction must still resolve to RTL -- the
			// paragraph's base direction is governed by UAX #9 P2/P3's first
			// strong character (here, the first Hebrew letter), not by
			// whichever run happens to appear first logically.
			name:                "mixed RTL and digits, digits first",
			text:                "123 שלום",
			wantVisual:          "םולש 123",
			wantLogicalToVisual: []int{5, 6, 7, 4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// LTR base direction with an interior RTL (Hebrew) island: three
			// directional runs (LTR, RTL, LTR). Exercises per-run internal
			// reversal with no run-order reversal (an LTR base keeps the
			// logical run order). Hand-verified against UAX #9 rule L2.
			name:                "LTR base with interior RTL island",
			text:                "abc שלום def",
			wantVisual:          "abc םולש def",
			wantLogicalToVisual: []int{0, 1, 2, 3, 7, 6, 5, 4, 8, 9, 10, 11},
			wantDirection:       DirectionLTR,
		},
		{
			// RTL base direction with an interior LTR (Latin) island: three
			// directional runs (RTL, LTR, RTL). Exercises run-order reversal
			// (RTL base) combined with per-run internal reversal of the two
			// Hebrew runs, while the Latin island keeps its own order.
			// Hand-verified against UAX #9 rule L2.
			name:                "RTL base with interior LTR island",
			text:                "שלום abc עולם",
			wantVisual:          "םלוע abc םולש",
			wantLogicalToVisual: []int{12, 11, 10, 9, 8, 5, 6, 7, 4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Story 2.3: RTL base direction with three interleaved
			// opposite-direction/weak runs after the initial Hebrew run --
			// digits (EN), a Latin word (L), and trailing punctuation (ON).
			// The RTL base reverses run order (later logical runs land
			// further left) while each run's own internal order is
			// preserved (digits and "world" are not internally reversed;
			// only the Hebrew run is). Verified against actual ComputeBidi
			// output and cross-checked rune-by-rune against UAX #9 rule L2.
			name:                "RTL base with interleaved digits, Latin word, and punctuation",
			text:                "שלום 123 world!",
			wantVisual:          "!world 123 םולש",
			wantLogicalToVisual: []int{14, 13, 12, 11, 10, 7, 8, 9, 6, 1, 2, 3, 4, 5, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Injected RLM (U+200F) preceding Hebrew text. RLM carries the
			// strong R bidi class, so it joins the Hebrew run and resolves
			// the base direction to RTL; it flows through as an ordinary
			// rune in the logical<->visual bijection rather than being
			// stripped or special-cased.
			name:                "injected RLM before RTL text",
			text:                "‏שלום",
			wantVisual:          "םולש‏",
			wantLogicalToVisual: []int{4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Injected LRM (U+200E) inside RTL text, immediately before a
			// digit run. LRM carries the strong L bidi class, so it and the
			// following digits form their own run distinct from the Hebrew
			// run; it must appear exactly once in the visual output with no
			// duplicate or dropped index.
			name:                "injected LRM inside RTL text",
			text:                "שלום ‎123",
			wantVisual:          "‎123 םולש",
			wantLogicalToVisual: []int{8, 7, 6, 5, 4, 0, 1, 2, 3},
			wantDirection:       DirectionRTL,
		},
		{
			// Isolate-wrapped (RLI...PDI, U+2067/U+2069) Hebrew content
			// followed by Latin text. Per UAX #9 rule P2, isolate contents
			// are skipped when scanning for the paragraph's first strong
			// character, so the base direction must resolve LTR (from the
			// "a" in "abc") rather than RTL (which the pre-fix
			// resolveBaseDirection incorrectly returned by matching the
			// isolate-enclosed Hebrew). The isolate markers themselves flow
			// through as ordinary runes.
			name:                "isolate-wrapped RTL content inside an LTR sentence",
			text:                "⁧שלום⁩ abc",
			wantVisual:          "⁧םולש⁩ abc",
			wantLogicalToVisual: []int{0, 4, 3, 2, 1, 5, 6, 7, 8, 9},
			wantDirection:       DirectionLTR,
		},
		{
			// Isolate-wrapped (LRI...PDI, U+2066/U+2069) Latin content
			// followed by Hebrew text. The isolate-enclosed "abc" is
			// skipped per P2, so the base direction resolves RTL from the
			// first strong character outside any isolate (the first Hebrew
			// letter).
			name:                "isolate-wrapped LTR content inside an RTL sentence",
			text:                "⁦abc⁩ שלום",
			wantVisual:          "םולש ⁩abc⁦",
			wantLogicalToVisual: []int{9, 6, 7, 8, 5, 4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// An isolate that never closes (no matching PDI): per UAX #9 P2,
			// "skipping over any characters between an isolate initiator and
			// its matching PDI or, if it has no matching PDI, the end of the
			// paragraph" -- so every character after the unmatched RLI is
			// skipped for base-direction purposes and resolution falls
			// through to the LTR default (P3).
			name:                "unterminated isolate initiator",
			text:                "⁧שלום",
			wantVisual:          "⁧םולש",
			wantLogicalToVisual: []int{0, 4, 3, 2, 1},
			wantDirection:       DirectionLTR,
		},
		{
			// A stray PDI with no preceding isolate initiator to close. Per
			// the depth-tracking implementation this is a guarded no-op (depth
			// only decrements while positive), so scanning continues normally
			// and the following Hebrew resolves the base direction to RTL.
			name:                "stray leading PDI with no matching isolate initiator",
			text:                "⁩שלום",
			wantVisual:          "םולש⁩",
			wantLogicalToVisual: []int{4, 3, 2, 1, 0},
			wantDirection:       DirectionRTL,
		},
		{
			// Nested isolates (LRI wrapping RLI wrapping Hebrew, both properly
			// closed) must fully skip the doubly-wrapped Hebrew content when
			// scanning for the first strong character, resolving from the
			// first strong character outside both isolates (the "a" in "abc").
			name:                "nested isolates skip through both levels",
			text:                "⁦⁧שלום⁩⁩ abc",
			wantVisual:          "⁦⁧םולש⁩⁩ abc",
			wantLogicalToVisual: []int{0, 1, 5, 4, 3, 2, 6, 7, 8, 9, 10, 11},
			wantDirection:       DirectionLTR,
		},
		{
			// An isolate that wraps the entire text, with no strong character
			// anywhere outside it: the P2 scan finds nothing at depth 0, so
			// resolution falls through to the LTR default (P3).
			name:                "isolate wraps the entire text with no strong character outside it",
			text:                "⁧שלום⁩",
			wantVisual:          "⁧םולש⁩",
			wantLogicalToVisual: []int{0, 4, 3, 2, 1, 5},
			wantDirection:       DirectionLTR,
		},
		{
			name:                "empty string",
			text:                "",
			wantVisual:          "",
			wantLogicalToVisual: []int{},
			wantDirection:       DirectionLTR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeBidi(tt.text)

			if gotVisual := string(got.Visual); gotVisual != tt.wantVisual {
				t.Errorf("ComputeBidi(%q).Visual = %q, want %q", tt.text, gotVisual, tt.wantVisual)
			}

			if !reflect.DeepEqual(got.LogicalToVisual, tt.wantLogicalToVisual) {
				t.Errorf("ComputeBidi(%q).LogicalToVisual = %v, want %v", tt.text, got.LogicalToVisual, tt.wantLogicalToVisual)
			}

			if got.Direction != tt.wantDirection {
				t.Errorf("ComputeBidi(%q).Direction = %v, want %v", tt.text, got.Direction, tt.wantDirection)
			}

			// The index map must be a true bijection between logical and
			// visual positions: LogicalToVisual and VisualToLogical must be
			// exact inverses of one another, and every logical rune must
			// land at the visual position its own map entry claims.
			logicalRunes := []rune(tt.text)
			if len(got.LogicalToVisual) != len(logicalRunes) {
				t.Fatalf("ComputeBidi(%q).LogicalToVisual has len %d, want %d", tt.text, len(got.LogicalToVisual), len(logicalRunes))
			}
			if len(got.VisualToLogical) != len(logicalRunes) {
				t.Fatalf("ComputeBidi(%q).VisualToLogical has len %d, want %d", tt.text, len(got.VisualToLogical), len(logicalRunes))
			}
			for logicalIdx, visualIdx := range got.LogicalToVisual {
				if visualIdx < 0 || visualIdx >= len(got.Visual) {
					t.Fatalf("ComputeBidi(%q).LogicalToVisual[%d] = %d out of range [0,%d)", tt.text, logicalIdx, visualIdx, len(got.Visual))
				}
				if got.VisualToLogical[visualIdx] != logicalIdx {
					t.Errorf("ComputeBidi(%q).VisualToLogical[%d] = %d, want %d (inverse of LogicalToVisual)", tt.text, visualIdx, got.VisualToLogical[visualIdx], logicalIdx)
				}
				if got.Visual[visualIdx] != logicalRunes[logicalIdx] {
					t.Errorf("ComputeBidi(%q): rune at logical index %d (%q) does not match rune at its mapped visual index %d (%q)", tt.text, logicalIdx, logicalRunes[logicalIdx], visualIdx, got.Visual[visualIdx])
				}
			}
		})
	}
}

func TestComputeBidiEmptyStringHasNoNilSlices(t *testing.T) {
	got := ComputeBidi("")

	if got.Visual == nil {
		t.Error("ComputeBidi(\"\").Visual is nil, want empty non-nil slice")
	}
	if got.LogicalToVisual == nil {
		t.Error("ComputeBidi(\"\").LogicalToVisual is nil, want empty non-nil slice")
	}
	if got.VisualToLogical == nil {
		t.Error("ComputeBidi(\"\").VisualToLogical is nil, want empty non-nil slice")
	}
	if len(got.Visual) != 0 || len(got.LogicalToVisual) != 0 || len(got.VisualToLogical) != 0 {
		t.Error("ComputeBidi(\"\") slices should all be empty")
	}
	if got.Direction != DirectionLTR {
		t.Errorf("ComputeBidi(\"\").Direction = %v, want DirectionLTR", got.Direction)
	}
}
