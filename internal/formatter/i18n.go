package formatter

// messages holds all translatable strings organized by language and key.
var messages = map[string]map[string]string{
	"en": {
		// Error messages
		"error.not_found":      "Command not found",
		"error.no_results":     "No commands found",
		"error.no_results_for": "No commands found matching: %v",

		// Help text
		"help.try_explain":           "Try 'lexi explain %s'",
		"help.try_search":            "Try 'lexi search %s' to find related commands",
		"help.tip_explain":           "Tip: Use 'lexi explain <command>' for detailed information",
		"help.try_different_keywords": "Try different keywords or use 'lexi explain <command>' for specific commands.",

		// Results
		"result.found_count": "Found %d command(s)",

		// UI elements
		"ui.did_you_mean": "Did you mean:",

		// Section headers
		"header.description": "Description",
		"header.usage":       "Usage",
		"header.options":     "Options",
		"header.examples":    "Examples",

		// Table headers
		"table.command":     "Command",
		"table.description": "Description",
	},
	"ja": {
		// Error messages
		"error.not_found":      "コマンドが見つかりませんでした",
		"error.no_results":     "コマンドが見つかりません",
		"error.no_results_for": "該当するコマンドが見つかりません: %v",

		// Help text
		"help.try_explain":           "'lexi explain %s' を試してみてください",
		"help.try_search":            "'lexi search %s' で関連コマンドを検索してみてください",
		"help.tip_explain":           "ヒント: 'lexi explain <command>' で詳細情報を表示",
		"help.try_different_keywords": "別のキーワードを試すか、'lexi explain <command>' で特定のコマンドを検索してください。",

		// Results
		"result.found_count": "%d 件のコマンドが見つかりました",

		// UI elements
		"ui.did_you_mean": "もしかして:",

		// Section headers
		"header.description": "説明",
		"header.usage":       "使い方",
		"header.options":     "オプション",
		"header.examples":    "例",

		// Table headers
		"table.command":     "コマンド",
		"table.description": "説明",
	},
}

// DefaultLanguage is the fallback language when a translation is not found.
const DefaultLanguage = "en"

// T returns the translated message for the given key and language.
// If the key is not found, it returns the key itself.
// If the language is not found, it falls back to English.
func T(key, lang string) string {
	// Try the requested language
	if langMessages, ok := messages[lang]; ok {
		if msg, ok := langMessages[key]; ok {
			return msg
		}
	}

	// Fallback to English if language not found or key not in requested language
	if lang != DefaultLanguage {
		if enMessages, ok := messages[DefaultLanguage]; ok {
			if msg, ok := enMessages[key]; ok {
				return msg
			}
		}
	}

	// Return the key itself if not found anywhere
	return key
}
