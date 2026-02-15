package cmd

import (
	"fmt"

	"github.com/issy20/lexi/internal/formatter"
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
		lang := GetLanguage()

		// Load commands for the current language (with fallback to English)
		commands, err := models.LoadCommandsForLang(lang, getBaseDir())
		if err != nil {
			return fmt.Errorf("failed to load command database: %w", err)
		}

		// Search for matching commands
		results := search.Search(commands, args)

		// Handle no results
		if len(results) == 0 {
			formatter.PrintError(fmt.Sprintf(formatter.T("error.no_results_for", lang), args))
			formatter.PrintInfo(formatter.T("help.try_different_keywords", lang))
			return nil
		}

		// Convert search results to formatter results
		formatterResults := make([]formatter.SearchResult, len(results))
		for i, r := range results {
			formatterResults[i] = formatter.SearchResult{
				Command: r.Command,
				Score:   r.Score,
			}
		}

		// Display results as a styled table with language-aware labels
		formatter.FormatSearchResultsL(formatterResults, lang)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
