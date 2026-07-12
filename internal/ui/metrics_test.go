package ui

import (
	"testing"
	"time"
)

// TestDeriveMetricsZeroed covers the "before first keystroke" matrix row:
// empty input with elapsed 0 yields all-zeroed metrics and no divide-by-zero.
func TestDeriveMetricsZeroed(t *testing.T) {
	m := deriveMetrics("hello world", "", 0)

	if m.Typed != 0 {
		t.Errorf("Typed = %d, want 0", m.Typed)
	}
	if m.Total != 11 {
		t.Errorf("Total = %d, want 11", m.Total)
	}
	if m.Correct != 0 {
		t.Errorf("Correct = %d, want 0", m.Correct)
	}
	if m.Accuracy != 0.0 {
		t.Errorf("Accuracy = %v, want 0.0", m.Accuracy)
	}
	if m.WPM != 0.0 {
		t.Errorf("WPM = %v, want 0.0", m.WPM)
	}
	if m.Elapsed != 0 {
		t.Errorf("Elapsed = %v, want 0", m.Elapsed)
	}
}

// TestDeriveMetricsPartial covers the "after partial typing" matrix row: with
// reference "hello world", input "hello" (all correct), elapsed 60s, Typed=5,
// Correct=5, Accuracy=100, and WPM=(5/5)/1.0=1.0.
func TestDeriveMetricsPartial(t *testing.T) {
	m := deriveMetrics("hello world", "hello", 60*time.Second)

	if m.Typed != 5 {
		t.Errorf("Typed = %d, want 5", m.Typed)
	}
	if m.Total != 11 {
		t.Errorf("Total = %d, want 11", m.Total)
	}
	if m.Correct != 5 {
		t.Errorf("Correct = %d, want 5", m.Correct)
	}
	if m.Errors != 0 {
		t.Errorf("Errors = %d, want 0", m.Errors)
	}
	if m.Accuracy != 100.0 {
		t.Errorf("Accuracy = %v, want 100.0", m.Accuracy)
	}
	if m.WPM != 1.0 {
		t.Errorf("WPM = %v, want 1.0", m.WPM)
	}
	if m.Elapsed != 60*time.Second {
		t.Errorf("Elapsed = %v, want 60s", m.Elapsed)
	}
}

// TestDeriveMetricsAccuracyPartial verifies accuracy for a mix of correct and
// incorrect characters: reference "hello", input "hallo" (4 of 5 correct) gives
// Accuracy = 4/5*100 = 80.
func TestDeriveMetricsAccuracyPartial(t *testing.T) {
	m := deriveMetrics("hello", "hallo", 60*time.Second)

	if m.Typed != 5 {
		t.Errorf("Typed = %d, want 5", m.Typed)
	}
	if m.Correct != 4 {
		t.Errorf("Correct = %d, want 4", m.Correct)
	}
	if m.Errors != 1 {
		t.Errorf("Errors = %d, want 1", m.Errors)
	}
	if m.Accuracy != 80.0 {
		t.Errorf("Accuracy = %v, want 80.0", m.Accuracy)
	}
	// WPM = (4/5)/1.0 = 0.8
	if m.WPM != 0.8 {
		t.Errorf("WPM = %v, want 0.8", m.WPM)
	}
}

// TestDeriveMetricsWPMZeroGuard covers the "WPM zero-guard" matrix row: any
// input with elapsed 0 must yield WPM 0 without dividing by zero.
func TestDeriveMetricsWPMZeroGuard(t *testing.T) {
	m := deriveMetrics("hello", "hello", 0)

	if m.WPM != 0.0 {
		t.Errorf("WPM = %v, want 0.0 (zero-guard)", m.WPM)
	}
}

// TestDeriveMetricsAccuracyZeroGuard covers the "accuracy zero-guard" matrix
// row: with no typed characters the Calculator guard yields Accuracy 0.
func TestDeriveMetricsAccuracyZeroGuard(t *testing.T) {
	m := deriveMetrics("hello", "", 60*time.Second)

	if m.Typed != 0 {
		t.Errorf("Typed = %d, want 0", m.Typed)
	}
	if m.Accuracy != 0.0 {
		t.Errorf("Accuracy = %v, want 0.0 (zero-guard)", m.Accuracy)
	}
}

// TestDeriveMetricsRussian confirms the helper counts runes, not bytes, for a
// Cyrillic reference (parity with English/Russian sessions).
func TestDeriveMetricsRussian(t *testing.T) {
	m := deriveMetrics("привет", "при", 60*time.Second)

	if m.Total != 6 {
		t.Errorf("Total = %d, want 6 (rune count)", m.Total)
	}
	if m.Typed != 3 {
		t.Errorf("Typed = %d, want 3", m.Typed)
	}
	if m.Correct != 3 {
		t.Errorf("Correct = %d, want 3", m.Correct)
	}
}

// TestFormatMMSS covers the "time formatting" matrix row including minute
// rollover and the zeroed case.
func TestFormatMMSS(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00"},
		{75 * time.Second, "01:15"},
		{60 * time.Second, "01:00"},
		{5 * time.Second, "00:05"},
		{600 * time.Second, "10:00"},
	}
	for _, tt := range tests {
		if got := formatMMSS(tt.d); got != tt.want {
			t.Errorf("formatMMSS(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}
