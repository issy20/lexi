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
	// Fuzzy matching scores (lower than exact/substring to maintain priority)
	NameFuzzyMatch    = 3
	KeywordFuzzyMatch = 2
)

// FuzzyThreshold is the maximum edit distance for fuzzy matching
const FuzzyThreshold = 2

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
// Supports fuzzy matching for typos when no exact/substring match is found.
func calculateScore(cmd models.Command, keywords []string) int {
	totalScore := 0
	matchedKeywords := 0

	for _, kw := range keywords {
		kwLower := strings.ToLower(kw)
		keywordScore := 0
		hasExactOrSubstringMatch := false

		// Check name matches (exact/prefix/partial)
		nameLower := strings.ToLower(cmd.Name)
		if nameLower == kwLower {
			keywordScore += NameExactMatch
			hasExactOrSubstringMatch = true
		} else if strings.HasPrefix(nameLower, kwLower) {
			keywordScore += NamePrefixMatch
			hasExactOrSubstringMatch = true
		} else if strings.Contains(nameLower, kwLower) {
			keywordScore += NamePartialMatch
			hasExactOrSubstringMatch = true
		}

		// Check keywords matches (exact/partial)
		for _, cmdKw := range cmd.Keywords {
			cmdKwLower := strings.ToLower(cmdKw)
			if cmdKwLower == kwLower {
				keywordScore += KeywordExactMatch
				hasExactOrSubstringMatch = true
			} else if strings.Contains(cmdKwLower, kwLower) {
				keywordScore += KeywordPartial
				hasExactOrSubstringMatch = true
			}
		}

		// Check description match
		descLower := strings.ToLower(cmd.Description)
		if strings.Contains(descLower, kwLower) {
			keywordScore += DescriptionMatch
			hasExactOrSubstringMatch = true
		}

		// Fuzzy matching: only check if no exact/substring match was found
		if !hasExactOrSubstringMatch {
			fuzzyScore := calculateFuzzyScore(cmd, kwLower)
			keywordScore += fuzzyScore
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

// calculateFuzzyScore calculates fuzzy match score for a keyword against a command.
// It checks the command name and keywords for fuzzy matches.
func calculateFuzzyScore(cmd models.Command, kwLower string) int {
	score := 0

	// Check fuzzy match on name
	nameLower := strings.ToLower(cmd.Name)
	nameDistance := CalculateDistance(kwLower, nameLower)
	if nameDistance <= FuzzyThreshold {
		score += NameFuzzyMatch
	}

	// Check fuzzy match on keywords
	for _, cmdKw := range cmd.Keywords {
		cmdKwLower := strings.ToLower(cmdKw)
		kwDistance := CalculateDistance(kwLower, cmdKwLower)
		if kwDistance <= FuzzyThreshold {
			score += KeywordFuzzyMatch
			break // Only count one fuzzy keyword match
		}
	}

	return score
}
