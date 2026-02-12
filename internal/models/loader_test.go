package models

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCommands_ValidJSON(t *testing.T) {
	// Create a temporary directory for test files
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "commands.json")

	// Create a valid JSON file
	validJSON := `[
		{
			"name": "ls",
			"description": "List directory contents",
			"usage": "ls [OPTION]... [FILE]...",
			"options": [
				{"flag": "-l", "description": "Use long listing format"}
			],
			"examples": [
				{"description": "List all files", "command": "ls -la"}
			],
			"keywords": ["list", "files", "directory"]
		}
	]`

	if err := os.WriteFile(testFile, []byte(validJSON), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test LoadCommands
	commands, err := LoadCommands(testFile)
	if err != nil {
		t.Fatalf("LoadCommands returned unexpected error: %v", err)
	}

	// Verify the result
	if len(commands) != 1 {
		t.Errorf("Expected 1 command, got %d", len(commands))
	}

	cmd := commands[0]
	if cmd.Name != "ls" {
		t.Errorf("Expected command name 'ls', got '%s'", cmd.Name)
	}
	if cmd.Description != "List directory contents" {
		t.Errorf("Expected description 'List directory contents', got '%s'", cmd.Description)
	}
	if len(cmd.Options) != 1 {
		t.Errorf("Expected 1 option, got %d", len(cmd.Options))
	}
	if len(cmd.Examples) != 1 {
		t.Errorf("Expected 1 example, got %d", len(cmd.Examples))
	}
	if len(cmd.Keywords) != 3 {
		t.Errorf("Expected 3 keywords, got %d", len(cmd.Keywords))
	}
}

func TestLoadCommands_FileNotFound(t *testing.T) {
	_, err := LoadCommands("/nonexistent/path/commands.json")
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

func TestLoadCommands_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "invalid.json")

	// Create an invalid JSON file
	invalidJSON := `[{"name": "ls", "description": }]`

	if err := os.WriteFile(testFile, []byte(invalidJSON), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := LoadCommands(testFile)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestLoadCommands_EmptyArray(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "empty.json")

	// Create an empty array JSON file
	emptyJSON := `[]`

	if err := os.WriteFile(testFile, []byte(emptyJSON), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	commands, err := LoadCommands(testFile)
	if err != nil {
		t.Fatalf("LoadCommands returned unexpected error: %v", err)
	}

	if len(commands) != 0 {
		t.Errorf("Expected 0 commands, got %d", len(commands))
	}
}

func TestLoadCommands_MultipleCommands(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "multiple.json")

	// Create a JSON file with multiple commands
	multipleJSON := `[
		{"name": "ls", "description": "List files", "usage": "ls", "options": [], "examples": [], "keywords": []},
		{"name": "cd", "description": "Change directory", "usage": "cd", "options": [], "examples": [], "keywords": []},
		{"name": "pwd", "description": "Print working directory", "usage": "pwd", "options": [], "examples": [], "keywords": []}
	]`

	if err := os.WriteFile(testFile, []byte(multipleJSON), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	commands, err := LoadCommands(testFile)
	if err != nil {
		t.Fatalf("LoadCommands returned unexpected error: %v", err)
	}

	if len(commands) != 3 {
		t.Errorf("Expected 3 commands, got %d", len(commands))
	}

	expectedNames := []string{"ls", "cd", "pwd"}
	for i, name := range expectedNames {
		if commands[i].Name != name {
			t.Errorf("Expected command[%d].Name = '%s', got '%s'", i, name, commands[i].Name)
		}
	}
}
