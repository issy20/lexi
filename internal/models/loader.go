package models

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadCommands reads a JSON file from the given path and parses it into a slice of Command structs.
// Returns an error if the file cannot be read or if the JSON is invalid.
func LoadCommands(path string) ([]Command, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	var commands []Command
	if err := json.Unmarshal(data, &commands); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", path, err)
	}

	return commands, nil
}
