package search

// CalculateDistance calculates the Levenshtein distance between two strings.
// The Levenshtein distance is the minimum number of single-character edits
// (insertions, deletions, or substitutions) required to change one string into the other.
func CalculateDistance(s1, s2 string) int {
	// Convert to runes for proper Unicode handling
	r1 := []rune(s1)
	r2 := []rune(s2)

	len1 := len(r1)
	len2 := len(r2)

	// Edge cases: if one string is empty, distance is the length of the other
	if len1 == 0 {
		return len2
	}
	if len2 == 0 {
		return len1
	}

	// Create two rows for dynamic programming (space optimization)
	// We only need the previous row and current row
	prevRow := make([]int, len2+1)
	currRow := make([]int, len2+1)

	// Initialize the first row (cost of transforming empty string to s2[0:j])
	for j := 0; j <= len2; j++ {
		prevRow[j] = j
	}

	// Fill in the matrix
	for i := 1; i <= len1; i++ {
		currRow[0] = i // Cost of deleting all characters from s1[0:i]

		for j := 1; j <= len2; j++ {
			cost := 0
			if r1[i-1] != r2[j-1] {
				cost = 1
			}

			// Minimum of:
			// 1. Delete from s1 (prevRow[j] + 1)
			// 2. Insert into s1 (currRow[j-1] + 1)
			// 3. Substitute (prevRow[j-1] + cost)
			currRow[j] = min(
				prevRow[j]+1,      // deletion
				currRow[j-1]+1,    // insertion
				prevRow[j-1]+cost, // substitution
			)
		}

		// Swap rows
		prevRow, currRow = currRow, prevRow
	}

	// The result is in prevRow[len2] after the final swap
	return prevRow[len2]
}

// min returns the minimum of three integers
func min(a, b, c int) int {
	if a <= b && a <= c {
		return a
	}
	if b <= c {
		return b
	}
	return c
}

// FindSimilar finds all candidates within the specified edit distance threshold
// from the target string. Returns a slice of similar strings.
func FindSimilar(target string, candidates []string, threshold int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	var results []string
	for _, candidate := range candidates {
		distance := CalculateDistance(target, candidate)
		if distance <= threshold {
			results = append(results, candidate)
		}
	}

	return results
}
