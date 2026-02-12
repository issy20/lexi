package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/issy20/lexi/internal/formatter"
	"github.com/issy20/lexi/internal/models"
	"github.com/issy20/lexi/internal/pager"
	"github.com/spf13/cobra"
)

// dataFilePath returns the path to the commands.json data file.
// It looks for the file relative to the executable location.
func dataFilePath() string {
	// Try to find data file relative to executable
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		dataPath := filepath.Join(execDir, "data", "commands.json")
		if _, err := os.Stat(dataPath); err == nil {
			return dataPath
		}
	}

	// Fallback to current directory
	return "data/commands.json"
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

		// Load commands from data file
		commands, err := models.LoadCommands(dataFilePath())
		if err != nil {
			return fmt.Errorf("failed to load command database: %w", err)
		}

		// Find the requested command
		command, found := findCommand(commands, commandName)
		if !found {
			fmt.Fprintf(os.Stderr, "Error: Command '%s' was not found.\n", commandName)
			fmt.Fprintf(os.Stderr, "Try 'lexi search %s' to find related commands.\n", commandName)
			os.Exit(1)
		}

		// Format the command information
		output := formatter.FormatCommand(command)

		// Display with pager if needed
		return pager.Display(output)
	},
}

func init() {
	rootCmd.AddCommand(explainCmd)
}
