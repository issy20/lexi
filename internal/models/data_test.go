package models

import (
	"os"
	"path/filepath"
	"testing"
)

// getDataFilePath returns the path to the commands.json data file.
// It searches from the test location up to the project root.
func getDataFilePath(t *testing.T) string {
	// Try multiple potential paths to find data/commands.json
	potentialPaths := []string{
		"../../data/commands.json",      // from internal/models/
		"data/commands.json",            // from project root
		"../data/commands.json",         // one level up
		"../../../data/commands.json",   // deeper nesting
	}

	for _, path := range potentialPaths {
		if _, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			return absPath
		}
	}

	t.Fatal("Could not find data/commands.json. Make sure the test is run from the project directory.")
	return ""
}

// TestDataFile_ValidJSON tests that commands.json is valid JSON
func TestDataFile_ValidJSON(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("commands.json is not valid JSON: %v", err)
	}

	if len(commands) == 0 {
		t.Error("commands.json should contain at least one command")
	}
}

// TestDataFile_RequiredFields tests that all commands have required fields
func TestDataFile_RequiredFields(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	for i, cmd := range commands {
		// Test name field
		if cmd.Name == "" {
			t.Errorf("Command at index %d: 'name' field is empty or missing", i)
		}

		// Test description field
		if cmd.Description == "" {
			t.Errorf("Command '%s' (index %d): 'description' field is empty or missing", cmd.Name, i)
		}

		// Test usage field
		if cmd.Usage == "" {
			t.Errorf("Command '%s' (index %d): 'usage' field is empty or missing", cmd.Name, i)
		}

		// Test examples field (must have at least one example)
		if len(cmd.Examples) == 0 {
			t.Errorf("Command '%s' (index %d): 'examples' field is empty or missing (must have at least 1 example)", cmd.Name, i)
		}

		// Test keywords field (must have at least one keyword)
		if len(cmd.Keywords) == 0 {
			t.Errorf("Command '%s' (index %d): 'keywords' field is empty or missing (must have at least 1 keyword)", cmd.Name, i)
		}
	}
}

// TestDataFile_ExamplesContent tests that examples have required content
func TestDataFile_ExamplesContent(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	for _, cmd := range commands {
		for j, example := range cmd.Examples {
			if example.Description == "" {
				t.Errorf("Command '%s', example %d: 'description' field is empty", cmd.Name, j)
			}
			if example.Command == "" {
				t.Errorf("Command '%s', example %d: 'command' field is empty", cmd.Name, j)
			}
		}
	}
}

// TestDataFile_OptionsContent tests that options have required content (if present)
func TestDataFile_OptionsContent(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	for _, cmd := range commands {
		for j, option := range cmd.Options {
			if option.Flag == "" {
				t.Errorf("Command '%s', option %d: 'flag' field is empty", cmd.Name, j)
			}
			if option.Description == "" {
				t.Errorf("Command '%s', option %d: 'description' field is empty", cmd.Name, j)
			}
		}
	}
}

// TestDataFile_KeywordsContent tests that keywords are not empty strings
func TestDataFile_KeywordsContent(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	for _, cmd := range commands {
		for j, keyword := range cmd.Keywords {
			if keyword == "" {
				t.Errorf("Command '%s', keyword %d: keyword is an empty string", cmd.Name, j)
			}
		}
	}
}

// TestDataFile_NoDuplicateNames tests that there are no duplicate command names
func TestDataFile_NoDuplicateNames(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	seen := make(map[string]bool)
	for _, cmd := range commands {
		if seen[cmd.Name] {
			t.Errorf("Duplicate command name found: '%s'", cmd.Name)
		}
		seen[cmd.Name] = true
	}
}

// TestDataFile_Summary provides a summary of the data file contents
func TestDataFile_Summary(t *testing.T) {
	dataPath := getDataFilePath(t)

	commands, err := LoadCommands(dataPath)
	if err != nil {
		t.Fatalf("Failed to load commands.json: %v", err)
	}

	totalOptions := 0
	totalExamples := 0
	totalKeywords := 0

	for _, cmd := range commands {
		totalOptions += len(cmd.Options)
		totalExamples += len(cmd.Examples)
		totalKeywords += len(cmd.Keywords)
	}

	t.Logf("Data file summary:")
	t.Logf("  Total commands: %d", len(commands))
	t.Logf("  Total options: %d (avg: %.1f per command)", totalOptions, float64(totalOptions)/float64(len(commands)))
	t.Logf("  Total examples: %d (avg: %.1f per command)", totalExamples, float64(totalExamples)/float64(len(commands)))
	t.Logf("  Total keywords: %d (avg: %.1f per command)", totalKeywords, float64(totalKeywords)/float64(len(commands)))
}

