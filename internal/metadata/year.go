package metadata

import (
	"regexp"
	"strings"
)

var (
	yearPattern = regexp.MustCompile(`\b(?:19|20)\d{2}\b`)

	yearContextPattern = regexp.MustCompile(
		`(?i)copyright|published|publication|` +
			`©|all rights reserved|first edition`,
	)
)

func ExtractYear(text string) string {
	lines := strings.Split(text, "\n")

	// First, look for years with publication-related context.
	limit := len(lines)
	if limit > 100 {
		limit = 100
	}

	for _, line := range lines[:limit] {
		if !yearContextPattern.MatchString(line) {
			continue
		}

		year := yearPattern.FindString(line)
		if year != "" {
			return year
		}
	}

	// Fallback: look for a plausible year near the begining.
	limit = len(lines)
	if limit > 40 {
		limit = 40
	}

	for _, line := range lines[:limit] {
		line = strings.TrimSpace(line)

		year := yearPattern.FindString(line)
		if year != "" {
			return year
		}
	}

	return ""
}
