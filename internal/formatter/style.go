package formatter

import (
	"github.com/pterm/pterm"
)

// PrintLogo displays the application logo using ASCII art.
func PrintLogo() {
	logo := pterm.DefaultBigText.WithLetters(
		pterm.NewLettersFromStringWithStyle("lexi", pterm.NewStyle(pterm.FgCyan)),
	)
	logo.Render()
}

// PrintHeader displays a styled section header.
func PrintHeader(title string) {
	pterm.DefaultHeader.
		WithBackgroundStyle(pterm.NewStyle(pterm.BgCyan)).
		WithTextStyle(pterm.NewStyle(pterm.FgBlack, pterm.Bold)).
		Println(title)
}

// PrintSection displays a section with a title and content.
func PrintSection(title, content string) {
	// Print section title
	HeaderStyle.Println("▸ " + title)
	// Print content with indentation
	pterm.Println("  " + content)
	pterm.Println()
}

// PrintSuccess displays a success message with a checkmark.
func PrintSuccess(message string) {
	pterm.Println(SuccessStyle.Sprint("✓ ") + message)
}

// PrintError displays an error message with an X mark.
func PrintError(message string) {
	pterm.Println(ErrorStyle.Sprint("✗ ") + message)
}

// PrintInfo displays an informational message.
func PrintInfo(message string) {
	pterm.Println(InfoStyle.Sprint("ℹ ") + message)
}

// PrintWarning displays a warning message.
func PrintWarning(message string) {
	pterm.Println(InfoStyle.Sprint("⚠ ") + message)
}

// PrintTable displays data in a formatted table.
func PrintTable(headers []string, rows [][]string) {
	tableData := pterm.TableData{headers}
	tableData = append(tableData, rows...)

	pterm.DefaultTable.
		WithHasHeader().
		WithBoxed().
		WithData(tableData).
		Render()
}

// PrintList displays a bulleted list of items.
func PrintList(items []string) {
	listItems := make([]pterm.BulletListItem, len(items))
	for i, item := range items {
		listItems[i] = pterm.BulletListItem{
			Level: 0,
			Text:  item,
		}
	}
	pterm.DefaultBulletList.WithItems(listItems).Render()
}

// PrintKeyValue displays a key-value pair with styling.
func PrintKeyValue(key, value string) {
	pterm.Printf("  %s %s\n", InfoStyle.Sprint(key+":"), value)
}

// PrintDivider displays a horizontal divider line.
func PrintDivider() {
	pterm.Println(SecondaryStyle.Sprint("─────────────────────────────────────────────────"))
}

// PrintCommandName displays a styled command name.
func PrintCommandName(name string) {
	PrimaryStyle.Println(name)
}

// PrintDescription displays a description with proper styling.
func PrintDescription(desc string) {
	SecondaryStyle.Println("  " + desc)
}

// PrintSuggestion displays a "Did you mean" suggestion message.
// Deprecated: Use PrintSuggestionL for language-aware output.
func PrintSuggestion(suggestion string) {
	PrintSuggestionL(suggestion, "ja")
}

// PrintSuggestionL displays a "Did you mean" suggestion message in the specified language.
func PrintSuggestionL(suggestion, lang string) {
	pterm.Printf("%s %s\n", InfoStyle.Sprint(T("ui.did_you_mean", lang)), HighlightStyle.Sprint("`"+suggestion+"`"))
}

// PrintSuggestions displays multiple "Did you mean" suggestions.
// Deprecated: Use PrintSuggestionsL for language-aware output.
func PrintSuggestions(suggestions []string) {
	PrintSuggestionsL(suggestions, "ja")
}

// PrintSuggestionsL displays multiple "Did you mean" suggestions in the specified language.
func PrintSuggestionsL(suggestions []string, lang string) {
	if len(suggestions) == 0 {
		return
	}
	pterm.Print(InfoStyle.Sprint(T("ui.did_you_mean", lang) + " "))
	for i, s := range suggestions {
		if i > 0 {
			pterm.Print(", ")
		}
		pterm.Print(HighlightStyle.Sprint("`" + s + "`"))
	}
	pterm.Println()
}
