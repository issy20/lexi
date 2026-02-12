package formatter

import (
	"fmt"
	"strings"

	"github.com/issy20/lexi/internal/models"
)

// ANSI escape codes for terminal styling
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

// FormatCommand formats a Command struct for terminal output with styling.
// It applies bold headers, proper indentation, and highlights for examples.
func FormatCommand(cmd models.Command) string {
	var sb strings.Builder

	// Command name (bold cyan)
	sb.WriteString(fmt.Sprintf("%s%s%s\n", BoldCyan, cmd.Name, Reset))
	sb.WriteString(strings.Repeat("─", len(cmd.Name)+4) + "\n\n")

	// Description
	sb.WriteString(fmt.Sprintf("%s%sDescription:%s\n", Bold, Cyan, Reset))
	sb.WriteString(fmt.Sprintf("  %s\n\n", cmd.Description))

	// Usage
	sb.WriteString(fmt.Sprintf("%s%sUsage:%s\n", Bold, Cyan, Reset))
	sb.WriteString(fmt.Sprintf("  %s%s%s\n\n", Green, cmd.Usage, Reset))

	// Options (if any)
	if len(cmd.Options) > 0 {
		sb.WriteString(fmt.Sprintf("%s%sOptions:%s\n", Bold, Cyan, Reset))
		for _, opt := range cmd.Options {
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Yellow, opt.Flag, Reset))
			sb.WriteString(fmt.Sprintf("      %s\n", opt.Description))
		}
		sb.WriteString("\n")
	}

	// Examples (if any)
	if len(cmd.Examples) > 0 {
		sb.WriteString(fmt.Sprintf("%s%sExamples:%s\n", Bold, Cyan, Reset))
		for _, ex := range cmd.Examples {
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Dim, ex.Description, Reset))
			sb.WriteString(fmt.Sprintf("    %s$ %s%s\n\n", BoldGreen, ex.Command, Reset))
		}
	}

	return sb.String()
}
