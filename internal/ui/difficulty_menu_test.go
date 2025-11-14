package ui

import (
	"testing"

	"github.com/siarheistsiapanau/typing-trainer/internal/textgen"
)

func TestNewDifficultyMenu(t *testing.T) {
	called := false
	var receivedSelection DifficultySelection

	menu := NewDifficultyMenu(func(sel DifficultySelection) {
		called = true
		receivedSelection = sel
	})

	if menu == nil {
		t.Fatal("NewDifficultyMenu() returned nil")
	}

	if menu.GetForm() == nil {
		t.Error("Difficulty menu form is nil")
	}

	// Test default selection
	if menu.selection.Language != textgen.English {
		t.Errorf("Default language = %v, want %v", menu.selection.Language, textgen.English)
	}

	if menu.selection.Difficulty != textgen.Beginner {
		t.Errorf("Default difficulty = %v, want %v", menu.selection.Difficulty, textgen.Beginner)
	}

	if menu.selection.WordCount != 50 {
		t.Errorf("Default word count = %d, want 50", menu.selection.WordCount)
	}

	// Trigger callback
	if menu.onSelect != nil {
		menu.onSelect(menu.selection)
	}

	if !called {
		t.Error("onSelect callback was not called")
	}

	if receivedSelection.Language != textgen.English {
		t.Errorf("Received language = %v, want %v", receivedSelection.Language, textgen.English)
	}

	if receivedSelection.Difficulty != textgen.Beginner {
		t.Errorf("Received difficulty = %v, want %v", receivedSelection.Difficulty, textgen.Beginner)
	}

	if receivedSelection.WordCount != 50 {
		t.Errorf("Received word count = %d, want 50", receivedSelection.WordCount)
	}
}

func TestDifficultyMenuSelection(t *testing.T) {
	tests := []struct {
		name       string
		language   textgen.Language
		difficulty textgen.DifficultyLevel
		wordCount  int
	}{
		{"english easy 25 words", textgen.English, textgen.Easy, 25},
		{"hebrew medium 50 words", textgen.Hebrew, textgen.Medium, 50},
		{"russian hard 100 words", textgen.Russian, textgen.Hard, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var receivedSelection DifficultySelection

			menu := NewDifficultyMenu(func(sel DifficultySelection) {
				receivedSelection = sel
			})

			// Simulate selection
			menu.selection.Language = tt.language
			menu.selection.Difficulty = tt.difficulty
			menu.selection.WordCount = tt.wordCount

			// Trigger callback
			menu.onSelect(menu.selection)

			if receivedSelection.Language != tt.language {
				t.Errorf("Got language %v, want %v", receivedSelection.Language, tt.language)
			}

			if receivedSelection.Difficulty != tt.difficulty {
				t.Errorf("Got difficulty %v, want %v", receivedSelection.Difficulty, tt.difficulty)
			}

			if receivedSelection.WordCount != tt.wordCount {
				t.Errorf("Got word count %d, want %d", receivedSelection.WordCount, tt.wordCount)
			}
		})
	}
}
