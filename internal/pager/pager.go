package pager

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/term"
)

// Display outputs content to the terminal, using a pager (less) if the content
// exceeds the terminal height. ANSI color codes are preserved using 'less -R'.
// If less is not available or an error occurs, content is printed directly to stdout.
func Display(content string) error {
	// Get terminal height
	height, err := getTerminalHeight()
	if err != nil {
		// If we can't get terminal height, just print directly
		fmt.Print(content)
		return nil
	}

	// Count lines in content
	lineCount := strings.Count(content, "\n") + 1

	// If content fits in terminal, print directly
	if lineCount <= height-2 { // Leave some margin
		fmt.Print(content)
		return nil
	}

	// Try to use less with -R flag to preserve ANSI colors
	return displayWithPager(content)
}

// getTerminalHeight returns the height of the terminal in rows.
func getTerminalHeight() (int, error) {
	_, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0, err
	}
	return height, nil
}

// displayWithPager pipes content to the system pager (less -R).
// Falls back to direct printing if less is not available.
func displayWithPager(content string) error {
	// Check if less is available
	lessPath, err := exec.LookPath("less")
	if err != nil {
		// less not found, try more
		morePath, err := exec.LookPath("more")
		if err != nil {
			// No pager available, print directly
			fmt.Print(content)
			return nil
		}
		return runPager(morePath, []string{}, content)
	}

	// Use less with -R flag to preserve ANSI escape codes
	return runPager(lessPath, []string{"-R"}, content)
}

// runPager executes the pager command with the given content as stdin.
func runPager(pagerPath string, args []string, content string) error {
	cmd := exec.Command(pagerPath, args...)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
