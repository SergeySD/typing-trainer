package ui

import (
	"golang.org/x/text/unicode/bidi"
)

// Direction represents the resolved base (paragraph) direction of a piece of
// logical-order text, per the Unicode Bidirectional Algorithm (UAX #9).
type Direction int

const (
	// DirectionLTR indicates a left-to-right base direction.
	DirectionLTR Direction = iota
	// DirectionRTL indicates a right-to-left base direction.
	DirectionRTL
)

// BidiMapping is the result of converting logical-order text into visual
// order via the Unicode Bidi Algorithm. It is the sole ordering authority
// for direction, alignment, and layout per AD-6: no other reversal
// heuristic should be used to compute how text is laid out on screen.
//
// Visual holds the runes of the text in the order they should be drawn on
// screen (left to right). LogicalToVisual maps each logical rune index
// (index into []rune(text)) to the visual position it lands at.
// VisualToLogical is its inverse: it maps each visual position back to the
// logical rune index of the character drawn there. Direction is the
// resolved base (paragraph) direction of the text.
type BidiMapping struct {
	Visual          []rune
	LogicalToVisual []int
	VisualToLogical []int
	Direction       Direction
}

// ComputeBidi converts logical-order text into visual order using the
// Unicode Bidi Algorithm (UAX #9), via golang.org/x/text/unicode/bidi. It is
// a pure function with no rendering or terminal dependency: given the same
// input it always returns the same output.
//
// golang.org/x/text/unicode/bidi's Paragraph.Order() returns directional
// runs in logical (source) order, each tagged with its own resolved
// direction (LeftToRight or RightToLeft) -- it does not reorder the runs
// themselves into visual order. To recover the visual order described by
// UAX #9 rule L2 for the (at most two-level) run structure this API
// exposes, this function:
//   - reverses the run order when the paragraph's base direction is RTL
//     (later logical runs are drawn further to the left), and keeps run
//     order unchanged for an LTR base direction;
//   - reverses the individual runes within any run whose own direction is
//     RTL, and leaves LTR runs' internal rune order untouched.
//
// Base direction is resolved independently via resolveBaseDirection rather
// than Paragraph.IsLeftToRight()/Direction(): those methods return the
// direction of the first directional run (Ordering.Direction() ==
// o.directions[0]), not the paragraph's UAX #9 P2/P3 base direction, so they
// give the wrong answer whenever the text's first run is a weak/embedded run
// of the opposite parity to the base direction (e.g. digits preceding
// Hebrew, as in "123 שלום").
func ComputeBidi(text string) BidiMapping {
	logicalRunes := []rune(text)
	direction := resolveBaseDirection(logicalRunes)
	if len(logicalRunes) == 0 {
		return BidiMapping{
			Visual:          []rune{},
			LogicalToVisual: []int{},
			VisualToLogical: []int{},
			Direction:       direction,
		}
	}

	var p bidi.Paragraph
	if _, err := p.SetString(text); err != nil {
		return identityBidiMapping(logicalRunes, direction)
	}

	ordering, err := p.Order()
	if err != nil || ordering.NumRuns() == 0 {
		return identityBidiMapping(logicalRunes, direction)
	}

	type run struct {
		runes    []rune
		startPos int
		rtl      bool
	}

	runs := make([]run, ordering.NumRuns())
	covered := 0
	for i := 0; i < ordering.NumRuns(); i++ {
		r := ordering.Run(i)
		start, _ := r.Pos()
		runes := []rune(r.String())
		runs[i] = run{
			runes:    runes,
			startPos: start,
			rtl:      r.Direction() == bidi.RightToLeft,
		}
		covered += len(runes)
	}

	// Determine the order in which runs are laid out visually. A RTL base
	// direction places later-logical runs further to the left, so runs are
	// visited in reverse logical order; a LTR base direction keeps the
	// logical run order.
	runOrder := make([]int, len(runs))
	for i := range runOrder {
		runOrder[i] = i
	}
	if direction == DirectionRTL {
		for i, j := 0, len(runOrder)-1; i < j; i, j = i+1, j-1 {
			runOrder[i], runOrder[j] = runOrder[j], runOrder[i]
		}
	}

	visual := make([]rune, 0, len(logicalRunes))
	logicalToVisual := make([]int, len(logicalRunes))
	visualToLogical := make([]int, 0, len(logicalRunes))

	for _, idx := range runOrder {
		r := runs[idx]
		n := len(r.runes)
		for k := 0; k < n; k++ {
			runeIdx := k
			if r.rtl {
				runeIdx = n - 1 - k
			}
			logicalIdx := r.startPos + runeIdx
			visualIdx := len(visual)
			visual = append(visual, r.runes[runeIdx])
			logicalToVisual[logicalIdx] = visualIdx
			visualToLogical = append(visualToLogical, logicalIdx)
		}
	}

	// Defensive totality guard. For every in-scope input under the pinned
	// x/text v0.40.0, Order()'s runs tile the full rune slice, so covered
	// always equals len(logicalRunes) and this branch does not execute.
	// Should a future Order() ever cover fewer runes than the input, append
	// the uncovered tail in logical order so every logical index still maps
	// to a valid, in-range visual position rather than being silently
	// dropped -- keeping the returned index map a total function.
	if covered < len(logicalRunes) {
		for logicalIdx := covered; logicalIdx < len(logicalRunes); logicalIdx++ {
			visualIdx := len(visual)
			visual = append(visual, logicalRunes[logicalIdx])
			logicalToVisual[logicalIdx] = visualIdx
			visualToLogical = append(visualToLogical, logicalIdx)
		}
	}

	return BidiMapping{
		Visual:          visual,
		LogicalToVisual: logicalToVisual,
		VisualToLogical: visualToLogical,
		Direction:       direction,
	}
}