// --- Validation Logic Tests (to verify the validation works correctly) ---

// ValidateCommand checks if a command has all required fields.
// Returns a slice of error messages for missing/empty fields.
func ValidateCommand(cmd Command) []string {
	var errors []string

	if cmd.Name == "" {
		errors = append(errors, "name is empty")
	}
	if cmd.Description == "" {
		errors = append(errors, "description is empty")
	}
	if cmd.Usage == "" {
		errors = append(errors, "usage is empty")
	}
	if len(cmd.Examples) == 0 {
		errors = append(errors, "examples is empty")
	}
	if len(cmd.Keywords) == 0 {
		errors = append(errors, "keywords is empty")
	}

	return errors
}

// TestValidateCommand_ValidCommand tests that a valid command passes validation
func TestValidateCommand_ValidCommand(t *testing.T) {
	cmd := Command{
		Name:        "ls",
		Description: "List directory contents",
		Usage:       "ls [OPTION]... [FILE]...",
		Examples:    []Example{{Description: "List all", Command: "ls -la"}},
		Keywords:    []string{"list", "files"},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 0 {
		t.Errorf("Valid command should have no errors, got: %v", errors)
	}
}

// TestValidateCommand_MissingName tests detection of missing name
func TestValidateCommand_MissingName(t *testing.T) {
	cmd := Command{
		Name:        "",
		Description: "Test",
		Usage:       "test",
		Examples:    []Example{{Description: "Test", Command: "test"}},
		Keywords:    []string{"test"},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 1 || errors[0] != "name is empty" {
		t.Errorf("Expected 'name is empty' error, got: %v", errors)
	}
}

// TestValidateCommand_MissingDescription tests detection of missing description
func TestValidateCommand_MissingDescription(t *testing.T) {
	cmd := Command{
		Name:        "test",
		Description: "",
		Usage:       "test",
		Examples:    []Example{{Description: "Test", Command: "test"}},
		Keywords:    []string{"test"},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 1 || errors[0] != "description is empty" {
		t.Errorf("Expected 'description is empty' error, got: %v", errors)
	}
}

// TestValidateCommand_MissingUsage tests detection of missing usage
func TestValidateCommand_MissingUsage(t *testing.T) {
	cmd := Command{
		Name:        "test",
		Description: "Test command",
		Usage:       "",
		Examples:    []Example{{Description: "Test", Command: "test"}},
		Keywords:    []string{"test"},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 1 || errors[0] != "usage is empty" {
		t.Errorf("Expected 'usage is empty' error, got: %v", errors)
	}
}

// TestValidateCommand_MissingExamples tests detection of missing examples
func TestValidateCommand_MissingExamples(t *testing.T) {
	cmd := Command{
		Name:        "test",
		Description: "Test command",
		Usage:       "test",
		Examples:    []Example{},
		Keywords:    []string{"test"},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 1 || errors[0] != "examples is empty" {
		t.Errorf("Expected 'examples is empty' error, got: %v", errors)
	}
}

// TestValidateCommand_MissingKeywords tests detection of missing keywords
func TestValidateCommand_MissingKeywords(t *testing.T) {
	cmd := Command{
		Name:        "test",
		Description: "Test command",
		Usage:       "test",
		Examples:    []Example{{Description: "Test", Command: "test"}},
		Keywords:    []string{},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 1 || errors[0] != "keywords is empty" {
		t.Errorf("Expected 'keywords is empty' error, got: %v", errors)
	}
}

// TestValidateCommand_MultipleErrors tests detection of multiple missing fields
func TestValidateCommand_MultipleErrors(t *testing.T) {
	cmd := Command{
		Name:        "",
		Description: "",
		Usage:       "",
		Examples:    []Example{},
		Keywords:    []string{},
	}

	errors := ValidateCommand(cmd)
	if len(errors) != 5 {
		t.Errorf("Expected 5 errors for completely empty command, got %d: %v", len(errors), errors)
	}
}
