package formatter

import (
	"strings"

	"github.com/issy20/lexi/internal/models"
	"github.com/pterm/pterm"
)

// Legacy ANSI escape codes (kept for backward compatibility with tests)
const (
	Reset     = "\033[0m"
	Bold      = "\033[1m"
	Dim       = "\033[2m"
	Cyan      = "\033[36m"
	Green     = "\033[32m"
	Yellow    = "\033[33m"
	BoldCyan  = "\033[1;36m"
	BoldGreen = "\033[1;32m"
)

// FormatCommand formats a Command struct for terminal output with pterm styling.
// It applies bold headers, proper indentation, and highlights for examples.
// Uses English labels by default. Use FormatCommandL for language-aware output.
func FormatCommand(cmd models.Command) string {
	return FormatCommandL(cmd, "en")
}

// FormatCommandL formats a Command struct for terminal output with pterm styling
// in the specified language.
func FormatCommandL(cmd models.Command, lang string) string {
	var sb strings.Builder

	// Command name (bold cyan)
	sb.WriteString(PrimaryStyle.Sprint(cmd.Name) + "\n")
	sb.WriteString(SecondaryStyle.Sprint(strings.Repeat("─", len(cmd.Name)+4)) + "\n\n")

	// Description
	sb.WriteString(HeaderStyle.Sprint(T("header.description", lang)+":") + "\n")
	sb.WriteString("  " + cmd.Description + "\n\n")

	// Usage
	sb.WriteString(HeaderStyle.Sprint(T("header.usage", lang)+":") + "\n")
	sb.WriteString("  " + SuccessStyle.Sprint(cmd.Usage) + "\n\n")

	// Options (if any)
	if len(cmd.Options) > 0 {
		sb.WriteString(HeaderStyle.Sprint(T("header.options", lang)+":") + "\n")
		for _, opt := range cmd.Options {
			sb.WriteString("  " + InfoStyle.Sprint(opt.Flag) + "\n")
			sb.WriteString("      " + opt.Description + "\n")
		}
		sb.WriteString("\n")
	}

	// Examples (if any)
	if len(cmd.Examples) > 0 {
		sb.WriteString(HeaderStyle.Sprint(T("header.examples", lang)+":") + "\n")
		for _, ex := range cmd.Examples {
			sb.WriteString("  " + DimStyle.Sprint(ex.Description) + "\n")
			sb.WriteString("    " + SuccessStyle.Sprint("$ "+ex.Command) + "\n\n")
		}
	}

	return sb.String()
}

// FormatCommandPterm formats a Command struct using pterm components directly.
// This function prints directly to stdout with rich formatting.
func FormatCommandPterm(cmd models.Command) {
	// Command name header
	pterm.DefaultHeader.
		WithBackgroundStyle(pterm.NewStyle(pterm.BgCyan)).
		WithTextStyle(pterm.NewStyle(pterm.FgBlack, pterm.Bold)).
		Println(cmd.Name)

	pterm.Println()

	// Description section
	pterm.Println(HeaderStyle.Sprint("📖 Description"))
	pterm.Println("  " + cmd.Description)
	pterm.Println()

	// Usage section
	pterm.Println(HeaderStyle.Sprint("💻 Usage"))
	pterm.Println("  " + SuccessStyle.Sprint(cmd.Usage))
	pterm.Println()

	// Options section (if any)
	if len(cmd.Options) > 0 {
		pterm.Println(HeaderStyle.Sprint("⚙️  Options"))
		for _, opt := range cmd.Options {
			pterm.Printf("  %s\n", InfoStyle.Sprint(opt.Flag))
			pterm.Printf("      %s\n", opt.Description)
		}
		pterm.Println()
	}

	// Examples section (if any)
	if len(cmd.Examples) > 0 {
		pterm.Println(HeaderStyle.Sprint("📝 Examples"))
		for _, ex := range cmd.Examples {
			pterm.Printf("  %s\n", DimStyle.Sprint(ex.Description))
			pterm.Printf("    %s\n\n", SuccessStyle.Sprint("$ "+ex.Command))
		}
	}
}

// FormatSearchResults formats search results as a pterm table.
// Uses English labels by default. Use FormatSearchResultsL for language-aware output.
func FormatSearchResults(results []SearchResult) {
	FormatSearchResultsL(results, "en")
}

// FormatSearchResultsL formats search results as a pterm table in the specified language.
func FormatSearchResultsL(results []SearchResult, lang string) {
	if len(results) == 0 {
		PrintError(T("error.no_results", lang))
		return
	}

	pterm.Println()
	pterm.Printf("%s "+T("result.found_count", lang)+"\n\n", SuccessStyle.Sprint("✓"), len(results))

	// Build table data
	tableData := pterm.TableData{
		{T("table.command", lang), T("table.description", lang)},
	}

	for _, r := range results {
		// Truncate description if too long (use rune count for proper Unicode handling)
		desc := r.Command.Description
		runes := []rune(desc)
		if len(runes) > 50 {
			desc = string(runes[:47]) + "..."
		}
		tableData = append(tableData, []string{
			PrimaryStyle.Sprint(r.Command.Name),
			desc,
		})
	}

	pterm.DefaultTable.
		WithHasHeader().
		WithBoxed().
		WithData(tableData).
		Render()

	pterm.Println()
	pterm.Println(DimStyle.Sprint(T("help.tip_explain", lang)))
}

// SearchResult represents a search result for formatting purposes.
// This mirrors the search.SearchResult to avoid circular imports.
type SearchResult struct {
	Command models.Command
	Score   int
}
