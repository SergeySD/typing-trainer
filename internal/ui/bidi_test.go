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
