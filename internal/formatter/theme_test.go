package formatter

import (
	"testing"
)

// TestThemeStylesAreDefined tests that all theme styles are properly defined
func TestThemeStylesAreDefined(t *testing.T) {
	// Verify PrimaryStyle is defined and not empty
	if len(PrimaryStyle) == 0 {
		t.Error("PrimaryStyle should be defined")
	}

	// Verify SecondaryStyle is defined and not empty
	if len(SecondaryStyle) == 0 {
		t.Error("SecondaryStyle should be defined")
	}

	// Verify HeaderStyle is defined and not empty
	if len(HeaderStyle) == 0 {
		t.Error("HeaderStyle should be defined")
	}

	// Verify SuccessStyle is defined and not empty
	if len(SuccessStyle) == 0 {
		t.Error("SuccessStyle should be defined")
	}

	// Verify ErrorStyle is defined and not empty
	if len(ErrorStyle) == 0 {
		t.Error("ErrorStyle should be defined")
	}

	// Verify InfoStyle is defined and not empty
	if len(InfoStyle) == 0 {
		t.Error("InfoStyle should be defined")
	}

	// Verify DimStyle is defined and not empty
	if len(DimStyle) == 0 {
		t.Error("DimStyle should be defined")
	}

	// Verify HighlightStyle is defined and not empty
	if len(HighlightStyle) == 0 {
		t.Error("HighlightStyle should be defined")
	}
}

// TestThemeStylesAreExported tests that theme styles are exported (capitalized)
func TestThemeStylesAreExported(t *testing.T) {
	// These will compile only if the styles are exported
	_ = PrimaryStyle
	_ = SecondaryStyle
	_ = HeaderStyle
	_ = SuccessStyle
	_ = ErrorStyle
	_ = InfoStyle
	_ = DimStyle
	_ = HighlightStyle
}

// TestThemeStylesCanRender tests that styles can render text without error
func TestThemeStylesCanRender(t *testing.T) {
	testText := "Test"

	// Each style should be able to sprint text
	if PrimaryStyle.Sprint(testText) == "" {
		t.Error("PrimaryStyle should render text")
	}

	if SecondaryStyle.Sprint(testText) == "" {
		t.Error("SecondaryStyle should render text")
	}

	if HeaderStyle.Sprint(testText) == "" {
		t.Error("HeaderStyle should render text")
	}

	if SuccessStyle.Sprint(testText) == "" {
		t.Error("SuccessStyle should render text")
	}

	if ErrorStyle.Sprint(testText) == "" {
		t.Error("ErrorStyle should render text")
	}

	if InfoStyle.Sprint(testText) == "" {
		t.Error("InfoStyle should render text")
	}

	if DimStyle.Sprint(testText) == "" {
		t.Error("DimStyle should render text")
	}

	if HighlightStyle.Sprint(testText) == "" {
		t.Error("HighlightStyle should render text")
	}
}
