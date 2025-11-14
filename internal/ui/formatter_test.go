package ui

import (
	"testing"
)

func TestFormatReferenceText(t *testing.T) {
	formatter := NewFormatter()

	tests := []struct {
		name          string
		referenceText string
		userInput     string
		currentPos    int
		wantContains  []string // Substrings we expect to find
	}{
		{
			name:          "no input yet - first char highlighted",
			referenceText: "hello",
			userInput:     "",
			currentPos:    0,
			wantContains:  []string{"[yellow]h[white]", "e", "l", "l", "o"},
		},
		{
			name:          "one correct character",
			referenceText: "hello",
			userInput:     "h",
			currentPos:    1,
			wantContains:  []string{"[green]h[white]", "[yellow]e[white]"},
		},
		{
			name:          "one incorrect character",
			referenceText: "hello",
			userInput:     "x",
			currentPos:    1,
			wantContains:  []string{"[red]h[white]", "[yellow]e[white]"},
		},
		{
			name:          "mixed correct and incorrect",
			referenceText: "hello",
			userInput:     "hxllo",
			currentPos:    5,
			wantContains:  []string{"[green]h[white]", "[red]e[white]", "[green]l[white]"},
		},
		{
			name:          "all correct",
			referenceText: "test",
			userInput:     "test",
			currentPos:    4,
			wantContains:  []string{"[green]t[white]", "[green]e[white]", "[green]s[white]", "[green]t[white]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.FormatReferenceText(tt.referenceText, tt.userInput, tt.currentPos)

			// Check that expected substrings are present
			for _, expected := range tt.wantContains {
				if !contains(result, expected) {
					t.Errorf("FormatReferenceText() result = %q, want to contain %q", result, expected)
				}
			}
		})
	}
}

func TestFormatInputText(t *testing.T) {
	formatter := NewFormatter()

	tests := []struct {
		name          string
		referenceText string
		userInput     string
		wantContains  []string
	}{
		{
			name:          "empty input",
			referenceText: "test",
			userInput:     "",
			wantContains:  []string{},
		},
		{
			name:          "all correct",
			referenceText: "hello",
			userInput:     "hello",
			wantContains:  []string{"[green]h[white]", "[green]e[white]", "[green]l[white]", "[green]o[white]"},
		},
		{
			name:          "all incorrect",
			referenceText: "hello",
			userInput:     "xxxxx",
			wantContains:  []string{"[red]x[white]"},
		},
		{
			name:          "mixed correct and incorrect",
			referenceText: "hello",
			userInput:     "hxllo",
			wantContains:  []string{"[green]h[white]", "[red]x[white]", "[green]l[white]"},
		},
		{
			name:          "excess characters beyond reference",
			referenceText: "hi",
			userInput:     "hi123",
			wantContains:  []string{"[green]h[white]", "[green]i[white]", "[red]1[white]", "[red]2[white]", "[red]3[white]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.FormatInputText(tt.referenceText, tt.userInput)

			for _, expected := range tt.wantContains {
				if !contains(result, expected) {
					t.Errorf("FormatInputText() result = %q, want to contain %q", result, expected)
				}
			}
		})
	}
}

func TestFormatInputTextWithUnicode(t *testing.T) {
	formatter := NewFormatter()

	referenceText := "café"
	userInput := "café"

	result := formatter.FormatInputText(referenceText, userInput)

	// Should handle Unicode correctly
	if !contains(result, "[green]c[white]") {
		t.Errorf("FormatInputText() with Unicode failed, result = %q", result)
	}
	if !contains(result, "[green]é[white]") {
		t.Errorf("FormatInputText() with Unicode failed to format é, result = %q", result)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
