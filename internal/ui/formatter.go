package ui

import (
	"fmt"
	"strings"
)

// Formatter handles text formatting with colors for the UI
type Formatter struct {
	rtlHandler *RTLHandler
}

// NewFormatter creates a new formatter
func NewFormatter() *Formatter {
	return &Formatter{
		rtlHandler: NewRTLHandler(),
	}
}

// FormatReferenceText formats the reference text with color coding (LTR)
// Shows typed portion with green (correct) or red (incorrect)
// Shows remaining text in default color
// Highlights current character position
func (f *Formatter) FormatReferenceText(referenceText string, userInput string, currentPos int) string {
	refRunes := []rune(referenceText)
	inputRunes := []rune(userInput)

	var builder strings.Builder

	for i, refChar := range refRunes {
		if i < len(inputRunes) {
			// Character has been typed
			if inputRunes[i] == refChar {
				// Correct - green
				builder.WriteString(fmt.Sprintf("[green]%c[white]", refChar))
			} else {
				// Incorrect - red
				builder.WriteString(fmt.Sprintf("[red]%c[white]", refChar))
			}
		} else if i == currentPos {
			// Current position - highlight with yellow color
			builder.WriteString(fmt.Sprintf("[yellow]%c[white]", refChar))
		} else {
			// Not yet typed - default white
			builder.WriteRune(refChar)
		}
	}

	return builder.String()
}

// FormatReferenceTextRTL formats the reference text for RTL display
// Compares in logical order, then reverses the formatted result
func (f *Formatter) FormatReferenceTextRTL(referenceText string, userInput string, currentPos int) string {
	refRunes := []rune(referenceText)
	inputRunes := []rune(userInput)

	// Build an array to store formatted characters
	formatted := make([]string, len(refRunes))

	for i, refChar := range refRunes {
		if i < len(inputRunes) {
			// Character has been typed
			if inputRunes[i] == refChar {
				// Correct - green
				formatted[i] = fmt.Sprintf("[green]%c[white]", refChar)
			} else {
				// Incorrect - red
				formatted[i] = fmt.Sprintf("[red]%c[white]", refChar)
			}
		} else if i == currentPos {
			// Current position - highlight with yellow color
			formatted[i] = fmt.Sprintf("[yellow]%c[white]", refChar)
		} else {
			// Not yet typed - default white
			formatted[i] = string(refChar)
		}
	}

	// Reverse the formatted array for RTL display
	var builder strings.Builder
	for i := len(formatted) - 1; i >= 0; i-- {
		builder.WriteString(formatted[i])
	}

	return builder.String()
}

// FormatInputText formats the user input with color coding (LTR)
// Shows correct characters in green and incorrect in red
func (f *Formatter) FormatInputText(referenceText string, userInput string) string {
	refRunes := []rune(referenceText)
	inputRunes := []rune(userInput)

	var builder strings.Builder

	for i, inputChar := range inputRunes {
		if i < len(refRunes) {
			if inputChar == refRunes[i] {
				// Correct - green
				builder.WriteString(fmt.Sprintf("[green]%c[white]", inputChar))
			} else {
				// Incorrect - red
				builder.WriteString(fmt.Sprintf("[red]%c[white]", inputChar))
			}
		} else {
			// Beyond reference text - show in red (excess)
			builder.WriteString(fmt.Sprintf("[red]%c[white]", inputChar))
		}
	}

	return builder.String()
}

// FormatInputTextRTL formats the user input for RTL display
// Compares in logical order, then reverses the formatted result
func (f *Formatter) FormatInputTextRTL(referenceText string, userInput string) string {
	refRunes := []rune(referenceText)
	inputRunes := []rune(userInput)

	// Build an array to store formatted characters
	formatted := make([]string, len(inputRunes))

	for i, inputChar := range inputRunes {
		if i < len(refRunes) {
			if inputChar == refRunes[i] {
				// Correct - green
				formatted[i] = fmt.Sprintf("[green]%c[white]", inputChar)
			} else {
				// Incorrect - red
				formatted[i] = fmt.Sprintf("[red]%c[white]", inputChar)
			}
		} else {
			// Beyond reference text - show in red (excess)
			formatted[i] = fmt.Sprintf("[red]%c[white]", inputChar)
		}
	}

	// Reverse the formatted array for RTL display
	var builder strings.Builder
	for i := len(formatted) - 1; i >= 0; i-- {
		builder.WriteString(formatted[i])
	}

	return builder.String()
}
