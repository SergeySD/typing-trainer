package ui

import (
	"unicode"
)

// RTLHandler handles right-to-left text detection and processing
type RTLHandler struct{}

// NewRTLHandler creates a new RTL handler
func NewRTLHandler() *RTLHandler {
	return &RTLHandler{}
}

// IsRTL checks if text contains significant RTL characters
// Returns true if more than 30% of characters are RTL
func (h *RTLHandler) IsRTL(text string) bool {
	if len(text) == 0 {
		return false
	}

	rtlCount := 0
	totalCount := 0

	for _, r := range text {
		if !unicode.IsSpace(r) && !unicode.IsPunct(r) {
			totalCount++
			if h.isRTLChar(r) {
				rtlCount++
			}
		}
	}

	if totalCount == 0 {
		return false
	}

	// If more than 30% of characters are RTL, consider it RTL text
	return float64(rtlCount)/float64(totalCount) > 0.3
}

// isRTLChar checks if a character is from an RTL script
func (h *RTLHandler) isRTLChar(r rune) bool {
	// Arabic: U+0600 to U+06FF, U+0750 to U+077F, U+08A0 to U+08FF
	// Hebrew: U+0590 to U+05FF
	// Persian (uses Arabic script): same as Arabic

	return (r >= 0x0590 && r <= 0x05FF) || // Hebrew
		(r >= 0x0600 && r <= 0x06FF) || // Arabic
		(r >= 0x0750 && r <= 0x077F) || // Arabic Supplement
		(r >= 0x08A0 && r <= 0x08FF) // Arabic Extended-A
}

// PrepareRTLText prepares RTL text for display
// Reverses the character order for RTL text so it displays correctly
func (h *RTLHandler) PrepareRTLText(text string) string {
	if !h.IsRTL(text) {
		return text
	}

	// For RTL text, we need to reverse the string at the word level
	// This ensures proper visual order in the terminal
	words := []rune(text)

	// Reverse the entire string
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}

	// Add Right-to-Left Mark (RLM) at the beginning for terminal hint
	return "\u200F" + string(words)
}

// ReverseString reverses a string for RTL display
func (h *RTLHandler) ReverseString(text string) string {
	runes := []rune(text)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// GetTextDirection returns the text direction as a string
func (h *RTLHandler) GetTextDirection(text string) string {
	if h.IsRTL(text) {
		return "rtl"
	}
	return "ltr"
}
