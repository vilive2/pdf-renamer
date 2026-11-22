package metadata

import (
	"regexp"
	"strings"
)

var (
	authorExcludePattern = regexp.MustCompile(
		`(?i)abstract|keywords?|university|department|institute|` +
			`proceedings|journal|volume|copyright|isbn|` +
			`arxiv|doi|www\.|http|@`,
	)

	authorWordPattern = regexp.MustCompile(
		`^[\p{L}][\p{L}'’.-]*$`,
	)
)

func ExtractAuthors(text string) string {
	lines := strings.Split(text, "\n")

	var candidates []string

	firstNonEmpty := true

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		if abstractPattern.MatchString(line) {
			break
		}

		// Skip the first non-empty line (usually the title).
		if firstNonEmpty {
			firstNonEmpty = false
			continue
		}

		if authorExcludePattern.MatchString(line) {
			continue
		}

		if isPossibleAuthor(line) {
			candidates = append(candidates, line)
		}

		if len(candidates) >= 2 {
			break
		}
	}

	if len(candidates) == 0 {
		return ""
	}

	return cleanAuthors(candidates[0])
}

func isPossibleAuthor(line string) bool {
	if len([]rune(line)) > 150 {
		return false
	}

	words := strings.Fields(line)

	if len(words) < 2 || len(words) > 15 {
		return false
	}

	// Reject lines containing numbers.
	for _, r := range line {
		if r >= '0' && r <= '9' {
			return false
		}
	}

	// Require at least two name-like words.
	nameWords := 0

	for _, word := range words {
		word = strings.Trim(word, ",;()[]{}")

		if authorWordPattern.MatchString(word) {
			nameWords++
		}
	}

	return nameWords >= 2
}

func cleanAuthors(authors string) string {
	authors = strings.TrimSpace(authors)
	authors = strings.Trim(authors, ",;")

	return strings.Join(strings.Fields(authors), " ")
}
