package cmd

import (
	"fmt"
	"os"

	"github.com/issy20/lexi/internal/models"
	"github.com/issy20/lexi/internal/search"
	"github.com/spf13/cobra"
)

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search <keywords>...",
	Short: "Search for commands by keywords",
	Long: `Search for Linux commands using keywords.
Multiple keywords are treated as AND search (all must match).
Results are sorted by relevance score.

Example:
  lexi search list files
  lexi search network`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load commands from data file
		commands, err := models.LoadCommands(dataFilePath())
		if err != nil {
			return fmt.Errorf("failed to load command database: %w", err)
		}

		// Search for matching commands
		results := search.Search(commands, args)

		// Handle no results
		if len(results) == 0 {
			fmt.Fprintf(os.Stderr, "No commands found matching: %v\n", args)
			fmt.Fprintf(os.Stderr, "Try different keywords or use 'lexi explain <command>' for specific commands.\n")
			return nil
		}

		// Display results in "Name: Description" format
		fmt.Printf("Found %d command(s):\n\n", len(results))
		for _, result := range results {
			fmt.Printf("  %s: %s\n", result.Command.Name, result.Command.Description)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
