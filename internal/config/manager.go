package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/issy20/lexi/internal/models"
)

// configPath holds the path to the config file.
// It's a package variable to allow testing with different paths.
var configPath string

// init initializes the config path using os.UserConfigDir.
func init() {
	configPath = GetConfigPath()
}

// GetConfigPath returns the path to the config file.
// It always uses ~/.config/lexi/config.json for consistency across platforms.
func GetConfigPath() string {
	if configPath != "" {
		return configPath
	}

	home, err := os.UserHomeDir()
	if err != nil {
		// Fallback to current directory
		return filepath.Join(".config", "lexi", "config.json")
	}

	return filepath.Join(home, ".config", "lexi", "config.json")
}

// LoadConfig loads the configuration from the config file.
// If the file doesn't exist, it returns the default configuration.
func LoadConfig() (*models.Config, error) {
	path := configPath
	if path == "" {
		path = GetConfigPath()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return models.DefaultConfig(), nil
		}
		return nil, err
	}

	var cfg models.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// SaveConfig saves the configuration to the config file.
// It creates the config directory if it doesn't exist.
func SaveConfig(cfg *models.Config) error {
	path := configPath
	if path == "" {
		path = GetConfigPath()
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Marshal config to JSON with indentation
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(path, data, 0644)
}