// identityBidiMapping returns a BidiMapping that leaves runes in their
// original logical order, tagged with the given (already-resolved) base
// direction. It is used as a conservative fallback for the (practically
// unreachable, given ComputeBidi never passes bidi.Options) error paths of
// bidi.Paragraph.
func identityBidiMapping(runes []rune, direction Direction) BidiMapping {
	logicalToVisual := make([]int, len(runes))
	visualToLogical := make([]int, len(runes))
	for i := range runes {
		logicalToVisual[i] = i
		visualToLogical[i] = i
	}
	visual := make([]rune, len(runes))
	copy(visual, runes)
	return BidiMapping{
		Visual:          visual,
		LogicalToVisual: logicalToVisual,
		VisualToLogical: visualToLogical,
		Direction:       direction,
	}
}

// resolveBaseDirection determines the paragraph base direction per UAX #9
// rules P2/P3: it is the direction of the first character with a strong
// directional type (L, or R/AL), skipping weak and neutral characters
// (digits, punctuation, whitespace, etc). If no strong character is found,
// the base direction defaults to LTR.
//
// Per UAX #9 rule P2, characters inside an isolate (LRI/RLI/FSI ... PDI) are
// skipped when scanning for the first strong character -- an isolate's
// content does not affect the enclosing paragraph's base direction. This
// tracks isolate nesting depth: LRI/RLI/FSI increments it, PDI decrements it
// (only while positive, so an unmatched/stray PDI is a no-op), and only
// L/R/AL characters seen at depth 0 (i.e. outside any isolate) resolve the
// base direction.
//
// This does not account for explicit embedding/override control characters
// (LRE/RLE/LRO/RLO/PDF) -- those remain out of scope.
func resolveBaseDirection(runes []rune) Direction {
	depth := 0
	for _, r := range runes {
		props, _ := bidi.LookupRune(r)
		switch props.Class() {
		case bidi.LRI, bidi.RLI, bidi.FSI:
			depth++
		case bidi.PDI:
			if depth > 0 {
				depth--
			}
		case bidi.L:
			if depth == 0 {
				return DirectionLTR
			}
		case bidi.R, bidi.AL:
			if depth == 0 {
				return DirectionRTL
			}
		}
	}
	return DirectionLTR
}
