package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/issy20/lexi/internal/formatter"
	"github.com/issy20/lexi/internal/models"
	"github.com/issy20/lexi/internal/pager"
	"github.com/issy20/lexi/internal/search"
	"github.com/spf13/cobra"
)

// getBaseDir returns the base directory for data files.
// It first tries relative to the executable, then falls back to current directory.
func getBaseDir() string {
	// Try to find data directory relative to executable
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		dataDir := filepath.Join(execDir, "data")
		if _, err := os.Stat(dataDir); err == nil {
			return execDir
		}
	}

	// Fallback to current directory
	return "."
}

// findCommand searches for a command by name in the given slice.
// Returns the command and true if found, or an empty command and false if not.
func findCommand(commands []models.Command, name string) (models.Command, bool) {
	name = strings.ToLower(name)
	for _, cmd := range commands {
		if strings.ToLower(cmd.Name) == name {
			return cmd, true
		}
	}
	return models.Command{}, false
}

// findSimilarCommands finds similar command names using fuzzy matching.
// Returns up to 3 similar command names sorted by similarity.
func findSimilarCommands(commands []models.Command, name string) []string {
	// Collect all command names
	candidates := make([]string, len(commands))
	for i, cmd := range commands {
		candidates[i] = cmd.Name
	}

	// Use fuzzy search with threshold of 2
	similar := search.FindSimilar(strings.ToLower(name), toLowerSlice(candidates), 2)

	// Map back to original case and limit to 3 results
	result := make([]string, 0, 3)
	for _, s := range similar {
		// Find the original case version
		for _, cmd := range commands {
			if strings.ToLower(cmd.Name) == s {
				result = append(result, cmd.Name)
				break
			}
		}
		if len(result) >= 3 {
			break
		}
	}

	return result
}

// toLowerSlice converts a string slice to lowercase.
func toLowerSlice(s []string) []string {
	result := make([]string, len(s))
	for i, str := range s {
		result[i] = strings.ToLower(str)
	}
	return result
}

// explainCmd represents the explain command
var explainCmd = &cobra.Command{
	Use:   "explain <command_name>",
	Short: "Display detailed information about a Linux command",
	Long: `Display detailed information about a Linux command including its
description, usage, options, and examples.

Example:
  lexi explain ls
  lexi explain grep`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		commandName := args[0]
		lang := GetLanguage()

		// Load commands for the current language (with fallback to English)
		commands, err := models.LoadCommandsForLang(lang, getBaseDir())
		if err != nil {
			return fmt.Errorf("failed to load command database: %w", err)
		}

		// Find the requested command
		command, found := findCommand(commands, commandName)
		if !found {
			formatter.PrintError(fmt.Sprintf(formatter.T("error.not_found", lang)+": '%s'", commandName))

			// Try fuzzy search to suggest similar commands
			suggestions := findSimilarCommands(commands, commandName)
			if len(suggestions) > 0 {
				formatter.PrintSuggestionsL(suggestions, lang)
				formatter.PrintInfo(fmt.Sprintf(formatter.T("help.try_explain", lang), suggestions[0]))
			} else {
				formatter.PrintInfo(fmt.Sprintf(formatter.T("help.try_search", lang), commandName))
			}
			os.Exit(1)
		}

		// Format the command information with language-aware headers
		output := formatter.FormatCommandL(command, lang)

		// Display with pager if needed
		return pager.Display(output)
	},
}

func init() {
	rootCmd.AddCommand(explainCmd)
}
