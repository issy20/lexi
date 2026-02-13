package formatter

import "github.com/pterm/pterm"

// Theme styles for the lexi application.
// These styles provide visual consistency across all CLI output.

// PrimaryStyle is used for main content and command names.
// Cyan color provides good visibility on both light and dark terminals.
var PrimaryStyle = pterm.Style{pterm.FgCyan, pterm.Bold}

// SecondaryStyle is used for supplementary information like descriptions.
// Light gray provides subtle contrast without overwhelming the user.
var SecondaryStyle = pterm.Style{pterm.FgGray}

// HeaderStyle is used for section headers and titles.
// Bold cyan with underline makes headers stand out.
var HeaderStyle = pterm.Style{pterm.FgCyan, pterm.Bold}

// SuccessStyle is used for success messages and positive feedback.
// Green is universally associated with success.
var SuccessStyle = pterm.Style{pterm.FgGreen, pterm.Bold}

// ErrorStyle is used for error messages and warnings.
// Red is universally associated with errors and alerts.
var ErrorStyle = pterm.Style{pterm.FgRed, pterm.Bold}

// InfoStyle is used for informational messages.
// Yellow draws attention without implying error.
var InfoStyle = pterm.Style{pterm.FgYellow}

// DimStyle is used for less important text like hints.
var DimStyle = pterm.Style{pterm.FgDarkGray}

// HighlightStyle is used for highlighting important keywords.
var HighlightStyle = pterm.Style{pterm.FgMagenta, pterm.Bold}
