package parser

import (
	"regexp"
	"sort"
	"strings"
)

// epycPattern matches AMD EPYC model numbers like "EPYC 7551", "EPYC 7742", "EPYC 9654", "EPYC 73F3", "EPYC 7573X", "EPYC 7H12", "EPYC 7B12"
var epycPattern = regexp.MustCompile(`(?i)EPYC\s*(\d[A-Z0-9]{2,5})`)

// xeonPattern matches Intel Xeon Scalable model numbers like "Xeon Gold 6148", "Xeon Platinum 8280", "Xeon Silver 4314"
// It captures the tier prefix (Bronze/Silver/Gold/Platinum) and the model number together.
var xeonPattern = regexp.MustCompile(`(?i)Xeon\s+(Bronze|Silver|Gold|Platinum)\s+(\d{4}[A-Z0-9+]*)`)

// ExtractEPYCModels finds all unique AMD EPYC model identifiers in the given HTML text.
// Returns a sorted slice of model strings (e.g., ["7551", "7742"]).
func ExtractEPYCModels(html string) []string {
	matches := epycPattern.FindAllStringSubmatch(html, -1)
	seen := make(map[string]bool)
	var models []string

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		model := strings.ToUpper(match[1])
		if !seen[model] {
			seen[model] = true
			models = append(models, model)
		}
	}

	sort.Strings(models)
	return models
}

// ExtractXeonModels finds all unique Intel Xeon Scalable model identifiers in the given HTML text.
// Returns a sorted slice of model strings including tier prefix (e.g., ["Gold 6148", "Platinum 8280"]).
func ExtractXeonModels(html string) []string {
	matches := xeonPattern.FindAllStringSubmatch(html, -1)
	seen := make(map[string]bool)
	var models []string

	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		// Capitalize tier, preserve model number case
		tier := strings.Title(strings.ToLower(match[1]))
		number := strings.ToUpper(match[2])
		// Handle + suffix (keep as-is from original)
		if strings.HasSuffix(match[2], "+") {
			number = strings.ToUpper(match[2][:len(match[2])-1]) + "+"
		}
		model := tier + " " + number
		if !seen[model] {
			seen[model] = true
			models = append(models, model)
		}
	}

	sort.Strings(models)
	return models
}
