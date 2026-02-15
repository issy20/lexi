package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/issy20/lexi/internal/models"
)

// TestGetConfigPath tests that GetConfigPath returns expected path format
func TestGetConfigPath(t *testing.T) {
	path := GetConfigPath()

	// Should end with lexi/config.json
	if !filepath.IsAbs(path) {
		t.Errorf("GetConfigPath should return absolute path, got: %s", path)
	}

	expectedSuffix := filepath.Join("lexi", "config.json")
	if !containsPath(path, expectedSuffix) {
		t.Errorf("GetConfigPath should contain '%s', got: %s", expectedSuffix, path)
	}
}

// containsPath checks if path contains the expected suffix
func containsPath(path, suffix string) bool {
	return len(path) > len(suffix) && path[len(path)-len(suffix):] == suffix
}

// TestLoadConfig_FileNotExists tests LoadConfig returns default when file doesn't exist
func TestLoadConfig_FileNotExists(t *testing.T) {
	// Use a temporary directory that doesn't have a config file
	tempDir := t.TempDir()
	originalPath := configPath
	configPath = filepath.Join(tempDir, "nonexistent", "config.json")
	defer func() { configPath = originalPath }()

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig should not error when file doesn't exist: %v", err)
	}

	if cfg.Language != "en" {
		t.Errorf("Default language should be 'en', got: %s", cfg.Language)
	}
}

// TestSaveConfig_CreatesDirectory tests SaveConfig creates parent directory
func TestSaveConfig_CreatesDirectory(t *testing.T) {
	tempDir := t.TempDir()
	testPath := filepath.Join(tempDir, "newdir", "config.json")

	originalPath := configPath
	configPath = testPath
	defer func() { configPath = originalPath }()

	cfg := &models.Config{Language: "ja"}
	err := SaveConfig(cfg)
	if err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	// Check directory was created
	dir := filepath.Dir(testPath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Error("SaveConfig should create config directory")
	}
}

// TestSaveConfig_WritesValidJSON tests SaveConfig writes valid JSON
func TestSaveConfig_WritesValidJSON(t *testing.T) {
	tempDir := t.TempDir()
	testPath := filepath.Join(tempDir, "config.json")

	originalPath := configPath
	configPath = testPath
	defer func() { configPath = originalPath }()

	cfg := &models.Config{Language: "ja"}
	err := SaveConfig(cfg)
	if err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	// Check file exists
	if _, err := os.Stat(testPath); os.IsNotExist(err) {
		t.Fatal("SaveConfig should create config file")
	}

	// Load and verify
	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed after SaveConfig: %v", err)
	}

	if loaded.Language != "ja" {
		t.Errorf("Loaded language should be 'ja', got: %s", loaded.Language)
	}
}

// TestRoundTrip tests save and load returns same values
func TestRoundTrip(t *testing.T) {
	tempDir := t.TempDir()
	testPath := filepath.Join(tempDir, "config.json")

	originalPath := configPath
	configPath = testPath
	defer func() { configPath = originalPath }()

	// Test with Japanese
	cfg := &models.Config{Language: "ja"}
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if loaded.Language != cfg.Language {
		t.Errorf("Round trip failed: saved %s, loaded %s", cfg.Language, loaded.Language)
	}

	// Test with English
	cfg.Language = "en"
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	loaded, err = LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if loaded.Language != cfg.Language {
		t.Errorf("Round trip failed: saved %s, loaded %s", cfg.Language, loaded.Language)
	}
}
