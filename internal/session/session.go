package session

import (
	"time"
)

// Session represents a typing training session
type Session struct {
	ID            string
	ReferenceText string
	UserInput     []rune
	StartTime     *time.Time
	IsActive      bool
}

// NewSession creates a new typing session with the given reference text
func NewSession(referenceText string) *Session {
	return &Session{
		ID:            generateID(),
		ReferenceText: referenceText,
		UserInput:     make([]rune, 0, len(referenceText)),
		StartTime:     nil,
		IsActive:      true,
	}
}

// AddCharacter adds a character to the user input
// Starts the timer on the first character
func (s *Session) AddCharacter(char rune) {
	// Start timer on first character
	if s.StartTime == nil {
		now := time.Now()
		s.StartTime = &now
	}

	// Add character to input
	s.UserInput = append(s.UserInput, char)
}

// GetUserInput returns the current user input as a string
func (s *Session) GetUserInput() string {
	return string(s.UserInput)
}

// GetElapsedTime returns the elapsed time since session start
// Returns 0 if session hasn't started
func (s *Session) GetElapsedTime() time.Duration {
	if s.StartTime == nil {
		return 0
	}
	return time.Since(*s.StartTime)
}

// IsComplete checks if the user has typed all characters
func (s *Session) IsComplete() bool {
	return len(s.UserInput) >= len([]rune(s.ReferenceText))
}

// GetProgress returns the number of characters typed
func (s *Session) GetProgress() int {
	return len(s.UserInput)
}

// GetTotalCharacters returns the total number of characters to type
func (s *Session) GetTotalCharacters() int {
	return len([]rune(s.ReferenceText))
}

// generateID generates a simple session ID
func generateID() string {
	return time.Now().Format("20060102-150405")
}
