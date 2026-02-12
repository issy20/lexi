package pager

import (
	"strings"
	"testing"
)

func TestGetTerminalHeight(t *testing.T) {
	// This test may fail in non-terminal environments (like CI)
	// but should work in normal development
	height, err := getTerminalHeight()
	if err != nil {
		t.Skipf("Could not get terminal height (probably not a TTY): %v", err)
	}

	if height <= 0 {
		t.Errorf("Expected positive terminal height, got %d", height)
	}
}

func TestDisplay_ShortContent(t *testing.T) {
	// Short content should not trigger pager
	// This test just verifies the function doesn't panic
	shortContent := "Hello, World!\n"
	err := Display(shortContent)
	if err != nil {
		t.Errorf("Display returned unexpected error: %v", err)
	}
}

func TestLineCount(t *testing.T) {
	// Test line counting logic
	tests := []struct {
		content  string
		expected int
	}{
		{"hello", 1},
		{"hello\nworld", 2},
		{"line1\nline2\nline3", 3},
		{"", 1},
		{"\n", 2},
		{"\n\n\n", 4},
	}

	for _, tt := range tests {
		lineCount := strings.Count(tt.content, "\n") + 1
		if lineCount != tt.expected {
			t.Errorf("For content %q, expected %d lines, got %d", tt.content, tt.expected, lineCount)
		}
	}
}
