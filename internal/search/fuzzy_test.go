package search

import (
	"testing"
)

// テストリスト（CalculateDistance）:
// 1. 同じ文字列の場合 → 距離0
// 2. 空文字列同士 → 距離0
// 3. 一方が空文字列 → 他方の長さが距離
// 4. 1文字の置換 → 距離1
// 5. 1文字の挿入 → 距離1
// 6. 1文字の削除 → 距離1
// 7. 複数の編集が必要なケース
// 8. 大文字小文字の違い
// 9. 完全に異なる文字列

func TestCalculateDistance_SameStrings(t *testing.T) {
	result := CalculateDistance("hello", "hello")
	if result != 0 {
		t.Errorf("Expected 0 for identical strings, got %d", result)
	}
}

func TestCalculateDistance_BothEmpty(t *testing.T) {
	result := CalculateDistance("", "")
	if result != 0 {
		t.Errorf("Expected 0 for two empty strings, got %d", result)
	}
}

func TestCalculateDistance_OneEmpty(t *testing.T) {
	// 空文字列 → "hello" は5回の挿入が必要
	result := CalculateDistance("", "hello")
	if result != 5 {
		t.Errorf("Expected 5 for empty to 'hello', got %d", result)
	}

	// "hello" → 空文字列は5回の削除が必要
	result = CalculateDistance("hello", "")
	if result != 5 {
		t.Errorf("Expected 5 for 'hello' to empty, got %d", result)
	}
}

func TestCalculateDistance_SingleSubstitution(t *testing.T) {
	// "cat" → "bat" は1回の置換
	result := CalculateDistance("cat", "bat")
	if result != 1 {
		t.Errorf("Expected 1 for 'cat' to 'bat', got %d", result)
	}
}

func TestCalculateDistance_SingleInsertion(t *testing.T) {
	// "cat" → "cats" は1回の挿入
	result := CalculateDistance("cat", "cats")
	if result != 1 {
		t.Errorf("Expected 1 for 'cat' to 'cats', got %d", result)
	}
}

func TestCalculateDistance_SingleDeletion(t *testing.T) {
	// "cats" → "cat" は1回の削除
	result := CalculateDistance("cats", "cat")
	if result != 1 {
		t.Errorf("Expected 1 for 'cats' to 'cat', got %d", result)
	}
}

func TestCalculateDistance_MultipleEdits(t *testing.T) {
	// "kitten" → "sitting" は3回の編集
	// k→s, e→i, +g
	result := CalculateDistance("kitten", "sitting")
	if result != 3 {
		t.Errorf("Expected 3 for 'kitten' to 'sitting', got %d", result)
	}
}

func TestCalculateDistance_CaseSensitive(t *testing.T) {
	// "Hello" → "hello" は1回の置換（大文字小文字は区別される）
	result := CalculateDistance("Hello", "hello")
	if result != 1 {
		t.Errorf("Expected 1 for 'Hello' to 'hello', got %d", result)
	}
}

func TestCalculateDistance_CompletelyDifferent(t *testing.T) {
	// "abc" → "xyz" は3回の置換
	result := CalculateDistance("abc", "xyz")
	if result != 3 {
		t.Errorf("Expected 3 for 'abc' to 'xyz', got %d", result)
	}
}

func TestCalculateDistance_TypicalTypos(t *testing.T) {
	testCases := []struct {
		s1       string
		s2       string
		expected int
	}{
		{"grep", "grpe", 2},    // 文字の入れ替え
		{"ls", "sl", 2},        // 文字の入れ替え
		{"find", "fnd", 1},     // 文字の削除
		{"chmod", "chmd", 1},   // 文字の削除
		{"mkdir", "mkdri", 2},  // 文字の入れ替え
	}

	for _, tc := range testCases {
		result := CalculateDistance(tc.s1, tc.s2)
		if result != tc.expected {
			t.Errorf("Expected %d for '%s' to '%s', got %d", tc.expected, tc.s1, tc.s2, result)
		}
	}
}

// テストリスト（FindSimilar）:
// 1. 空の候補リスト → 空のスライス
// 2. 完全一致がある場合
// 3. 閾値内の候補のみ返す
// 4. 閾値外は除外される
// 5. 複数の候補がマッチする場合

func TestFindSimilar_EmptyCandidates(t *testing.T) {
	result := FindSimilar("grep", []string{}, 2)
	if len(result) != 0 {
		t.Errorf("Expected empty slice for empty candidates, got %v", result)
	}
}

