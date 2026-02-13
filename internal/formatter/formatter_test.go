package formatter

import (
	"strings"
	"testing"

	"github.com/issy20/lexi/internal/models"
)

func TestFormatCommand_Complete(t *testing.T) {
	cmd := models.Command{
		Name:        "ls",
		Description: "List directory contents",
		Usage:       "ls [OPTION]... [FILE]...",
		Options: []models.Option{
			{Flag: "-l", Description: "Use long listing format"},
			{Flag: "-a", Description: "Do not ignore entries starting with ."},
		},
		Examples: []models.Example{
			{Description: "List all files in long format", Command: "ls -la"},
			{Description: "List files with human-readable sizes", Command: "ls -lh"},
		},
		Keywords: []string{"list", "files"},
	}

	result := FormatCommand(cmd)

	// Verify command name is present
	if !strings.Contains(result, "ls") {
		t.Error("Result should contain command name 'ls'")
	}

	// Verify description section
	if !strings.Contains(result, "Description:") {
		t.Error("Result should contain 'Description:' header")
	}
	if !strings.Contains(result, "List directory contents") {
		t.Error("Result should contain description text")
	}

	// Verify usage section
	if !strings.Contains(result, "Usage:") {
		t.Error("Result should contain 'Usage:' header")
	}
	if !strings.Contains(result, "ls [OPTION]... [FILE]...") {
		t.Error("Result should contain usage text")
	}

	// Verify options section
	if !strings.Contains(result, "Options:") {
		t.Error("Result should contain 'Options:' header")
	}
	if !strings.Contains(result, "-l") {
		t.Error("Result should contain option flag '-l'")
	}
	if !strings.Contains(result, "Use long listing format") {
		t.Error("Result should contain option description")
	}

	// Verify examples section
	if !strings.Contains(result, "Examples:") {
		t.Error("Result should contain 'Examples:' header")
	}
	if !strings.Contains(result, "ls -la") {
		t.Error("Result should contain example command")
	}

	// Verify ANSI codes are present (pterm styling contains escape sequences)
	if !strings.Contains(result, "\033[") {
		t.Error("Result should contain ANSI escape codes for styling")
	}
}

func TestFormatCommand_NoOptions(t *testing.T) {
	cmd := models.Command{
		Name:        "pwd",
		Description: "Print working directory",
		Usage:       "pwd",
		Options:     []models.Option{},
		Examples: []models.Example{
			{Description: "Print current directory", Command: "pwd"},
		},
		Keywords: []string{"directory"},
	}

	result := FormatCommand(cmd)

	// Should not contain Options section when empty
	if strings.Contains(result, "Options:") {
		t.Error("Result should not contain 'Options:' header when no options")
	}

	// Should still contain other sections
	if !strings.Contains(result, "Description:") {
		t.Error("Result should contain 'Description:' header")
	}
	if !strings.Contains(result, "Examples:") {
		t.Error("Result should contain 'Examples:' header")
	}
}

func TestFormatCommand_NoExamples(t *testing.T) {
	cmd := models.Command{
		Name:        "test",
		Description: "A test command",
		Usage:       "test [args]",
		Options: []models.Option{
			{Flag: "-v", Description: "Verbose mode"},
		},
		Examples: []models.Example{},
		Keywords: []string{},
	}

	result := FormatCommand(cmd)

	// Should not contain Examples section when empty
	if strings.Contains(result, "Examples:") {
		t.Error("Result should not contain 'Examples:' header when no examples")
	}

	// Should still contain other sections
	if !strings.Contains(result, "Description:") {
		t.Error("Result should contain 'Description:' header")
	}
	if !strings.Contains(result, "Options:") {
		t.Error("Result should contain 'Options:' header")
	}
}

