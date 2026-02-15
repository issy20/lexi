package models

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// supportedLanguages lists all supported language codes
var supportedLanguages = []string{"en", "ja"}

// getDataFilePath returns the path to the commands.json data file for a given language.
// It searches from the test location up to the project root.
func getDataFilePath(t *testing.T, lang string) string {
	// Try multiple potential paths to find data/{lang}/commands.json
	potentialPaths := []string{
		"../../data/" + lang + "/commands.json",    // from internal/models/
		"data/" + lang + "/commands.json",          // from project root
		"../" + "data/" + lang + "/commands.json",  // one level up
		"../../../data/" + lang + "/commands.json", // deeper nesting
	}

	for _, path := range potentialPaths {
		if _, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			return absPath
		}
	}

	t.Fatalf("Could not find data/%s/commands.json. Make sure the test is run from the project directory.", lang)
	return ""
}

// getAllDataFilePaths returns paths to all language data files
func getAllDataFilePaths(t *testing.T) map[string]string {
	paths := make(map[string]string)
	for _, lang := range supportedLanguages {
		paths[lang] = getDataFilePath(t, lang)
	}
	return paths
}

// --- Tests for English data file (backward compatibility) ---

// TestDataFile_ValidJSON tests that commands.json is valid JSON
func TestDataFile_ValidJSON(t *testing.T) {
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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
	dataPath := getDataFilePath(t, "en")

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

// --- Multi-language Data File Tests ---

// TestMultiLang_AllFilesExist tests that all language data files exist
func TestMultiLang_AllFilesExist(t *testing.T) {
	for _, lang := range supportedLanguages {
		t.Run(lang, func(t *testing.T) {
			path := getDataFilePath(t, lang)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				t.Errorf("Data file for language '%s' does not exist at: %s", lang, path)
			}
		})
	}
}

// TestMultiLang_ValidJSON tests that all language files contain valid JSON
func TestMultiLang_ValidJSON(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("commands.json for '%s' is not valid JSON: %v", lang, err)
			}

			if len(commands) == 0 {
				t.Errorf("commands.json for '%s' should contain at least one command", lang)
			}
		})
	}
}

// TestMultiLang_RequiredFields tests that all commands in all languages have required fields
func TestMultiLang_RequiredFields(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
			}

			for i, cmd := range commands {
				if cmd.Name == "" {
					t.Errorf("[%s] Command at index %d: 'name' field is empty", lang, i)
				}
				if cmd.Description == "" {
					t.Errorf("[%s] Command '%s': 'description' field is empty", lang, cmd.Name)
				}
				if cmd.Usage == "" {
					t.Errorf("[%s] Command '%s': 'usage' field is empty", lang, cmd.Name)
				}
				if len(cmd.Examples) == 0 {
					t.Errorf("[%s] Command '%s': 'examples' field is empty", lang, cmd.Name)
				}
				if len(cmd.Keywords) == 0 {
					t.Errorf("[%s] Command '%s': 'keywords' field is empty", lang, cmd.Name)
				}
			}
		})
	}
}

// TestMultiLang_ConsistentCommandNames tests that all language files have the same command names
func TestMultiLang_ConsistentCommandNames(t *testing.T) {
	paths := getAllDataFilePaths(t)

	// Load commands from all languages
	commandsByLang := make(map[string]map[string]bool)
	for lang, path := range paths {
		commands, err := LoadCommands(path)
		if err != nil {
			t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
		}

		commandsByLang[lang] = make(map[string]bool)
		for _, cmd := range commands {
			commandsByLang[lang][cmd.Name] = true
		}
	}

	// Use English as the reference
	enCommands := commandsByLang["en"]

	for lang, commands := range commandsByLang {
		if lang == "en" {
			continue
		}

		t.Run("en_vs_"+lang, func(t *testing.T) {
			// Check for commands in English but not in other language
			var missingInLang []string
			for cmd := range enCommands {
				if !commands[cmd] {
					missingInLang = append(missingInLang, cmd)
				}
			}
			if len(missingInLang) > 0 {
				sort.Strings(missingInLang)
				t.Errorf("Commands in 'en' but missing in '%s': %v", lang, missingInLang)
			}

			// Check for commands in other language but not in English
			var extraInLang []string
			for cmd := range commands {
				if !enCommands[cmd] {
					extraInLang = append(extraInLang, cmd)
				}
			}
			if len(extraInLang) > 0 {
				sort.Strings(extraInLang)
				t.Errorf("Commands in '%s' but missing in 'en': %v", lang, extraInLang)
			}
		})
	}
}

