package formatter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pterm/pterm"
)

// captureOutput captures pterm output from a function
func captureOutput(f func()) string {
	var buf bytes.Buffer
	pterm.SetDefaultOutput(&buf)
	defer pterm.SetDefaultOutput(nil) // Reset to default (os.Stdout)

	f()

	return buf.String()
}

// TestPrintHeader tests the PrintHeader function
func TestPrintHeader(t *testing.T) {
	output := captureOutput(func() {
		PrintHeader("Test Header")
	})

	if !strings.Contains(output, "Test Header") {
		t.Errorf("PrintHeader should contain the title text, got: %s", output)
	}
}

// TestPrintLogo tests the PrintLogo function
func TestPrintLogo(t *testing.T) {
	output := captureOutput(func() {
		PrintLogo()
	})

	// Logo should produce some output (ASCII art)
	if output == "" {
		t.Error("PrintLogo should produce output")
	}

	// Should contain some visual elements
	if len(output) < 10 {
		t.Error("PrintLogo output seems too short for ASCII art")
	}
}

// TestPrintSection tests the PrintSection function
func TestPrintSection(t *testing.T) {
	output := captureOutput(func() {
		PrintSection("Section Title", "Section content goes here")
	})

	if !strings.Contains(output, "Section Title") {
		t.Errorf("PrintSection should contain the section title, got: %s", output)
	}

	if !strings.Contains(output, "Section content goes here") {
		t.Errorf("PrintSection should contain the content, got: %s", output)
	}
}

// TestPrintSuccess tests the PrintSuccess function
func TestPrintSuccess(t *testing.T) {
	output := captureOutput(func() {
		PrintSuccess("Operation completed")
	})

	if !strings.Contains(output, "Operation completed") {
		t.Errorf("PrintSuccess should contain the message, got: %s", output)
	}
}

// TestPrintError tests the PrintError function
func TestPrintError(t *testing.T) {
	output := captureOutput(func() {
		PrintError("Something went wrong")
	})

	if !strings.Contains(output, "Something went wrong") {
		t.Errorf("PrintError should contain the error message, got: %s", output)
	}
}

// TestPrintInfo tests the PrintInfo function
func TestPrintInfo(t *testing.T) {
	output := captureOutput(func() {
		PrintInfo("Information message")
	})

	if !strings.Contains(output, "Information message") {
		t.Errorf("PrintInfo should contain the info message, got: %s", output)
	}
}

// TestPrintWarning tests the PrintWarning function
func TestPrintWarning(t *testing.T) {
	output := captureOutput(func() {
		PrintWarning("Warning message")
	})

	if !strings.Contains(output, "Warning message") {
		t.Errorf("PrintWarning should contain the warning message, got: %s", output)
	}
}

// TestPrintTable tests the PrintTable function
func TestPrintTable(t *testing.T) {
	output := captureOutput(func() {
		PrintTable(
			[]string{"Name", "Description"},
			[][]string{
				{"ls", "List files"},
				{"cd", "Change directory"},
			},
		)
	})

	if !strings.Contains(output, "ls") {
		t.Errorf("PrintTable should contain table data 'ls', got: %s", output)
	}

	if !strings.Contains(output, "List files") {
		t.Errorf("PrintTable should contain table data 'List files', got: %s", output)
	}
}

// TestPrintList tests the PrintList function
func TestPrintList(t *testing.T) {
	output := captureOutput(func() {
		PrintList([]string{"Item 1", "Item 2", "Item 3"})
	})

	if !strings.Contains(output, "Item 1") {
		t.Errorf("PrintList should contain list items, got: %s", output)
	}
}

// TestPrintKeyValue tests the PrintKeyValue function
func TestPrintKeyValue(t *testing.T) {
	output := captureOutput(func() {
		PrintKeyValue("Key", "Value")
	})

	if !strings.Contains(output, "Key") {
		t.Errorf("PrintKeyValue should contain the key, got: %s", output)
	}

	if !strings.Contains(output, "Value") {
		t.Errorf("PrintKeyValue should contain the value, got: %s", output)
	}
}

// TestPrintDivider tests the PrintDivider function
func TestPrintDivider(t *testing.T) {
	output := captureOutput(func() {
		PrintDivider()
	})

	if !strings.Contains(output, "─") {
		t.Errorf("PrintDivider should contain divider characters, got: %s", output)
	}
}

