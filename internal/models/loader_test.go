package models

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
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

// --- LoadCommandsForLang Tests ---

// createTestDataDir creates a test data directory structure with commands.json
func createTestDataDir(t *testing.T, baseDir, lang, content string) {
	langDir := filepath.Join(baseDir, "data", lang)
	if err := os.MkdirAll(langDir, 0755); err != nil {
		t.Fatalf("Failed to create lang directory: %v", err)
	}
	filePath := filepath.Join(langDir, "commands.json")
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
}

func TestLoadCommandsForLang_LoadsCorrectLanguage(t *testing.T) {
	tmpDir := t.TempDir()

	// Create Japanese commands file
	jaJSON := `[{"name": "ls", "description": "ディレクトリの内容を表示", "usage": "ls", "options": [], "examples": [], "keywords": []}]`
	createTestDataDir(t, tmpDir, "ja", jaJSON)

	// Create English commands file
	enJSON := `[{"name": "ls", "description": "List directory contents", "usage": "ls", "options": [], "examples": [], "keywords": []}]`
	createTestDataDir(t, tmpDir, "en", enJSON)

	// Test loading Japanese
	commands, err := LoadCommandsForLang("ja", tmpDir)
	if err != nil {
		t.Fatalf("LoadCommandsForLang returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Description != "ディレクトリの内容を表示" {
		t.Errorf("Expected Japanese description, got '%s'", commands[0].Description)
	}
}

func TestLoadCommandsForLang_FallbackToEnglish(t *testing.T) {
	tmpDir := t.TempDir()

	// Only create English commands file (no Japanese)
	enJSON := `[{"name": "ls", "description": "List directory contents", "usage": "ls", "options": [], "examples": [], "keywords": []}]`
	createTestDataDir(t, tmpDir, "en", enJSON)

	// Test loading Japanese (should fallback to English)
	commands, err := LoadCommandsForLang("ja", tmpDir)
	if err != nil {
		t.Fatalf("LoadCommandsForLang returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Description != "List directory contents" {
		t.Errorf("Expected English description (fallback), got '%s'", commands[0].Description)
	}
}

func TestLoadCommandsForLang_ErrorWhenBothMissing(t *testing.T) {
	tmpDir := t.TempDir()

	// Don't create any files
	_, err := LoadCommandsForLang("ja", tmpDir)
	if err == nil {
		t.Error("Expected error when both language and fallback files are missing, got nil")
	}
}

func TestLoadCommandsForLang_LoadsEnglishDirectly(t *testing.T) {
	tmpDir := t.TempDir()

	// Create English commands file
	enJSON := `[{"name": "pwd", "description": "Print working directory", "usage": "pwd", "options": [], "examples": [], "keywords": []}]`
	createTestDataDir(t, tmpDir, "en", enJSON)

	// Test loading English directly
	commands, err := LoadCommandsForLang("en", tmpDir)
	if err != nil {
		t.Fatalf("LoadCommandsForLang returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Name != "pwd" {
		t.Errorf("Expected 'pwd', got '%s'", commands[0].Name)
	}
}

// --- LoadCommandsFromFS Tests ---

func TestLoadCommandsFromFS_LoadsCorrectLanguage(t *testing.T) {
	fsys := fstest.MapFS{
		"data/ja/commands.json": &fstest.MapFile{
			Data: []byte(`[{"name": "ls", "description": "ディレクトリの内容を表示", "usage": "ls", "options": [], "examples": [], "keywords": []}]`),
		},
		"data/en/commands.json": &fstest.MapFile{
			Data: []byte(`[{"name": "ls", "description": "List directory contents", "usage": "ls", "options": [], "examples": [], "keywords": []}]`),
		},
	}

	commands, err := LoadCommandsFromFS("ja", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Description != "ディレクトリの内容を表示" {
		t.Errorf("Expected Japanese description, got '%s'", commands[0].Description)
	}
}

func TestLoadCommandsFromFS_FallbackToEnglish(t *testing.T) {
	fsys := fstest.MapFS{
		"data/en/commands.json": &fstest.MapFile{
			Data: []byte(`[{"name": "ls", "description": "List directory contents", "usage": "ls", "options": [], "examples": [], "keywords": []}]`),
		},
	}

	// Request Japanese, but only English exists → should fallback
	commands, err := LoadCommandsFromFS("ja", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Description != "List directory contents" {
		t.Errorf("Expected English description (fallback), got '%s'", commands[0].Description)
	}
}

func TestLoadCommandsFromFS_ErrorWhenBothMissing(t *testing.T) {
	fsys := fstest.MapFS{}

	_, err := LoadCommandsFromFS("ja", fsys)
	if err == nil {
		t.Error("Expected error when both language and fallback files are missing, got nil")
	}
}

func TestLoadCommandsFromFS_LoadsEnglishDirectly(t *testing.T) {
	fsys := fstest.MapFS{
		"data/en/commands.json": &fstest.MapFile{
			Data: []byte(`[{"name": "pwd", "description": "Print working directory", "usage": "pwd", "options": [], "examples": [], "keywords": []}]`),
		},
	}

	commands, err := LoadCommandsFromFS("en", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) != 1 {
		t.Fatalf("Expected 1 command, got %d", len(commands))
	}

	if commands[0].Name != "pwd" {
		t.Errorf("Expected 'pwd', got '%s'", commands[0].Name)
	}
}

func TestLoadCommandsFromFS_InvalidJSON(t *testing.T) {
	fsys := fstest.MapFS{
		"data/en/commands.json": &fstest.MapFile{
			Data: []byte(`[{"name": "ls", "description": }]`),
		},
	}

	_, err := LoadCommandsFromFS("en", fsys)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}
