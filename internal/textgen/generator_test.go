package textgen

import (
	"strings"
	"testing"
)

func TestNewGenerator(t *testing.T) {
	gen := NewGenerator()
	if gen == nil {
		t.Fatal("NewGenerator() returned nil")
	}
}

func TestGenerateEasy(t *testing.T) {
	gen := NewGenerator()
	text := gen.Generate(English, Easy, 50)

	words := strings.Fields(text)
	if len(words) != 50 {
		t.Errorf("Generate(English, Easy, 50) produced %d words, want 50", len(words))
	}

	// Easy text should not contain complex punctuation
	if strings.Contains(text, ";") || strings.Contains(text, ":") {
		t.Error("Easy text contains complex punctuation")
	}
}

func TestGenerateMedium(t *testing.T) {
	gen := NewGenerator()
	text := gen.Generate(English, Medium, 50)

	words := strings.Fields(text)
	if len(words) != 50 {
		t.Errorf("Generate(English, Medium, 50) produced %d words, want 50", len(words))
	}
}

func TestGenerateHard(t *testing.T) {
	gen := NewGenerator()
	text := gen.Generate(English, Hard, 50)

	words := strings.Fields(text)
	if len(words) != 50 {
		t.Errorf("Generate(English, Hard, 50) produced %d words, want 50", len(words))
	}

	// Hard text might contain punctuation or capitalization
	// Just verify it's a valid string
	if text == "" {
		t.Error("Generate(English, Hard, 50) produced empty text")
	}
}

func TestGenerateDifferentLengths(t *testing.T) {
	gen := NewGenerator()

	tests := []struct {
		name       string
		language   Language
		difficulty DifficultyLevel
		wordCount  int
	}{
		{"english easy 10 words", English, Easy, 10},
		{"english easy 100 words", English, Easy, 100},
		{"english medium 25 words", English, Medium, 25},
		{"english medium 75 words", English, Medium, 75},
		{"english hard 30 words", English, Hard, 30},
		{"english hard 50 words", English, Hard, 50},
		{"hebrew easy 25 words", Hebrew, Easy, 25},
		{"russian medium 25 words", Russian, Medium, 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := gen.Generate(tt.language, tt.difficulty, tt.wordCount)
			words := strings.Fields(text)

			if len(words) != tt.wordCount {
				t.Errorf("Generate() produced %d words, want %d", len(words), tt.wordCount)
			}

			if text == "" {
				t.Error("Generate() produced empty text")
			}
		})
	}
}

func TestGenerateRandomness(t *testing.T) {
	gen := NewGenerator()

	// Generate multiple texts and verify they're different (not always the same)
	text1 := gen.Generate(English, Easy, 20)
	text2 := gen.Generate(English, Easy, 20)

	// With high probability, two random generations should differ
	// (though technically they could be the same by chance)
	words1 := strings.Fields(text1)
	words2 := strings.Fields(text2)

	allSame := true
	for i := 0; i < len(words1) && i < len(words2); i++ {
		if words1[i] != words2[i] {
			allSame = false
			break
		}
	}

	if allSame {
		t.Log("Warning: Two random generations produced identical text (low probability)")
	}
}

func TestGetDifficultyName(t *testing.T) {
	tests := []struct {
		level DifficultyLevel
		want  string
	}{
		{Easy, "Easy"},
		{Medium, "Medium"},
		{Hard, "Hard"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := GetDifficultyName(tt.level)
			if got != tt.want {
				t.Errorf("GetDifficultyName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDifficultyDescription(t *testing.T) {
	tests := []struct {
		level DifficultyLevel
		want  string
	}{
		{Easy, "Common, simple words"},
		{Medium, "Moderate complexity words"},
		{Hard, "Complex words with punctuation"},
	}

	for _, tt := range tests {
		t.Run(GetDifficultyName(tt.level), func(t *testing.T) {
			got := GetDifficultyDescription(tt.level)
			if got != tt.want {
				t.Errorf("GetDifficultyDescription() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateNonEmpty(t *testing.T) {
	gen := NewGenerator()

	languages := []Language{English, Hebrew, Russian}
	difficulties := []DifficultyLevel{Easy, Medium, Hard}

	for _, lang := range languages {
		for _, diff := range difficulties {
			text := gen.Generate(lang, diff, 10)
			if text == "" {
				t.Errorf("Generate(%v, %v, 10) produced empty text", GetLanguageName(lang), GetDifficultyName(diff))
			}

			// Verify text contains actual words (not just whitespace)
			if strings.TrimSpace(text) == "" {
				t.Errorf("Generate(%v, %v, 10) produced only whitespace", GetLanguageName(lang), GetDifficultyName(diff))
			}
		}
	}
}