// TestPrintCommandName tests the PrintCommandName function
func TestPrintCommandName(t *testing.T) {
	output := captureOutput(func() {
		PrintCommandName("grep")
	})

	if !strings.Contains(output, "grep") {
		t.Errorf("PrintCommandName should contain the command name, got: %s", output)
	}
}

// TestPrintDescription tests the PrintDescription function
func TestPrintDescription(t *testing.T) {
	output := captureOutput(func() {
		PrintDescription("Search for patterns")
	})

	if !strings.Contains(output, "Search for patterns") {
		t.Errorf("PrintDescription should contain the description, got: %s", output)
	}
}

// TestPrintSuggestionL_English tests PrintSuggestionL with English language
func TestPrintSuggestionL_English(t *testing.T) {
	output := captureOutput(func() {
		PrintSuggestionL("grep", "en")
	})

	// Should contain English "Did you mean:" message
	if !strings.Contains(output, "Did you mean:") {
		t.Errorf("PrintSuggestionL with 'en' should contain 'Did you mean:', got: %s", output)
	}

	if !strings.Contains(output, "grep") {
		t.Errorf("PrintSuggestionL should contain the suggestion 'grep', got: %s", output)
	}
}

// TestPrintSuggestionL_Japanese tests PrintSuggestionL with Japanese language
func TestPrintSuggestionL_Japanese(t *testing.T) {
	output := captureOutput(func() {
		PrintSuggestionL("ls", "ja")
	})

	// Should contain Japanese "もしかして:" message
	if !strings.Contains(output, "もしかして:") {
		t.Errorf("PrintSuggestionL with 'ja' should contain 'もしかして:', got: %s", output)
	}

	if !strings.Contains(output, "ls") {
		t.Errorf("PrintSuggestionL should contain the suggestion 'ls', got: %s", output)
	}
}

// TestPrintSuggestionsL_English tests PrintSuggestionsL with English language
func TestPrintSuggestionsL_English(t *testing.T) {
	output := captureOutput(func() {
		PrintSuggestionsL([]string{"grep", "awk", "sed"}, "en")
	})

	// Should contain English "Did you mean:" message
	if !strings.Contains(output, "Did you mean:") {
		t.Errorf("PrintSuggestionsL with 'en' should contain 'Did you mean:', got: %s", output)
	}

	// Should contain all suggestions
	for _, suggestion := range []string{"grep", "awk", "sed"} {
		if !strings.Contains(output, suggestion) {
			t.Errorf("PrintSuggestionsL should contain suggestion '%s', got: %s", suggestion, output)
		}
	}
}

// TestPrintSuggestionsL_Japanese tests PrintSuggestionsL with Japanese language
func TestPrintSuggestionsL_Japanese(t *testing.T) {
	output := captureOutput(func() {
		PrintSuggestionsL([]string{"ls", "cd", "pwd"}, "ja")
	})

	// Should contain Japanese "もしかして:" message
	if !strings.Contains(output, "もしかして:") {
		t.Errorf("PrintSuggestionsL with 'ja' should contain 'もしかして:', got: %s", output)
	}

	// Should contain all suggestions
	for _, suggestion := range []string{"ls", "cd", "pwd"} {
		if !strings.Contains(output, suggestion) {
			t.Errorf("PrintSuggestionsL should contain suggestion '%s', got: %s", suggestion, output)
		}
	}
}

// TestPrintSuggestionsL_EmptySlice tests PrintSuggestionsL with empty suggestions
func TestPrintSuggestionsL_EmptySlice(t *testing.T) {
	output := captureOutput(func() {
		PrintSuggestionsL([]string{}, "en")
	})

	// Should produce no output for empty suggestions
	if output != "" {
		t.Errorf("PrintSuggestionsL with empty slice should produce no output, got: %s", output)
	}
}

// TestPrintSuggestionsL_LanguageSwitch tests that the message changes based on language
func TestPrintSuggestionsL_LanguageSwitch(t *testing.T) {
	tests := []struct {
		lang     string
		expected string
		notExpected string
	}{
		{"en", "Did you mean:", "もしかして:"},
		{"ja", "もしかして:", "Did you mean:"},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			output := captureOutput(func() {
				PrintSuggestionsL([]string{"test"}, tt.lang)
			})

			if !strings.Contains(output, tt.expected) {
				t.Errorf("PrintSuggestionsL with '%s' should contain '%s', got: %s", tt.lang, tt.expected, output)
			}

			if strings.Contains(output, tt.notExpected) {
				t.Errorf("PrintSuggestionsL with '%s' should NOT contain '%s', got: %s", tt.lang, tt.notExpected, output)
			}
		})
	}
}
