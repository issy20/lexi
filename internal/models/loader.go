package models

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// DefaultLanguage is the fallback language when the requested language file is not found.
const DefaultLanguage = "en"

// parseCommands parses JSON bytes into a slice of Command structs.
func parseCommands(data []byte) ([]Command, error) {
	var commands []Command
	if err := json.Unmarshal(data, &commands); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return commands, nil
}

// LoadCommands reads a JSON file from the given path and parses it into a slice of Command structs.
// Returns an error if the file cannot be read or if the JSON is invalid.
func LoadCommands(path string) ([]Command, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	commands, err := parseCommands(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", path, err)
	}

	return commands, nil
}

// LoadCommandsForLang loads commands from the appropriate language directory.
// It looks for data/<lang>/commands.json relative to the given baseDir.
// If the specified language file is not found, it falls back to English (en).
// Returns an error if both the requested language and fallback files are missing.
func LoadCommandsForLang(lang, baseDir string) ([]Command, error) {
	// Try the requested language first
	langPath := filepath.Join(baseDir, "data", lang, "commands.json")
	if _, err := os.Stat(langPath); err == nil {
		return LoadCommands(langPath)
	}

	// If not English, try fallback to English
	if lang != DefaultLanguage {
		fallbackPath := filepath.Join(baseDir, "data", DefaultLanguage, "commands.json")
		if _, err := os.Stat(fallbackPath); err == nil {
			return LoadCommands(fallbackPath)
		}
	}

	// Both paths failed
	return nil, fmt.Errorf("failed to find commands.json for language '%s' or fallback '%s' in %s",
		lang, DefaultLanguage, baseDir)
}

// LoadCommandsFromFS loads commands from an fs.FS (e.g., embed.FS).
// It looks for data/<lang>/commands.json in the given filesystem.
// If the specified language file is not found, it falls back to English (en).
// Returns an error if both the requested language and fallback files are missing.
func LoadCommandsFromFS(lang string, dataFS fs.FS) ([]Command, error) {
	// Try the requested language first
	// fs.FS always uses forward slashes
	langPath := "data/" + lang + "/commands.json"
	data, err := fs.ReadFile(dataFS, langPath)
	if err == nil {
		return parseCommands(data)
	}

	// If not English, try fallback to English
	if lang != DefaultLanguage {
		fallbackPath := "data/" + DefaultLanguage + "/commands.json"
		data, err := fs.ReadFile(dataFS, fallbackPath)
		if err == nil {
			return parseCommands(data)
		}
	}

	// Both paths failed
	return nil, fmt.Errorf("failed to find commands.json for language '%s' or fallback '%s' in embedded data",
		lang, DefaultLanguage)
}
