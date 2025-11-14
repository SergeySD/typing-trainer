package ui

import (
	"testing"
	"time"
)

func TestNewStatusBar(t *testing.T) {
	sb := NewStatusBar()

	if sb == nil {
		t.Fatal("NewStatusBar() returned nil")
	}

	if sb.GetTextView() == nil {
		t.Error("Status bar text view is nil")
	}
}

func TestStatusBarUpdate(t *testing.T) {
	sb := NewStatusBar()

	tests := []struct {
		name  string
		stats StatusStats
	}{
		{
			name: "initial state",
			stats: StatusStats{
				Progress:          0,
				Total:             100,
				CorrectCharacters: 0,
				TotalTyped:        0,
				ElapsedSeconds:    0,
			},
		},
		{
			name: "partial progress with 100% accuracy",
			stats: StatusStats{
				Progress:          50,
				Total:             100,
				CorrectCharacters: 50,
				TotalTyped:        50,
				ElapsedSeconds:    30,
			},
		},
		{
			name: "partial progress with errors",
			stats: StatusStats{
				Progress:          50,
				Total:             100,
				CorrectCharacters: 40,
				TotalTyped:        50,
				ElapsedSeconds:    60,
			},
		},
		{
			name: "complete session",
			stats: StatusStats{
				Progress:          100,
				Total:             100,
				CorrectCharacters: 95,
				TotalTyped:        100,
				ElapsedSeconds:    120,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Should not panic
			sb.Update(tt.stats)

			// Verify text was set (not empty)
			text := sb.GetTextView().GetText(false)
			if text == "" {
				t.Error("Status bar text is empty after update")
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		want     string
	}{
		{
			name:     "zero duration",
			duration: 0,
			want:     "00:00",
		},
		{
			name:     "30 seconds",
			duration: 30 * time.Second,
			want:     "00:30",
		},
		{
			name:     "1 minute",
			duration: 60 * time.Second,
			want:     "01:00",
		},
		{
			name:     "1 minute 30 seconds",
			duration: 90 * time.Second,
			want:     "01:30",
		},
		{
			name:     "10 minutes",
			duration: 600 * time.Second,
			want:     "10:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDuration(tt.duration)
			if got != tt.want {
				t.Errorf("formatDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWPMCalculation(t *testing.T) {
	sb := NewStatusBar()

	// Test case: 250 correct characters in 60 seconds
	// 250 chars / 5 = 50 words
	// 50 words / 1 minute = 50 WPM
	stats := StatusStats{
		Progress:          250,
		Total:             300,
		CorrectCharacters: 250,
		TotalTyped:        250,
		ElapsedSeconds:    60,
	}

	sb.Update(stats)

	// Should contain "50" for WPM
	text := sb.GetTextView().GetText(false)
	if !contains(text, "50") {
		t.Errorf("Expected WPM of 50 in status bar, got: %s", text)
	}
}

func TestAccuracyCalculation(t *testing.T) {
	sb := NewStatusBar()

	// Test case: 80 correct out of 100 typed = 80% accuracy
	stats := StatusStats{
		Progress:          100,
		Total:             150,
		CorrectCharacters: 80,
		TotalTyped:        100,
		ElapsedSeconds:    60,
	}

	sb.Update(stats)

	// Should contain "80.0%" for accuracy
	text := sb.GetTextView().GetText(false)
	if !contains(text, "80.0%") {
		t.Errorf("Expected accuracy of 80.0%% in status bar, got: %s", text)
	}
}