// TestMultiLang_ConsistentCommandCount tests that all language files have the same number of commands
func TestMultiLang_ConsistentCommandCount(t *testing.T) {
	paths := getAllDataFilePaths(t)

	counts := make(map[string]int)
	for lang, path := range paths {
		commands, err := LoadCommands(path)
		if err != nil {
			t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
		}
		counts[lang] = len(commands)
	}

	// All counts should be the same
	var referenceCount int
	var referenceLang string
	for lang, count := range counts {
		if referenceLang == "" {
			referenceLang = lang
			referenceCount = count
			continue
		}
		if count != referenceCount {
			t.Errorf("Command count mismatch: '%s' has %d commands, '%s' has %d commands",
				referenceLang, referenceCount, lang, count)
		}
	}

	t.Logf("All languages have %d commands", referenceCount)
}

// TestMultiLang_NoDuplicateNames tests that there are no duplicate command names in any language
func TestMultiLang_NoDuplicateNames(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
			}

			seen := make(map[string]bool)
			for _, cmd := range commands {
				if seen[cmd.Name] {
					t.Errorf("[%s] Duplicate command name found: '%s'", lang, cmd.Name)
				}
				seen[cmd.Name] = true
			}
		})
	}
}

// TestMultiLang_ExamplesContent tests that examples have required content in all languages
func TestMultiLang_ExamplesContent(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
			}

			for _, cmd := range commands {
				for j, example := range cmd.Examples {
					if example.Description == "" {
						t.Errorf("[%s] Command '%s', example %d: 'description' is empty", lang, cmd.Name, j)
					}
					if example.Command == "" {
						t.Errorf("[%s] Command '%s', example %d: 'command' is empty", lang, cmd.Name, j)
					}
				}
			}
		})
	}
}

// TestMultiLang_OptionsContent tests that options have required content in all languages
func TestMultiLang_OptionsContent(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
			}

			for _, cmd := range commands {
				for j, option := range cmd.Options {
					if option.Flag == "" {
						t.Errorf("[%s] Command '%s', option %d: 'flag' is empty", lang, cmd.Name, j)
					}
					if option.Description == "" {
						t.Errorf("[%s] Command '%s', option %d: 'description' is empty", lang, cmd.Name, j)
					}
				}
			}
		})
	}
}

// TestMultiLang_KeywordsContent tests that keywords are not empty in all languages
func TestMultiLang_KeywordsContent(t *testing.T) {
	paths := getAllDataFilePaths(t)

	for lang, path := range paths {
		t.Run(lang, func(t *testing.T) {
			commands, err := LoadCommands(path)
			if err != nil {
				t.Fatalf("Failed to load commands.json for '%s': %v", lang, err)
			}

			for _, cmd := range commands {
				for j, keyword := range cmd.Keywords {
					if keyword == "" {
						t.Errorf("[%s] Command '%s', keyword %d: keyword is empty", lang, cmd.Name, j)
					}
				}
			}
		})
	}
}

// TestMultiLang_Summary provides a summary of all data files
func TestMultiLang_Summary(t *testing.T) {
	paths := getAllDataFilePaths(t)

	t.Logf("Multi-language data summary:")
	for lang, path := range paths {
		commands, err := LoadCommands(path)
		if err != nil {
			t.Errorf("Failed to load commands.json for '%s': %v", lang, err)
			continue
		}

		totalOptions := 0
		totalExamples := 0
		totalKeywords := 0

		for _, cmd := range commands {
			totalOptions += len(cmd.Options)
			totalExamples += len(cmd.Examples)
			totalKeywords += len(cmd.Keywords)
		}

		t.Logf("  [%s] Commands: %d, Options: %d, Examples: %d, Keywords: %d",
			lang, len(commands), totalOptions, totalExamples, totalKeywords)
	}
}

