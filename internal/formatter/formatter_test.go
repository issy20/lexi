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

	// Verify ANSI codes are present (bold)
	if !strings.Contains(result, Bold) {
		t.Error("Result should contain ANSI bold codes")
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

func TestFormatCommand_ANSICodes(t *testing.T) {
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

	// Verify ANSI codes for command name (BoldCyan)
	if !strings.Contains(result, BoldCyan) {
		t.Error("Command name should be styled with BoldCyan")
	}

	// Verify ANSI codes for section headers (Bold + Cyan)
	if !strings.Contains(result, Bold+Cyan) {
		t.Error("Section headers should have Bold+Cyan styling")
	}

	// Verify Reset code is present
	if !strings.Contains(result, Reset) {
		t.Error("Result should contain ANSI Reset code")
	}

	// Verify option flags have Yellow styling
	if !strings.Contains(result, Yellow) {
		t.Error("Option flags should have Yellow styling")
	}

	// Verify example commands have BoldGreen styling
	if !strings.Contains(result, BoldGreen) {
		t.Error("Example commands should have BoldGreen styling")
	}

	// Verify example descriptions have Dim styling
	if !strings.Contains(result, Dim) {
		t.Error("Example descriptions should have Dim styling")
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

	// Verify description is indented (2 spaces)
	if !strings.Contains(result, "  Test indentation") {
		t.Error("Description should be indented with 2 spaces")
	}

	// Verify option flag is indented (2 spaces)
	if !strings.Contains(result, "  "+Yellow+"-f") {
		t.Error("Option flag should be indented with 2 spaces")
	}

	// Verify option description is indented (6 spaces)
	if !strings.Contains(result, "      First option") {
		t.Error("Option description should be indented with 6 spaces")
	}

	// Verify example command is indented (4 spaces + $)
	if !strings.Contains(result, "    "+BoldGreen+"$ indent -f") {
		t.Error("Example command should be indented with 4 spaces and start with $")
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
