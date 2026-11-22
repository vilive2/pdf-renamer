package metadata

import (
	"regexp"
	"strings"
)

var (
	abstractPattern = regexp.MustCompile(`(?i)^abstract\b`)
	keywordsPattern = regexp.MustCompile(`(?i)^keywords?\b`)
)

func ExtractTitle(text string) string {
	lines := strings.Split(text, "\n")

	var candidates []string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// Stop when we reach typical paper sections.
		if abstractPattern.MatchString(line) || keywordsPattern.MatchString(line) {
			break
		}

		// Ignore very short lines.
		if len([]rune(line)) < 5 {
			continue
		}

		// Ignore lines that are likely page numbers.
		if regexp.MustCompile(`^\d+$`).MatchString(line) {
			continue
		}

		candidates = append(candidates, line)

		// Avoid scanning too far.
		if len(candidates) >= 5 {
			break
		}
	}

	if len(candidates) == 0 {
		return ""
	}

	// Better logic later
	return cleanTitle(candidates[0])
}

func cleanTitle(title string) string {
	title = strings.TrimSpace(title)
	title = strings.Trim(title, "\"'")

	return strings.Join(strings.Fields(title), " ")
}
