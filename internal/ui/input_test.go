package ui

import (
	"testing"
	"time"
)

func TestStartSession(t *testing.T) {
	app := NewApp()
	refText := "test text"

	app.StartSession(refText)

	if app.session == nil {
		t.Fatal("Session was not created")
	}

	if app.session.ReferenceText != refText {
		t.Errorf("Expected reference text %q, got %q", refText, app.session.ReferenceText)
	}

	if !app.session.IsActive {
		t.Error("Session should be active")
	}
}

func TestHandleCharacterInput(t *testing.T) {
	app := NewApp()
	refText := "test"
	app.StartSession(refText)

	// Simulate typing characters
	app.handleCharacterInput('t')
	app.handleCharacterInput('e')
	app.handleCharacterInput('s')

	// Check session state
	if app.session.GetProgress() != 3 {
		t.Errorf("Expected progress 3, got %d", app.session.GetProgress())
	}

	expected := "tes"
	actual := app.session.GetUserInput()
	if actual != expected {
		t.Errorf("Expected input %q, got %q", expected, actual)
	}

	// Verify timer started
	if app.session.StartTime == nil {
		t.Error("Timer should have started after first character")
	}
}

func TestSessionCompletion(t *testing.T) {
	app := NewApp()
	refText := "hi"
	app.StartSession(refText)

	// Type first character
	app.handleCharacterInput('h')
	if !app.session.IsActive {
		t.Error("Session should still be active after 1 character")
	}

	// Type second character (complete)
	app.handleCharacterInput('i')
	if app.session.IsActive {
		t.Error("Session should be inactive after completion")
	}

	if !app.session.IsComplete() {
		t.Error("Session should be marked as complete")
	}
}

func TestSpecialCharactersHandling(t *testing.T) {
	app := NewApp()
	refText := "a b,c."
	app.StartSession(refText)

	// Type with special characters
	app.handleCharacterInput('a')
	app.handleCharacterInput(' ')
	app.handleCharacterInput('b')
	app.handleCharacterInput(',')
	app.handleCharacterInput('c')
	app.handleCharacterInput('.')

	expected := "a b,c."
	actual := app.session.GetUserInput()
	if actual != expected {
		t.Errorf("Expected %q, got %q", expected, actual)
	}
}

func TestTimerStartsOnFirstKeystroke(t *testing.T) {
	app := NewApp()
	refText := "test"
	app.StartSession(refText)

	// Timer should not be started yet
	if app.session.StartTime != nil {
		t.Error("Timer should not be started before first keystroke")
	}

	// Type first character
	app.handleCharacterInput('t')

	// Timer should now be started
	if app.session.StartTime == nil {
		t.Fatal("Timer should be started after first keystroke")
	}

	startTime := *app.session.StartTime

	// Small delay
	time.Sleep(5 * time.Millisecond)

	// Type another character
	app.handleCharacterInput('e')

	// Timer should not have changed
	if *app.session.StartTime != startTime {
		t.Error("Timer should not restart on subsequent keystrokes")
	}

	// Elapsed time should be positive
	elapsed := app.session.GetElapsedTime()
	if elapsed < 5*time.Millisecond {
		t.Errorf("Expected at least 5ms elapsed, got %v", elapsed)
	}
}

func TestInactiveSessionIgnoresInput(t *testing.T) {
	app := NewApp()
	refText := "ab"
	app.StartSession(refText)

	// Complete the session
	app.handleCharacterInput('a')
	app.handleCharacterInput('b')

	initialProgress := app.session.GetProgress()

	// Try to type more (should be ignored)
	app.handleCharacterInput('c')
	app.handleCharacterInput('d')

	// Progress should not change
	if app.session.GetProgress() != initialProgress {
		t.Error("Inactive session should not accept more input")
	}
}
