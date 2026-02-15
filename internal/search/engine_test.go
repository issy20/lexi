package search

import (
	"testing"

	"github.com/issy20/lexi/internal/models"
)

// TestSearch_NameExactMatch tests exact name match scoring (100 points)
func TestSearch_NameExactMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	results := Search(commands, []string{"ls"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "ls" {
		t.Errorf("Expected first result to be 'ls', got '%s'", results[0].Command.Name)
	}

	// Exact match should give 100 points
	if results[0].Score != 100 {
		t.Errorf("Expected score 100 for exact name match, got %d", results[0].Score)
	}
}

// TestSearch_NamePrefixMatch tests prefix name match scoring (50 points)
func TestSearch_NamePrefixMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	results := Search(commands, []string{"gre"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "grep" {
		t.Errorf("Expected first result to be 'grep', got '%s'", results[0].Command.Name)
	}

	// Prefix match should give 50 points
	if results[0].Score != 50 {
		t.Errorf("Expected score 50 for prefix name match, got %d", results[0].Score)
	}
}

// TestSearch_NamePartialMatch tests partial name match scoring (20 points)
func TestSearch_NamePartialMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "xargs", Description: "Build and execute command lines", Keywords: []string{"execute"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	results := Search(commands, []string{"arg"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "xargs" {
		t.Errorf("Expected first result to be 'xargs', got '%s'", results[0].Command.Name)
	}

	// Partial match should give 20 points
	if results[0].Score != 20 {
		t.Errorf("Expected score 20 for partial name match, got %d", results[0].Score)
	}
}

// TestSearch_KeywordExactMatch tests exact keyword match scoring (40 points)
func TestSearch_KeywordExactMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "Show directory contents", Keywords: []string{"display", "files", "directory"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	// "display" only matches as a keyword, not in name or description
	results := Search(commands, []string{"display"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "ls" {
		t.Errorf("Expected first result to be 'ls', got '%s'", results[0].Command.Name)
	}

	// Exact keyword match should give 40 points
	if results[0].Score != 40 {
		t.Errorf("Expected score 40 for exact keyword match, got %d", results[0].Score)
	}
}

// TestSearch_KeywordPartialMatch tests partial keyword match scoring (10 points)
func TestSearch_KeywordPartialMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "Show directory contents", Keywords: []string{"displaying", "files"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	// "displa" only partially matches "displaying" keyword
	results := Search(commands, []string{"displa"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "ls" {
		t.Errorf("Expected first result to be 'ls', got '%s'", results[0].Command.Name)
	}

	// Partial keyword match should give 10 points
	if results[0].Score != 10 {
		t.Errorf("Expected score 10 for partial keyword match, got %d", results[0].Score)
	}
}

// TestSearch_DescriptionMatch tests description match scoring (5 points)
func TestSearch_DescriptionMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "pwd", Description: "Print working directory", Keywords: []string{"path"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	results := Search(commands, []string{"working"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].Command.Name != "pwd" {
		t.Errorf("Expected first result to be 'pwd', got '%s'", results[0].Command.Name)
	}

	// Description match should give 5 points
	if results[0].Score != 5 {
		t.Errorf("Expected score 5 for description match, got %d", results[0].Score)
	}
}

// TestSearch_CombinedScoring tests combined scoring from multiple sources
func TestSearch_CombinedScoring(t *testing.T) {
	commands := []models.Command{
		{Name: "list", Description: "List items", Keywords: []string{"list"}},
	}

	results := Search(commands, []string{"list"})

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	// Name exact (100) + Keyword exact (40) + Description (5) = 145
	expectedScore := 145
	if results[0].Score != expectedScore {
		t.Errorf("Expected combined score %d, got %d", expectedScore, results[0].Score)
	}
}

// TestSearch_ANDSearch tests that all keywords must match
func TestSearch_ANDSearch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list", "files", "directory"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"files", "concat"}},
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search", "pattern"}},
	}

	// Search for "list" AND "files"
	results := Search(commands, []string{"list", "files"})

	if len(results) != 1 {
		t.Fatalf("Expected 1 result for AND search, got %d", len(results))
	}

	if results[0].Command.Name != "ls" {
		t.Errorf("Expected 'ls' to match 'list files' AND search, got '%s'", results[0].Command.Name)
	}
}

// TestSearch_ANDSearch_NoMatch tests AND search when no command matches all keywords
func TestSearch_ANDSearch_NoMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list", "files"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	// Search for "list" AND "concat" - no command has both
	results := Search(commands, []string{"list", "concat"})

	if len(results) != 0 {
		t.Errorf("Expected 0 results when no command matches all keywords, got %d", len(results))
	}
}

// TestSearch_CaseInsensitive tests case-insensitive matching
func TestSearch_CaseInsensitive(t *testing.T) {
	commands := []models.Command{
		{Name: "LS", Description: "List Directory Contents", Keywords: []string{"LIST", "FILES"}},
	}

	// Test lowercase search
	results := Search(commands, []string{"ls"})
	if len(results) == 0 {
		t.Error("Expected case-insensitive match for name")
	}

	// Test uppercase search
	results = Search(commands, []string{"LIST"})
	if len(results) == 0 {
		t.Error("Expected case-insensitive match for keyword")
	}

	// Test mixed case search
	results = Search(commands, []string{"DiReCtOrY"})
	if len(results) == 0 {
		t.Error("Expected case-insensitive match for description")
	}
}

// TestSearch_SortedByScore tests that results are sorted by score descending
func TestSearch_SortedByScore(t *testing.T) {
	commands := []models.Command{
		{Name: "cat", Description: "Concatenate and display files", Keywords: []string{"concat"}},
		{Name: "file", Description: "Determine file type", Keywords: []string{"type"}},
		{Name: "files", Description: "No description", Keywords: []string{"listing"}},
	}

	results := Search(commands, []string{"file"})

	if len(results) < 2 {
		t.Fatalf("Expected at least 2 results, got %d", len(results))
	}

	// "files" exact match (100) should be first
	// "file" exact match (100) should be tied
	// "cat" description match (5) should be last
	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Errorf("Results not sorted by score: %d > %d at index %d",
				results[i].Score, results[i-1].Score, i)
		}
	}
}

// TestSearch_NoMatch tests that non-matching commands are excluded
func TestSearch_NoMatch(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	results := Search(commands, []string{"xyz123"})

	if len(results) != 0 {
		t.Errorf("Expected 0 results for non-matching keyword, got %d", len(results))
	}
}

// TestSearch_EmptyKeywords tests search with empty keywords
func TestSearch_EmptyKeywords(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list"}},
	}

	results := Search(commands, []string{})

	if len(results) != 0 {
		t.Errorf("Expected 0 results for empty keywords, got %d", len(results))
	}
}

// TestSearch_EmptyCommands tests search with empty commands list
func TestSearch_EmptyCommands(t *testing.T) {
	commands := []models.Command{}

	results := Search(commands, []string{"ls"})

	if len(results) != 0 {
		t.Errorf("Expected 0 results for empty commands, got %d", len(results))
	}
}

// TestSearchResult_Structure tests SearchResult struct fields
func TestSearchResult_Structure(t *testing.T) {
	cmd := models.Command{Name: "test", Description: "Test command"}
	result := SearchResult{
		Command: cmd,
		Score:   100,
	}

	if result.Command.Name != "test" {
		t.Errorf("Expected Command.Name 'test', got '%s'", result.Command.Name)
	}

	if result.Score != 100 {
		t.Errorf("Expected Score 100, got %d", result.Score)
	}
}

// --- Fuzzy Search Integration Tests ---

// TestSearch_FuzzyMatch_Typo tests that typos in command names can still find matches
func TestSearch_FuzzyMatch_Typo(t *testing.T) {
	commands := []models.Command{
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list"}},
	}

	// "grpe" is a typo for "grep" (distance 2)
	results := Search(commands, []string{"grpe"})

	if len(results) == 0 {
		t.Fatal("Expected fuzzy match to find 'grep' for typo 'grpe'")
	}

	if results[0].Command.Name != "grep" {
		t.Errorf("Expected first result to be 'grep', got '%s'", results[0].Command.Name)
	}
}

// TestSearch_FuzzyMatch_ScoreLowerThanExact tests fuzzy match score is lower than exact match
func TestSearch_FuzzyMatch_ScoreLowerThanExact(t *testing.T) {
	commands := []models.Command{
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
	}

	// Exact match should score higher
	exactResults := Search(commands, []string{"grep"})
	fuzzyResults := Search(commands, []string{"grpe"})

	if len(exactResults) == 0 || len(fuzzyResults) == 0 {
		t.Fatal("Expected both exact and fuzzy results")
	}

	if fuzzyResults[0].Score >= exactResults[0].Score {
		t.Errorf("Fuzzy match score (%d) should be lower than exact match score (%d)",
			fuzzyResults[0].Score, exactResults[0].Score)
	}
}

// TestSearch_FuzzyMatch_Priority tests that exact matches rank higher than fuzzy matches
func TestSearch_FuzzyMatch_Priority(t *testing.T) {
	commands := []models.Command{
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
		{Name: "grp", Description: "A different command", Keywords: []string{"other"}},
	}

	// Search for "grp" - exact match for "grp", fuzzy match for "grep"
	results := Search(commands, []string{"grp"})

	if len(results) < 2 {
		t.Fatalf("Expected at least 2 results, got %d", len(results))
	}

	// "grp" exact match should be first
	if results[0].Command.Name != "grp" {
		t.Errorf("Expected exact match 'grp' to be first, got '%s'", results[0].Command.Name)
	}

	// "grep" fuzzy match should be included
	found := false
	for _, r := range results {
		if r.Command.Name == "grep" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected fuzzy match 'grep' to be in results")
	}
}

// TestSearch_FuzzyMatch_ThresholdExceeded tests that very different strings are not matched
func TestSearch_FuzzyMatch_ThresholdExceeded(t *testing.T) {
	commands := []models.Command{
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
		{Name: "completely_different", Description: "Something else", Keywords: []string{"other"}},
	}

	// "xyz" is too different from any command name
	results := Search(commands, []string{"xyz"})

	if len(results) != 0 {
		t.Errorf("Expected 0 results for very different keyword, got %d", len(results))
	}
}

// TestSearch_FuzzyMatch_KeywordTypo tests fuzzy match on keywords
func TestSearch_FuzzyMatch_KeywordTypo(t *testing.T) {
	commands := []models.Command{
		{Name: "find", Description: "Search for files", Keywords: []string{"search", "locate"}},
		{Name: "cat", Description: "Concatenate files", Keywords: []string{"concat"}},
	}

	// "serach" is a typo for "search" keyword
	results := Search(commands, []string{"serach"})

	if len(results) == 0 {
		t.Fatal("Expected fuzzy match to find 'find' for keyword typo 'serach'")
	}

	if results[0].Command.Name != "find" {
		t.Errorf("Expected first result to be 'find', got '%s'", results[0].Command.Name)
	}
}

// TestSearch_FuzzyMatch_CommonTypos tests common CLI command typos
func TestSearch_FuzzyMatch_CommonTypos(t *testing.T) {
	commands := []models.Command{
		{Name: "ls", Description: "List directory contents", Keywords: []string{"list"}},
		{Name: "grep", Description: "Search for patterns", Keywords: []string{"search"}},
		{Name: "find", Description: "Search for files", Keywords: []string{"locate"}},
		{Name: "chmod", Description: "Change file permissions", Keywords: []string{"permission"}},
		{Name: "mkdir", Description: "Make directories", Keywords: []string{"create", "directory"}},
	}

	testCases := []struct {
		typo     string
		expected string
	}{
		{"grpe", "grep"},
		{"fnd", "find"},
		{"chmd", "chmod"},
		{"mkdr", "mkdir"},
	}

	for _, tc := range testCases {
		results := Search(commands, []string{tc.typo})
		if len(results) == 0 {
			t.Errorf("Expected to find '%s' for typo '%s'", tc.expected, tc.typo)
			continue
		}
		if results[0].Command.Name != tc.expected {
			t.Errorf("For typo '%s', expected '%s', got '%s'",
				tc.typo, tc.expected, results[0].Command.Name)
		}
	}
}

// --- Cross-Language Search Tests ---
// These tests verify that English keywords work correctly with Japanese command data

// TestCrossLanguageSearch_EnglishKeywordInJapaneseData tests English keywords against Japanese command descriptions
func TestCrossLanguageSearch_EnglishKeywordInJapaneseData(t *testing.T) {
	// Simulates Japanese command data with English keywords mixed in
	commands := []models.Command{
		{
			Name:        "ls",
			Description: "ディレクトリの内容を一覧表示します",
			Keywords:    []string{"list", "ファイル一覧", "directory", "ディレクトリ"},
		},
		{
			Name:        "grep",
			Description: "パターンを検索します",
			Keywords:    []string{"search", "検索", "pattern", "パターン"},
		},
		{
			Name:        "cat",
			Description: "ファイルを連結して表示します",
			Keywords:    []string{"concatenate", "連結", "display", "表示"},
		},
	}

	// Test English keyword "list" finds ls command
	results := Search(commands, []string{"list"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'ls' with English keyword 'list'")
	}
	if results[0].Command.Name != "ls" {
		t.Errorf("Expected 'ls', got '%s'", results[0].Command.Name)
	}

	// Test English keyword "search" finds grep command
	results = Search(commands, []string{"search"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'grep' with English keyword 'search'")
	}
	if results[0].Command.Name != "grep" {
		t.Errorf("Expected 'grep', got '%s'", results[0].Command.Name)
	}

	// Test English keyword "display" finds cat command
	results = Search(commands, []string{"display"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'cat' with English keyword 'display'")
	}
	if results[0].Command.Name != "cat" {
		t.Errorf("Expected 'cat', got '%s'", results[0].Command.Name)
	}
}

// TestCrossLanguageSearch_JapaneseKeywordInJapaneseData tests Japanese keywords work correctly
func TestCrossLanguageSearch_JapaneseKeywordInJapaneseData(t *testing.T) {
	commands := []models.Command{
		{
			Name:        "ls",
			Description: "ディレクトリの内容を一覧表示します",
			Keywords:    []string{"list", "ファイル一覧", "directory", "ディレクトリ"},
		},
		{
			Name:        "grep",
			Description: "パターンを検索します",
			Keywords:    []string{"search", "検索", "pattern", "パターン"},
		},
	}

	// Test Japanese keyword "検索" finds grep command
	results := Search(commands, []string{"検索"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'grep' with Japanese keyword '検索'")
	}
	if results[0].Command.Name != "grep" {
		t.Errorf("Expected 'grep', got '%s'", results[0].Command.Name)
	}

	// Test Japanese keyword "ディレクトリ" finds ls command
	results = Search(commands, []string{"ディレクトリ"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'ls' with Japanese keyword 'ディレクトリ'")
	}
	if results[0].Command.Name != "ls" {
		t.Errorf("Expected 'ls', got '%s'", results[0].Command.Name)
	}
}

// TestCrossLanguageSearch_MixedLanguageKeywords tests AND search with mixed language keywords
func TestCrossLanguageSearch_MixedLanguageKeywords(t *testing.T) {
	commands := []models.Command{
		{
			Name:        "ls",
			Description: "ディレクトリの内容を一覧表示します",
			Keywords:    []string{"list", "ファイル一覧", "directory", "ディレクトリ"},
		},
		{
			Name:        "find",
			Description: "ファイルを検索します",
			Keywords:    []string{"search", "検索", "ファイル"},
		},
	}

	// Test AND search with English "directory" and Japanese "一覧" - only ls should match
	results := Search(commands, []string{"directory", "一覧"})
	if len(results) != 1 {
		t.Fatalf("Expected 1 result for mixed language AND search, got %d", len(results))
	}
	if results[0].Command.Name != "ls" {
		t.Errorf("Expected 'ls', got '%s'", results[0].Command.Name)
	}
}

// TestCrossLanguageSearch_EnglishCommandNameWithJapaneseKeywords tests command name search works
func TestCrossLanguageSearch_EnglishCommandNameWithJapaneseKeywords(t *testing.T) {
	commands := []models.Command{
		{
			Name:        "chmod",
			Description: "ファイルのパーミッションを変更します",
			Keywords:    []string{"permission", "パーミッション", "権限"},
		},
		{
			Name:        "chown",
			Description: "ファイルの所有者を変更します",
			Keywords:    []string{"owner", "所有者"},
		},
	}

	// Test exact command name match still works
	results := Search(commands, []string{"chmod"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'chmod' by exact name match")
	}
	if results[0].Command.Name != "chmod" {
		t.Errorf("Expected 'chmod', got '%s'", results[0].Command.Name)
	}

	// Should have high score for exact name match
	if results[0].Score < 100 {
		t.Errorf("Expected score >= 100 for exact name match, got %d", results[0].Score)
	}
}

// TestCrossLanguageSearch_PartialJapaneseKeyword tests partial matching works with Japanese
func TestCrossLanguageSearch_PartialJapaneseKeyword(t *testing.T) {
	commands := []models.Command{
		{
			Name:        "ls",
			Description: "ディレクトリの内容を一覧表示します",
			Keywords:    []string{"list", "ファイル一覧", "directory"},
		},
	}

	// Test partial match on Japanese description "一覧表示"
	results := Search(commands, []string{"一覧"})
	if len(results) == 0 {
		t.Fatal("Expected to find 'ls' with partial Japanese keyword '一覧'")
	}
	if results[0].Command.Name != "ls" {
		t.Errorf("Expected 'ls', got '%s'", results[0].Command.Name)
	}
}

// TestCrossLanguageSearch_BilingualKeywordDataset tests realistic bilingual command data
func TestCrossLanguageSearch_BilingualKeywordDataset(t *testing.T) {
	// Realistic data structure matching actual commands.json format
	commands := []models.Command{
		{
			Name:        "grep",
			Description: "ファイル内のパターンを検索します。正規表現をサポートしています。",
			Usage:       "grep [OPTIONS] PATTERN [FILE...]",
			Keywords:    []string{"search", "検索", "pattern", "パターン", "find", "探す", "filter", "フィルタ"},
		},
		{
			Name:        "find",
			Description: "ディレクトリ階層からファイルを検索します。",
			Usage:       "find [PATH] [OPTIONS]",
			Keywords:    []string{"search", "検索", "locate", "探す", "file", "ファイル"},
		},
		{
			Name:        "sed",
			Description: "ストリームエディタ。テキストの置換や編集を行います。",
			Usage:       "sed [OPTIONS] SCRIPT [FILE...]",
			Keywords:    []string{"replace", "置換", "edit", "編集", "text", "テキスト"},
		},
	}

	testCases := []struct {
		keyword  string
		expected string
		desc     string
	}{
		{"search", "grep", "English keyword 'search' should find grep (first due to exact keyword match)"},
		{"検索", "grep", "Japanese keyword '検索' should find grep"},
		{"pattern", "grep", "English keyword 'pattern' should find grep"},
		{"パターン", "grep", "Japanese keyword 'パターン' should find grep"},
		{"replace", "sed", "English keyword 'replace' should find sed"},
		{"置換", "sed", "Japanese keyword '置換' should find sed"},
		{"locate", "find", "English keyword 'locate' should find find"},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			results := Search(commands, []string{tc.keyword})
			if len(results) == 0 {
				t.Fatalf("Expected to find '%s' with keyword '%s'", tc.expected, tc.keyword)
			}
			if results[0].Command.Name != tc.expected {
				t.Errorf("Expected '%s', got '%s'", tc.expected, results[0].Command.Name)
			}
		})
	}
}
