package stats

import (
	"testing"
	"time"
)

func TestCalculate(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name          string
		referenceText string
		userInput     string
		elapsedTime   time.Duration
		wantCorrect   int
		wantErrors    int
		wantAccuracy  float64
	}{
		{
			name:          "perfect match",
			referenceText: "hello",
			userInput:     "hello",
			elapsedTime:   5 * time.Second,
			wantCorrect:   5,
			wantErrors:    0,
			wantAccuracy:  100.0,
		},
		{
			name:          "all wrong",
			referenceText: "hello",
			userInput:     "xxxxx",
			elapsedTime:   5 * time.Second,
			wantCorrect:   0,
			wantErrors:    5,
			wantAccuracy:  0.0,
		},
		{
			name:          "partial correct",
			referenceText: "hello",
			userInput:     "hxllo",
			elapsedTime:   5 * time.Second,
			wantCorrect:   4,
			wantErrors:    1,
			wantAccuracy:  80.0,
		},
		{
			name:          "with spaces",
			referenceText: "hello world",
			userInput:     "hello world",
			elapsedTime:   10 * time.Second,
			wantCorrect:   11,
			wantErrors:    0,
			wantAccuracy:  100.0,
		},
		{
			name:          "empty input",
			referenceText: "test",
			userInput:     "",
			elapsedTime:   0,
			wantCorrect:   0,
			wantErrors:    0,
			wantAccuracy:  0.0,
		},
		{
			name:          "50% accuracy",
			referenceText: "abcd",
			userInput:     "axcx",
			elapsedTime:   4 * time.Second,
			wantCorrect:   2,
			wantErrors:    2,
			wantAccuracy:  50.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics := calc.Calculate(tt.referenceText, tt.userInput, tt.elapsedTime)

			if metrics.TotalCharacters != len([]rune(tt.userInput)) {
				t.Errorf("TotalCharacters = %d, want %d", metrics.TotalCharacters, len([]rune(tt.userInput)))
			}

			if metrics.CorrectCharacters != tt.wantCorrect {
				t.Errorf("CorrectCharacters = %d, want %d", metrics.CorrectCharacters, tt.wantCorrect)
			}

			if metrics.ErrorCount != tt.wantErrors {
				t.Errorf("ErrorCount = %d, want %d", metrics.ErrorCount, tt.wantErrors)
			}

			if metrics.AccuracyPercent != tt.wantAccuracy {
				t.Errorf("AccuracyPercent = %.2f, want %.2f", metrics.AccuracyPercent, tt.wantAccuracy)
			}

			if metrics.ElapsedTime != tt.elapsedTime {
				t.Errorf("ElapsedTime = %v, want %v", metrics.ElapsedTime, tt.elapsedTime)
			}
		})
	}
}

func TestCalculateWithUnicode(t *testing.T) {
	calc := NewCalculator()

	referenceText := "café"
	userInput := "café"
	elapsed := 2 * time.Second

	metrics := calc.Calculate(referenceText, userInput, elapsed)

	if metrics.TotalCharacters != 4 {
		t.Errorf("TotalCharacters = %d, want 4 (Unicode handling)", metrics.TotalCharacters)
	}

	if metrics.CorrectCharacters != 4 {
		t.Errorf("CorrectCharacters = %d, want 4", metrics.CorrectCharacters)
	}

	if metrics.AccuracyPercent != 100.0 {
		t.Errorf("AccuracyPercent = %.2f, want 100.00", metrics.AccuracyPercent)
	}
}
