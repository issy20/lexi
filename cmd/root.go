package cmd

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/issy20/lexi/internal/config"
	"github.com/spf13/cobra"
)

var (
	// DataFS holds the embedded data filesystem, set by main before Execute.
	DataFS fs.FS
	// globalLang holds the language setting from --lang flag or config
	globalLang string
	// globalLangFlag is the raw flag value (empty if not set)
	globalLangFlag string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "lexi",
	Short: "lexi - A CLI tool for explaining Linux commands",
	Long: `lexi is a command-line tool that helps you understand Linux commands.

It provides detailed explanations of commands, their options, and usage examples.
Search for commands and learn how to use them effectively.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load config
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Use flag value if provided, otherwise use config value
		if globalLangFlag != "" {
			// Validate language
			if globalLangFlag != "en" && globalLangFlag != "ja" {
				return fmt.Errorf("invalid language '%s'. Supported languages: en, ja", globalLangFlag)
			}
			globalLang = globalLangFlag
		} else {
			globalLang = cfg.Language
		}

		return nil
	},
}

// GetLanguage returns the current language setting.
// It returns the flag value if set, otherwise the config value.
func GetLanguage() string {
	if globalLang == "" {
		return "en" // default
	}
	return globalLang
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Define persistent flag for language
	rootCmd.PersistentFlags().StringVar(&globalLangFlag, "lang", "", "Set language for this execution (en, ja)")
}
