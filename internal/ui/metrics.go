package ui

import (
	"fmt"
	"time"

	"github.com/siarheistsiapanau/typing-trainer/internal/stats"
)

// uiMetrics is the UI-side derived-metrics snapshot (AD-10). It wraps the
// unchanged stats.Calculator output and adds WPM, which stats.Metrics does not
// carry. This is the single owner of derived metrics for the Bubble Tea UI:
// both the live status bar (Story 1.4) and the results view (Story 1.5) read
// from it. Named uiMetrics to avoid colliding with the legacy StatusStats in
// status_bar.go.
type uiMetrics struct {
	Elapsed  time.Duration
	Typed    int
	Total    int
	Correct  int
	Errors   int
	Accuracy float64
	WPM      float64
}

// deriveMetrics computes the UI metrics for a (reference, input, elapsed)
// snapshot. It delegates character counting and accuracy to the unchanged
// stats.Calculator (never re-counting characters) and adds WPM using the pinned
// formula: WPM = (correctChars / 5) / elapsedMinutes, guarded to 0 when elapsed
// is not positive (mirrors legacy status_bar.go zero-handling).
func deriveMetrics(reference, input string, elapsed time.Duration) uiMetrics {
	m := stats.NewCalculator().Calculate(reference, input, elapsed)

	wpm := 0.0
	if elapsed > 0 {
		words := float64(m.CorrectCharacters) / 5.0
		wpm = words / elapsed.Minutes()
	}

	return uiMetrics{
		Elapsed:  m.ElapsedTime,
		Typed:    m.TotalCharacters,
		Total:    len([]rune(reference)),
		Correct:  m.CorrectCharacters,
		Errors:   m.ErrorCount,
		Accuracy: m.AccuracyPercent,
		WPM:      wpm,
	}
}

// formatMMSS formats a duration as zero-padded MM:SS with minute rollover.
// Named formatMMSS to avoid colliding with the legacy formatDuration in
// status_bar.go; the computation mirrors it exactly.
func formatMMSS(d time.Duration) string {
	seconds := int(d.Seconds())
	minutes := seconds / 60
	seconds = seconds % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
