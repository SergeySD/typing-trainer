package ui

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// StatusBar displays real-time statistics during typing
type StatusBar struct {
	textView *tview.TextView
}

// NewStatusBar creates a new status bar
func NewStatusBar() *StatusBar {
	sb := &StatusBar{
		textView: tview.NewTextView().
			SetDynamicColors(true).
			SetTextAlign(tview.AlignCenter),
	}

	sb.textView.
		SetBorder(true).
		SetBorderColor(tcell.ColorYellow).
		SetTitle(" Statistics ")

	return sb
}

// GetTextView returns the underlying tview.TextView
func (sb *StatusBar) GetTextView() *tview.TextView {
	return sb.textView
}

// Update updates the status bar with current statistics
func (sb *StatusBar) Update(stats StatusStats) {
	// Calculate WPM (words per minute)
	// Standard: 5 characters = 1 word
	wpm := 0.0
	if stats.ElapsedSeconds > 0 {
		words := float64(stats.CorrectCharacters) / 5.0
		minutes := stats.ElapsedSeconds / 60.0
		wpm = words / minutes
	}

	// Format time as MM:SS
	timeStr := formatDuration(time.Duration(stats.ElapsedSeconds * float64(time.Second)))

	// Calculate accuracy
	accuracy := 0.0
	if stats.TotalTyped > 0 {
		accuracy = float64(stats.CorrectCharacters) / float64(stats.TotalTyped) * 100.0
	}

	// Build status text with colors
	statusText := fmt.Sprintf(
		"[yellow]Time:[white] %s  "+
			"[yellow]Progress:[white] %d/%d  "+
			"[yellow]Accuracy:[white] %.1f%%  "+
			"[yellow]WPM:[white] %.0f",
		timeStr,
		stats.Progress,
		stats.Total,
		accuracy,
		wpm,
	)

	sb.textView.SetText(statusText)
}

// StatusStats holds the statistics for the status bar
type StatusStats struct {
	Progress          int
	Total             int
	CorrectCharacters int
	TotalTyped        int
	ElapsedSeconds    float64
}

// formatDuration formats a duration as MM:SS
func formatDuration(d time.Duration) string {
	seconds := int(d.Seconds())
	minutes := seconds / 60
	seconds = seconds % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
