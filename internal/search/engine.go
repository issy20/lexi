package search

import (
	"sort"
	"strings"

	"github.com/issy20/lexi/internal/models"
)

// Scoring weights
const (
	NameExactMatch    = 100
	NamePrefixMatch   = 50
	NamePartialMatch  = 20
	KeywordExactMatch = 40
	KeywordPartial    = 10
	DescriptionMatch  = 5
)

// SearchResult represents a command with its search relevance score.
type SearchResult struct {
	Command models.Command
	Score   int
}

// Search searches for commands matching the given keywords.
// It returns results sorted by score in descending order.
// Multiple keywords are treated as AND search (all must match).
func Search(commands []models.Command, keywords []string) []SearchResult {
	var results []SearchResult

	for _, cmd := range commands {
		score := calculateScore(cmd, keywords)
		if score > 0 {
			results = append(results, SearchResult{
				Command: cmd,
				Score:   score,
			})
		}
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

// calculateScore calculates the relevance score for a command based on keywords.
// Returns 0 if not all keywords match (AND search requirement).
func calculateScore(cmd models.Command, keywords []string) int {
	totalScore := 0
	matchedKeywords := 0

	for _, kw := range keywords {
		kwLower := strings.ToLower(kw)
		keywordScore := 0

		// Check name matches
		nameLower := strings.ToLower(cmd.Name)
		if nameLower == kwLower {
			keywordScore += NameExactMatch
		} else if strings.HasPrefix(nameLower, kwLower) {
			keywordScore += NamePrefixMatch
		} else if strings.Contains(nameLower, kwLower) {
			keywordScore += NamePartialMatch
		}

		// Check keywords matches
		for _, cmdKw := range cmd.Keywords {
			cmdKwLower := strings.ToLower(cmdKw)
			if cmdKwLower == kwLower {
				keywordScore += KeywordExactMatch
			} else if strings.Contains(cmdKwLower, kwLower) {
				keywordScore += KeywordPartial
			}
		}

		// Check description match
		descLower := strings.ToLower(cmd.Description)
		if strings.Contains(descLower, kwLower) {
			keywordScore += DescriptionMatch
		}

		if keywordScore > 0 {
			matchedKeywords++
			totalScore += keywordScore
		}
	}

	// AND search: all keywords must match
	if matchedKeywords != len(keywords) {
		return 0
	}

	return totalScore
}
