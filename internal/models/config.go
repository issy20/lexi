package models

// Config represents the user configuration for lexi.
type Config struct {
	// Language specifies the language for command explanations.
	// Supported values: "en", "ja"
	// Default: "en"
	Language string `json:"language"`
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		Language: "en",
	}
}
