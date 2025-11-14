package session

import (
	"testing"
	"time"
)

func TestNewSession(t *testing.T) {
	refText := "Hello World"
	session := NewSession(refText)

	if session == nil {
		t.Fatal("NewSession returned nil")
	}

	if session.ReferenceText != refText {
		t.Errorf("Expected reference text %q, got %q", refText, session.ReferenceText)
	}

	if session.StartTime != nil {
		t.Error("StartTime should be nil before first character")
	}

	if !session.IsActive {
		t.Error("Session should be active")
	}

	if len(session.UserInput) != 0 {
		t.Error("UserInput should be empty initially")
	}
}

func TestAddCharacter(t *testing.T) {
	session := NewSession("test")

	// First character should start the timer
	session.AddCharacter('a')

	if session.StartTime == nil {
		t.Error("StartTime should be set after first character")
	}

	if len(session.UserInput) != 1 {
		t.Errorf("Expected 1 character, got %d", len(session.UserInput))
	}

	if session.UserInput[0] != 'a' {
		t.Errorf("Expected character 'a', got %c", session.UserInput[0])
	}

	// Add more characters
	session.AddCharacter('b')
	session.AddCharacter('c')

	if len(session.UserInput) != 3 {
		t.Errorf("Expected 3 characters, got %d", len(session.UserInput))
	}

	expected := "abc"
	actual := session.GetUserInput()
	if actual != expected {
		t.Errorf("Expected %q, got %q", expected, actual)
	}
}

func TestGetElapsedTime(t *testing.T) {
	session := NewSession("test")

	// Should be 0 before starting
	elapsed := session.GetElapsedTime()
	if elapsed != 0 {
		t.Errorf("Expected 0 elapsed time, got %v", elapsed)
	}

	// Add character to start timer
	session.AddCharacter('a')

	// Small delay
	time.Sleep(10 * time.Millisecond)

	elapsed = session.GetElapsedTime()
	if elapsed < 10*time.Millisecond {
		t.Errorf("Expected at least 10ms elapsed, got %v", elapsed)
	}
}

func TestIsComplete(t *testing.T) {
	refText := "abc"
	session := NewSession(refText)

	if session.IsComplete() {
		t.Error("Session should not be complete initially")
	}

	session.AddCharacter('a')
	if session.IsComplete() {
		t.Error("Session should not be complete after 1 character")
	}

	session.AddCharacter('b')
	if session.IsComplete() {
		t.Error("Session should not be complete after 2 characters")
	}

	session.AddCharacter('c')
	if !session.IsComplete() {
		t.Error("Session should be complete after all characters")
	}
}

func TestGetProgress(t *testing.T) {
	session := NewSession("test")

	if session.GetProgress() != 0 {
		t.Error("Progress should be 0 initially")
	}

	session.AddCharacter('a')
	if session.GetProgress() != 1 {
		t.Errorf("Expected progress 1, got %d", session.GetProgress())
	}

	session.AddCharacter('b')
	session.AddCharacter('c')
	if session.GetProgress() != 3 {
		t.Errorf("Expected progress 3, got %d", session.GetProgress())
	}
}

func TestGetTotalCharacters(t *testing.T) {
	tests := []struct {
		name     string
		refText  string
		expected int
	}{
		{"simple text", "hello", 5},
		{"with spaces", "hello world", 11},
		{"unicode", "café", 4},
		{"empty", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := NewSession(tt.refText)
			actual := session.GetTotalCharacters()
			if actual != tt.expected {
				t.Errorf("Expected %d characters, got %d", tt.expected, actual)
			}
		})
	}
}

func TestSpecialCharacters(t *testing.T) {
	session := NewSession("test")

	// Test space
	session.AddCharacter(' ')
	if session.UserInput[0] != ' ' {
		t.Error("Space character not captured correctly")
	}

	// Test punctuation
	session.AddCharacter('.')
	session.AddCharacter(',')
	session.AddCharacter('!')

	expected := " .,!"
	actual := session.GetUserInput()
	if actual != expected {
		t.Errorf("Expected %q, got %q", expected, actual)
	}
}
