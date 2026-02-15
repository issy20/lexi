package cmd

import (
	"fmt"

	"github.com/issy20/lexi/internal/config"
	"github.com/spf13/cobra"
)

var (
	// setLangFlag is used specifically for setting language in config
	setLangFlag string
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Display or modify lexi configuration",
	Long: `Display or modify lexi configuration settings.

Currently supported settings:
  --set-lang    Set and save the language for command explanations (en, ja)

Examples:
  lexi config                  # Show current configuration
  lexi config --set-lang en    # Set language to English and save
  lexi config --set-lang ja    # Set language to Japanese and save

Note: Use 'lexi --lang <lang> <command>' to override language for a single execution.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check if --set-lang flag was provided
		if cmd.Flags().Changed("set-lang") {
			// Validate language
			if setLangFlag != "en" && setLangFlag != "ja" {
				return fmt.Errorf("invalid language '%s'. Supported languages: en, ja", setLangFlag)
			}

			// Load current config
			cfg, err := config.LoadConfig()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// Update language
			cfg.Language = setLangFlag

			// Save config
			if err := config.SaveConfig(cfg); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Printf("Language set to: %s\n", setLangFlag)
			fmt.Printf("Configuration saved to: %s\n", config.GetConfigPath())
			return nil
		}

		// Show current configuration
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		fmt.Println("Current configuration:")
		fmt.Printf("  Language: %s\n", cfg.Language)
		fmt.Printf("  Config file: %s\n", config.GetConfigPath())
		fmt.Println()
		fmt.Println("Use 'lexi config --set-lang <lang>' to change and save settings.")
		fmt.Println("Use 'lexi --lang <lang> <command>' to override for a single execution.")
		fmt.Println("Supported languages: en, ja")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	// Define flags - use --set-lang to avoid conflict with persistent --lang
	configCmd.Flags().StringVar(&setLangFlag, "set-lang", "", "Set and save language for command explanations (en, ja)")
}
