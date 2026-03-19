package parser

import (
	"regexp"
	"sort"
	"strings"
)

// epycPattern matches AMD EPYC model numbers like "EPYC 7551", "EPYC 7742", "EPYC 9654", "EPYC 73F3", "EPYC 7573X", "EPYC 7H12"
var epycPattern = regexp.MustCompile(`(?i)EPYC\s*(\d{2,4}[A-Z0-9]{0,3})`)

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