func TestFindSimilar_ExactMatch(t *testing.T) {
	candidates := []string{"ls", "grep", "find", "cat"}
	result := FindSimilar("grep", candidates, 2)

	found := false
	for _, r := range result {
		if r == "grep" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected to find exact match 'grep' in results, got %v", result)
	}
}

func TestFindSimilar_WithinThreshold(t *testing.T) {
	candidates := []string{"grep", "grpe", "cat", "find"}
	// "grpe" は "grep" から距離2（閾値2以内）
	result := FindSimilar("grep", candidates, 2)

	if len(result) < 2 {
		t.Errorf("Expected at least 2 results within threshold, got %v", result)
	}

	// "grep" と "grpe" が含まれているか確認
	hasGrep := false
	hasGrpe := false
	for _, r := range result {
		if r == "grep" {
			hasGrep = true
		}
		if r == "grpe" {
			hasGrpe = true
		}
	}
	if !hasGrep || !hasGrpe {
		t.Errorf("Expected 'grep' and 'grpe' in results, got %v", result)
	}
}

func TestFindSimilar_ExcludesOutsideThreshold(t *testing.T) {
	candidates := []string{"grep", "completely_different"}
	result := FindSimilar("grep", candidates, 2)

	for _, r := range result {
		if r == "completely_different" {
			t.Errorf("Should not include 'completely_different' as it's outside threshold")
		}
	}
}

func TestFindSimilar_MultipleSimilarCandidates(t *testing.T) {
	candidates := []string{"grep", "grp", "grpe", "grap", "xyz"}
	result := FindSimilar("grep", candidates, 2)

	// "grep"(0), "grp"(1), "grpe"(2), "grap"(1) は閾値内
	// "xyz" は閾値外
	if len(result) != 4 {
		t.Errorf("Expected 4 results, got %d: %v", len(result), result)
	}

	for _, r := range result {
		if r == "xyz" {
			t.Errorf("Should not include 'xyz' as it's outside threshold")
		}
	}
}

func TestFindSimilar_ThresholdZero(t *testing.T) {
	candidates := []string{"grep", "grpe", "grp"}
	result := FindSimilar("grep", candidates, 0)

	// 閾値0の場合、完全一致のみ
	if len(result) != 1 {
		t.Errorf("Expected 1 result with threshold 0, got %d: %v", len(result), result)
	}
	if result[0] != "grep" {
		t.Errorf("Expected 'grep' as only result, got %v", result)
	}
}

func TestFindSimilar_TypicalTypos(t *testing.T) {
	candidates := []string{"ls", "grep", "find", "cat", "chmod", "mkdir", "rm", "cp", "mv"}

	// "grpe" (typo for grep) should find "grep"
	result := FindSimilar("grpe", candidates, 2)
	found := false
	for _, r := range result {
		if r == "grep" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected to find 'grep' for typo 'grpe', got %v", result)
	}

	// "cta" (typo for cat) should find "cat"
	result = FindSimilar("cta", candidates, 2)
	found = false
	for _, r := range result {
		if r == "cat" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected to find 'cat' for typo 'cta', got %v", result)
	}
}

// --- 追加エッジケーステスト ---

// TestCalculateDistance_SingleCharacter tests single character strings
func TestCalculateDistance_SingleCharacter(t *testing.T) {
	// 同じ1文字
	if result := CalculateDistance("a", "a"); result != 0 {
		t.Errorf("Expected 0 for same single char, got %d", result)
	}

	// 異なる1文字
	if result := CalculateDistance("a", "b"); result != 1 {
		t.Errorf("Expected 1 for different single chars, got %d", result)
	}

	// 1文字 vs 空文字列
	if result := CalculateDistance("a", ""); result != 1 {
		t.Errorf("Expected 1 for single char to empty, got %d", result)
	}
}

// TestCalculateDistance_Unicode tests Unicode/Japanese character support
func TestCalculateDistance_Unicode(t *testing.T) {
	// 同じ日本語文字列
	if result := CalculateDistance("こんにちは", "こんにちは"); result != 0 {
		t.Errorf("Expected 0 for identical Japanese strings, got %d", result)
	}

	// 1文字違いの日本語
	if result := CalculateDistance("こんにちは", "こんばんは"); result != 2 {
		t.Errorf("Expected 2 for Japanese strings with 2 char diff, got %d", result)
	}

	// 日本語と空文字列
	if result := CalculateDistance("あいう", ""); result != 3 {
		t.Errorf("Expected 3 for 3-char Japanese to empty, got %d", result)
	}

	// 絵文字
	if result := CalculateDistance("👍", "👎"); result != 1 {
		t.Errorf("Expected 1 for different emoji, got %d", result)
	}
}