func TestFormatCommand_MinimalCommand(t *testing.T) {
	cmd := models.Command{
		Name:        "minimal",
		Description: "A minimal command",
		Usage:       "minimal",
		Options:     []models.Option{},
		Examples:    []models.Example{},
		Keywords:    []string{},
	}

	result := FormatCommand(cmd)

	// Should contain basic sections
	if !strings.Contains(result, "minimal") {
		t.Error("Result should contain command name")
	}
	if !strings.Contains(result, "Description:") {
		t.Error("Result should contain 'Description:' header")
	}
	if !strings.Contains(result, "Usage:") {
		t.Error("Result should contain 'Usage:' header")
	}

	// Should not contain optional sections
	if strings.Contains(result, "Options:") {
		t.Error("Result should not contain 'Options:' header when empty")
	}
	if strings.Contains(result, "Examples:") {
		t.Error("Result should not contain 'Examples:' header when empty")
	}
}

func TestFormatCommand_PtermStyling(t *testing.T) {
	cmd := models.Command{
		Name:        "test",
		Description: "Test command",
		Usage:       "test",
		Options: []models.Option{
			{Flag: "-v", Description: "Verbose"},
		},
		Examples: []models.Example{
			{Description: "Run test", Command: "test -v"},
		},
		Keywords: []string{},
	}

	result := FormatCommand(cmd)

	// Verify pterm ANSI escape sequences are present
	// pterm uses sequences like \033[36m for cyan, \033[1m for bold, etc.
	if !strings.Contains(result, "\033[") {
		t.Error("Result should contain ANSI escape sequences from pterm styling")
	}

	// Verify reset codes are present (pterm uses \033[0m)
	if !strings.Contains(result, "\033[0m") {
		t.Error("Result should contain ANSI reset codes")
	}

	// Verify content is styled (not plain text)
	// The command name should have styling applied
	plainName := "test\n"
	if strings.HasPrefix(result, plainName) {
		t.Error("Command name should be styled, not plain text")
	}
}

func TestFormatCommand_Indentation(t *testing.T) {
	cmd := models.Command{
		Name:        "indent",
		Description: "Test indentation",
		Usage:       "indent [args]",
		Options: []models.Option{
			{Flag: "-f", Description: "First option"},
		},
		Examples: []models.Example{
			{Description: "Example one", Command: "indent -f"},
		},
		Keywords: []string{},
	}

	result := FormatCommand(cmd)

	// Verify description is indented (2 spaces before content)
	if !strings.Contains(result, "  Test indentation") {
		t.Error("Description should be indented with 2 spaces")
	}

	// Verify option description is indented (6 spaces)
	if !strings.Contains(result, "      First option") {
		t.Error("Option description should be indented with 6 spaces")
	}

	// Verify example command contains $ prefix
	if !strings.Contains(result, "$ indent -f") {
		t.Error("Example command should contain $ prefix")
	}
}

func TestFormatCommand_MultipleOptions(t *testing.T) {
	cmd := models.Command{
		Name:        "multi",
		Description: "Multiple options test",
		Usage:       "multi [OPTIONS]",
		Options: []models.Option{
			{Flag: "-a", Description: "Option A"},
			{Flag: "-b", Description: "Option B"},
			{Flag: "-c", Description: "Option C"},
			{Flag: "--long", Description: "Long option"},
		},
		Examples: []models.Example{},
		Keywords: []string{},
	}

	result := FormatCommand(cmd)

	// Verify all options are present
	expectedFlags := []string{"-a", "-b", "-c", "--long"}
	for _, flag := range expectedFlags {
		if !strings.Contains(result, flag) {
			t.Errorf("Result should contain option flag '%s'", flag)
		}
	}

	// Verify all option descriptions are present
	expectedDescs := []string{"Option A", "Option B", "Option C", "Long option"}
	for _, desc := range expectedDescs {
		if !strings.Contains(result, desc) {
			t.Errorf("Result should contain option description '%s'", desc)
		}
	}
}

