package models

// Command represents a Linux command with its details.
// This struct is used for both forward lookup (explain) and reverse lookup (search) features.
type Command struct {
	Name        string    `json:"name"`        // Command name (e.g., "ls")
	Description string    `json:"description"` // Brief description of the command
	Usage       string    `json:"usage"`       // General usage pattern
	Options     []Option  `json:"options"`     // List of common options (optional)
	Examples    []Example `json:"examples"`    // List of usage examples
	Keywords    []string  `json:"keywords"`    // Keywords for reverse lookup search
}

// Option represents a command-line option/flag.
type Option struct {
	Flag        string `json:"flag"`        // Option flag (e.g., "-l", "--all")
	Description string `json:"description"` // Description of the option
}

// Example represents a usage example for a command.
type Example struct {
	Description string `json:"description"` // Description of what the example does
	Command     string `json:"command"`     // Actual command string (e.g., "ls -l")
}