// TestCalculateDistance_SpecialCharacters tests special characters
func TestCalculateDistance_SpecialCharacters(t *testing.T) {
	testCases := []struct {
		s1       string
		s2       string
		expected int
	}{
		{"hello-world", "hello_world", 1},  // ハイフンとアンダースコア
		{"file.txt", "file.csv", 3},        // 拡張子の違い (t→c, x→s, t→v)
		{"path/to/file", "path/to/dir", 3}, // パスの一部が異なる
		{"a b c", "abc", 2},                // スペースの削除
		{"test\ttab", "test tab", 1},       // タブとスペース
	}

	for _, tc := range testCases {
		result := CalculateDistance(tc.s1, tc.s2)
		if result != tc.expected {
			t.Errorf("Expected %d for '%s' to '%s', got %d", tc.expected, tc.s1, tc.s2, result)
		}
	}
}

// TestCalculateDistance_LongStrings tests performance with longer strings
func TestCalculateDistance_LongStrings(t *testing.T) {
	// 長い同一文字列
	long1 := "abcdefghijklmnopqrstuvwxyz"
	if result := CalculateDistance(long1, long1); result != 0 {
		t.Errorf("Expected 0 for identical long strings, got %d", result)
	}

	// 長い文字列の1文字違い
	long2 := "abcdefghijklmnopqrstuvwxyzA"
	if result := CalculateDistance(long1, long2); result != 1 {
		t.Errorf("Expected 1 for long string with 1 char added, got %d", result)
	}

	// 完全に異なる長い文字列
	differentLong := "ZYXWVUTSRQPONMLKJIHGFEDCBA"
	result := CalculateDistance(long1, differentLong)
	if result != 26 {
		t.Errorf("Expected 26 for completely different 26-char strings, got %d", result)
	}
}

// TestFindSimilar_EmptyTarget tests FindSimilar with empty target string
func TestFindSimilar_EmptyTarget(t *testing.T) {
	candidates := []string{"a", "ab", "abc", "abcd"}
	// 空文字列から距離2以内は "a"(1), "ab"(2) のみ
	result := FindSimilar("", candidates, 2)

	if len(result) != 2 {
		t.Errorf("Expected 2 results for empty target with threshold 2, got %d: %v", len(result), result)
	}

	// "a" と "ab" が含まれているか確認
	hasA := false
	hasAB := false
	for _, r := range result {
		if r == "a" {
			hasA = true
		}
		if r == "ab" {
			hasAB = true
		}
	}
	if !hasA || !hasAB {
		t.Errorf("Expected 'a' and 'ab' in results, got %v", result)
	}
}

// TestFindSimilar_AllSimilar tests when all candidates are within threshold
func TestFindSimilar_AllSimilar(t *testing.T) {
	candidates := []string{"cat", "bat", "hat", "rat", "mat"}
	result := FindSimilar("cat", candidates, 1)

	// すべて距離1以内なので全て返される
	if len(result) != 5 {
		t.Errorf("Expected 5 results when all are similar, got %d: %v", len(result), result)
	}
}

// TestFindSimilar_NoneWithinThreshold tests when no candidates are within threshold
func TestFindSimilar_NoneWithinThreshold(t *testing.T) {
	candidates := []string{"completely", "different", "strings"}
	result := FindSimilar("xyz", candidates, 2)

	if len(result) != 0 {
		t.Errorf("Expected 0 results when none within threshold, got %d: %v", len(result), result)
	}
}

// TestCalculateDistance_Symmetry tests that distance is symmetric
func TestCalculateDistance_Symmetry(t *testing.T) {
	testCases := [][]string{
		{"hello", "hallo"},
		{"cat", "cats"},
		{"", "abc"},
		{"あいう", "あいえ"},
	}

	for _, tc := range testCases {
		d1 := CalculateDistance(tc[0], tc[1])
		d2 := CalculateDistance(tc[1], tc[0])
		if d1 != d2 {
			t.Errorf("Distance should be symmetric: d('%s','%s')=%d, d('%s','%s')=%d",
				tc[0], tc[1], d1, tc[1], tc[0], d2)
		}
	}
}