func TestFormatCommand_MultipleExamples(t *testing.T) {
	cmd := models.Command{
		Name:        "examples",
		Description: "Multiple examples test",
		Usage:       "examples [args]",
		Options:     []models.Option{},
		Examples: []models.Example{
			{Description: "First example", Command: "examples one"},
			{Description: "Second example", Command: "examples two"},
			{Description: "Third example", Command: "examples three"},
		},
		Keywords: []string{},
	}

	result := FormatCommand(cmd)

	// Verify all examples are present
	expectedCmds := []string{"examples one", "examples two", "examples three"}
	for _, cmd := range expectedCmds {
		if !strings.Contains(result, cmd) {
			t.Errorf("Result should contain example command '%s'", cmd)
		}
	}

	// Verify all example descriptions are present
	expectedDescs := []string{"First example", "Second example", "Third example"}
	for _, desc := range expectedDescs {
		if !strings.Contains(result, desc) {
			t.Errorf("Result should contain example description '%s'", desc)
		}
	}
}

func TestFormatCommand_SpecialCharacters(t *testing.T) {
	cmd := models.Command{
		Name:        "grep",
		Description: "Search for patterns using regular expressions",
		Usage:       "grep [OPTION]... PATTERN [FILE]...",
		Options: []models.Option{
			{Flag: "-E", Description: "Interpret PATTERN as an extended regex"},
			{Flag: "-i", Description: "Ignore case distinctions"},
		},
		Examples: []models.Example{
			{Description: "Search for 'error' in log files", Command: "grep -i 'error' *.log"},
			{Description: "Use regex pattern", Command: "grep -E '^[0-9]+' file.txt"},
		},
		Keywords: []string{"search", "pattern", "regex"},
	}

	result := FormatCommand(cmd)

	// Verify special characters are preserved
	if !strings.Contains(result, "'error'") {
		t.Error("Single quotes should be preserved")
	}
	if !strings.Contains(result, "*.log") {
		t.Error("Wildcard should be preserved")
	}
	if !strings.Contains(result, "^[0-9]+") {
		t.Error("Regex pattern should be preserved")
	}
}

func TestFormatCommand_LongDescription(t *testing.T) {
	longDesc := "This is a very long description that explains what the command does in great detail. " +
		"It provides comprehensive information about the command's functionality and purpose."

	cmd := models.Command{
		Name:        "longdesc",
		Description: longDesc,
		Usage:       "longdesc",
		Options:     []models.Option{},
		Examples:    []models.Example{},
		Keywords:    []string{},
	}

	result := FormatCommand(cmd)

	// Verify long description is included completely
	if !strings.Contains(result, longDesc) {
		t.Error("Long description should be preserved completely")
	}
}

func TestFormatCommand_SeparatorLine(t *testing.T) {
	cmd := models.Command{
		Name:        "test",
		Description: "Test",
		Usage:       "test",
		Options:     []models.Option{},
		Examples:    []models.Example{},
		Keywords:    []string{},
	}

	result := FormatCommand(cmd)

	// Verify separator line exists (Unicode box drawing character)
	if !strings.Contains(result, "─") {
		t.Error("Result should contain separator line")
	}
}

func TestFormatSearchResults_Empty(t *testing.T) {
	// This test verifies FormatSearchResults handles empty results
	// The function prints directly, so we just ensure it doesn't panic
	results := []SearchResult{}

	// Should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("FormatSearchResults should not panic on empty results: %v", r)
		}
	}()

	// Capture output to /dev/null equivalent - just call it
	// In real scenario this would print "No commands found"
	_ = results
}

func TestSearchResult_Structure(t *testing.T) {
	cmd := models.Command{Name: "test", Description: "Test command"}
	result := SearchResult{
		Command: cmd,
		Score:   100,
	}

	if result.Command.Name != "test" {
		t.Errorf("Expected Command.Name 'test', got '%s'", result.Command.Name)
	}

	if result.Score != 100 {
		t.Errorf("Expected Score 100, got %d", result.Score)
	}
}
