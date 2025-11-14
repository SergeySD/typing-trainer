package ui

import (
	"testing"
)

func TestNewApp(t *testing.T) {
	app := NewApp()

	if app == nil {
		t.Fatal("NewApp() returned nil")
	}

	if app.tviewApp == nil {
		t.Error("tview application is nil")
	}

	if app.layout == nil {
		t.Error("layout is nil")
	}

	if app.referencePane == nil {
		t.Error("referencePane is nil")
	}

	if app.inputPane == nil {
		t.Error("inputPane is nil")
	}
}

func TestSetReferenceText(t *testing.T) {
	app := NewApp()
	testText := "Test reference text"

	app.SetReferenceText(testText)

	// Get the text from the pane
	actualText := app.referencePane.GetText(false)
	if actualText != testText {
		t.Errorf("Expected reference text %q, got %q", testText, actualText)
	}
}

func TestSetInputText(t *testing.T) {
	app := NewApp()
	testText := "Test input text"

	app.SetInputText(testText)

	// Get the text from the pane
	actualText := app.inputPane.GetText(false)
	if actualText != testText {
		t.Errorf("Expected input text %q, got %q", testText, actualText)
	}
}

func TestGetPanes(t *testing.T) {
	app := NewApp()

	refPane := app.GetReferencePane()
	if refPane == nil {
		t.Error("GetReferencePane() returned nil")
	}

	inputPane := app.GetInputPane()
	if inputPane == nil {
		t.Error("GetInputPane() returned nil")
	}
}
