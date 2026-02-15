package formatter

import "testing"

func TestT_EnglishMessages(t *testing.T) {
	tests := []struct {
		key      string
		expected string
	}{
		{"error.not_found", "Command not found"},
		{"error.no_results", "No commands found"},
		{"error.no_results_for", "No commands found matching: %v"},
		{"help.try_explain", "Try 'lexi explain %s'"},
		{"help.try_search", "Try 'lexi search %s' to find related commands"},
		{"help.tip_explain", "Tip: Use 'lexi explain <command>' for detailed information"},
		{"help.try_different_keywords", "Try different keywords or use 'lexi explain <command>' for specific commands."},
		{"result.found_count", "Found %d command(s)"},
		{"ui.did_you_mean", "Did you mean:"},
		{"header.description", "Description"},
		{"header.usage", "Usage"},
		{"header.options", "Options"},
		{"header.examples", "Examples"},
		{"table.command", "Command"},
		{"table.description", "Description"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			result := T(tt.key, "en")
			if result != tt.expected {
				t.Errorf("T(%q, \"en\") = %q, want %q", tt.key, result, tt.expected)
			}
		})
	}
}

func TestT_JapaneseMessages(t *testing.T) {
	tests := []struct {
		key      string
		expected string
	}{
		{"error.not_found", "コマンドが見つかりませんでした"},
		{"error.no_results", "コマンドが見つかりません"},
		{"error.no_results_for", "該当するコマンドが見つかりません: %v"},
		{"help.try_explain", "'lexi explain %s' を試してみてください"},
		{"help.try_search", "'lexi search %s' で関連コマンドを検索してみてください"},
		{"help.tip_explain", "ヒント: 'lexi explain <command>' で詳細情報を表示"},
		{"help.try_different_keywords", "別のキーワードを試すか、'lexi explain <command>' で特定のコマンドを検索してください。"},
		{"result.found_count", "%d 件のコマンドが見つかりました"},
		{"ui.did_you_mean", "もしかして:"},
		{"header.description", "説明"},
		{"header.usage", "使い方"},
		{"header.options", "オプション"},
		{"header.examples", "例"},
		{"table.command", "コマンド"},
		{"table.description", "説明"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			result := T(tt.key, "ja")
			if result != tt.expected {
				t.Errorf("T(%q, \"ja\") = %q, want %q", tt.key, result, tt.expected)
			}
		})
	}
}

func TestT_UnknownKey_ReturnsKey(t *testing.T) {
	result := T("unknown.key", "en")
	if result != "unknown.key" {
		t.Errorf("T(\"unknown.key\", \"en\") = %q, want \"unknown.key\"", result)
	}
}

func TestT_UnknownLanguage_FallbackToEnglish(t *testing.T) {
	result := T("error.not_found", "fr")
	expected := "Command not found"
	if result != expected {
		t.Errorf("T(\"error.not_found\", \"fr\") = %q, want %q (English fallback)", result, expected)
	}
}

func TestT_EmptyLanguage_FallbackToEnglish(t *testing.T) {
	result := T("error.not_found", "")
	expected := "Command not found"
	if result != expected {
		t.Errorf("T(\"error.not_found\", \"\") = %q, want %q (English fallback)", result, expected)
	}
}