// TestJapaneseData_HasEnglishKeywords tests that Japanese data contains English keywords for cross-language search
func TestJapaneseData_HasEnglishKeywords(t *testing.T) {
	jaPath := getDataFilePath(t, "ja")
	commands, err := LoadCommands(jaPath)
	if err != nil {
		t.Fatalf("Failed to load Japanese commands.json: %v", err)
	}

	// Check that at least some commands have both English and Japanese keywords
	commandsWithBothKeywords := 0
	for _, cmd := range commands {
		hasEnglish := false
		hasJapanese := false

		for _, keyword := range cmd.Keywords {
			// Check for ASCII (English) characters
			isEnglish := true
			for _, r := range keyword {
				if r > 127 {
					isEnglish = false
					break
				}
			}
			if isEnglish && len(keyword) > 0 {
				hasEnglish = true
			} else {
				hasJapanese = true
			}
		}

		if hasEnglish && hasJapanese {
			commandsWithBothKeywords++
		}
	}

	// At least 80% of commands should have both English and Japanese keywords
	minExpected := int(float64(len(commands)) * 0.8)
	if commandsWithBothKeywords < minExpected {
		t.Errorf("Expected at least %d commands to have both English and Japanese keywords, got %d",
			minExpected, commandsWithBothKeywords)
	}

	t.Logf("Commands with both English and Japanese keywords: %d/%d (%.1f%%)",
		commandsWithBothKeywords, len(commands), float64(commandsWithBothKeywords)/float64(len(commands))*100)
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

// --- LoadCommandsFromFS Integration Tests using real data files ---

// getProjectRootFS returns an fs.FS rooted at the project root directory.
func getProjectRootFS(t *testing.T) fs.FS {
	// From internal/models/, project root is ../../
	potentialRoots := []string{
		"../..",
		".",
		"..",
		"../../..",
	}

	for _, root := range potentialRoots {
		dataDir := filepath.Join(root, "data", "en", "commands.json")
		if _, err := os.Stat(dataDir); err == nil {
			absRoot, _ := filepath.Abs(root)
			return os.DirFS(absRoot)
		}
	}

	t.Fatal("Could not find project root with data/ directory")
	return os.DirFS(".")
}

// TestLoadCommandsFromFS_IntegrationEnglish tests loading real English data via fs.FS
func TestLoadCommandsFromFS_IntegrationEnglish(t *testing.T) {
	fsys := getProjectRootFS(t)

	commands, err := LoadCommandsFromFS("en", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) == 0 {
		t.Error("Expected at least one command from English data")
	}

	// Verify a well-known command exists
	found := false
	for _, cmd := range commands {
		if cmd.Name == "ls" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'ls' command in English data")
	}
}

// TestLoadCommandsFromFS_IntegrationJapanese tests loading real Japanese data via fs.FS
func TestLoadCommandsFromFS_IntegrationJapanese(t *testing.T) {
	fsys := getProjectRootFS(t)

	commands, err := LoadCommandsFromFS("ja", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) == 0 {
		t.Error("Expected at least one command from Japanese data")
	}

	// Verify a well-known command exists with Japanese description
	for _, cmd := range commands {
		if cmd.Name == "ls" {
			// Japanese description should contain non-ASCII characters
			hasJapanese := false
			for _, r := range cmd.Description {
				if r > 127 {
					hasJapanese = true
					break
				}
			}
			if !hasJapanese {
				t.Errorf("Expected Japanese description for 'ls', got '%s'", cmd.Description)
			}
			return
		}
	}
	t.Error("Expected to find 'ls' command in Japanese data")
}

// TestLoadCommandsFromFS_IntegrationFallback tests fallback with real data via fs.FS
func TestLoadCommandsFromFS_IntegrationFallback(t *testing.T) {
	fsys := getProjectRootFS(t)

	// Request a language that doesn't exist → should fallback to English
	commands, err := LoadCommandsFromFS("fr", fsys)
	if err != nil {
		t.Fatalf("LoadCommandsFromFS returned unexpected error: %v", err)
	}

	if len(commands) == 0 {
		t.Error("Expected English fallback data for unsupported language")
	}
}
