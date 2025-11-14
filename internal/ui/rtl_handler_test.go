package ui

import (
	"testing"
)

func TestNewRTLHandler(t *testing.T) {
	handler := NewRTLHandler()
	if handler == nil {
		t.Fatal("NewRTLHandler() returned nil")
	}
}

func TestIsRTL(t *testing.T) {
	handler := NewRTLHandler()

	tests := []struct {
		name string
		text string
		want bool
	}{
		{
			name: "empty string",
			text: "",
			want: false,
		},
		{
			name: "english text",
			text: "Hello World",
			want: false,
		},
		{
			name: "arabic text",
			text: "مرحبا بك",
			want: true,
		},
		{
			name: "hebrew text",
			text: "שלום",
			want: true,
		},
		{
			name: "mixed with mostly english",
			text: "Hello World Testing مرحبا",
			want: false,
		},
		{
			name: "mixed with mostly arabic",
			text: "مرحبا بك في Hello",
			want: true,
		},
		{
			name: "persian text",
			text: "سلام دنیا",
			want: true,
		},
		{
			name: "only spaces",
			text: "     ",
			want: false,
		},
		{
			name: "numbers only",
			text: "12345",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.IsRTL(tt.text)
			if got != tt.want {
				t.Errorf("IsRTL(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestIsRTLChar(t *testing.T) {
	handler := NewRTLHandler()

	tests := []struct {
		name string
		char rune
		want bool
	}{
		{"english a", 'a', false},
		{"english Z", 'Z', false},
		{"space", ' ', false},
		{"arabic alef", 'ا', true},    // U+0627
		{"hebrew alef", 'א', true},    // U+05D0
		{"arabic noon", 'ن', true},    // U+0646
		{"digit 5", '5', false},
		{"punctuation !", '!', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.isRTLChar(tt.char)
			if got != tt.want {
				t.Errorf("isRTLChar(%q) = %v, want %v", tt.char, got, tt.want)
			}
		})
	}
}

func TestGetTextDirection(t *testing.T) {
	handler := NewRTLHandler()

	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "english text",
			text: "Hello World",
			want: "ltr",
		},
		{
			name: "arabic text",
			text: "مرحبا بك",
			want: "rtl",
		},
		{
			name: "hebrew text",
			text: "שלום עולם",
			want: "rtl",
		},
		{
			name: "empty string",
			text: "",
			want: "ltr",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.GetTextDirection(tt.text)
			if got != tt.want {
				t.Errorf("GetTextDirection(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestPrepareRTLText(t *testing.T) {
	handler := NewRTLHandler()

	tests := []struct {
		name        string
		text        string
		shouldHaveRLM bool
	}{
		{
			name:        "english text",
			text:        "Hello World",
			shouldHaveRLM: false,
		},
		{
			name:        "arabic text",
			text:        "مرحبا",
			shouldHaveRLM: true,
		},
		{
			name:        "hebrew text",
			text:        "שלום",
			shouldHaveRLM: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.PrepareRTLText(tt.text)

			// Check if RLM (U+200F) is present
			runes := []rune(result)
			hasRLM := len(runes) > 0 && runes[0] == '\u200F'

			if hasRLM != tt.shouldHaveRLM {
				t.Errorf("PrepareRTLText(%q) RLM presence = %v, want %v", tt.text, hasRLM, tt.shouldHaveRLM)
			}
		})
	}
}
