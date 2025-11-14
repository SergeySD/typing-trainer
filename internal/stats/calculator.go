package stats

import (
	"time"
)

// Metrics holds session performance data
type Metrics struct {
	TotalCharacters   int
	CorrectCharacters int
	ErrorCount        int
	AccuracyPercent   float64
	ElapsedTime       time.Duration
}

// Calculator computes statistics from session data
type Calculator struct{}

// NewCalculator creates a new statistics calculator
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Calculate computes metrics by comparing user input with reference text
func (c *Calculator) Calculate(referenceText string, userInput string, elapsedTime time.Duration) *Metrics {
	refRunes := []rune(referenceText)
	inputRunes := []rune(userInput)

	totalChars := len(inputRunes)
	correctChars := 0

	// Compare character by character
	minLen := min(len(refRunes), len(inputRunes))
	for i := 0; i < minLen; i++ {
		if refRunes[i] == inputRunes[i] {
			correctChars++
		}
	}

	errorCount := totalChars - correctChars

	// Calculate accuracy percentage
	var accuracy float64
	if totalChars > 0 {
		accuracy = float64(correctChars) / float64(totalChars) * 100.0
	} else {
		accuracy = 0.0
	}

	return &Metrics{
		TotalCharacters:   totalChars,
		CorrectCharacters: correctChars,
		ErrorCount:        errorCount,
		AccuracyPercent:   accuracy,
		ElapsedTime:       elapsedTime,
	}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
