package naming

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"pdf-renamer/internal/metadata"
)

const maxFilenameLength = 180

var (
	invalidChars   = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	multipleSpaces = regexp.MustCompile(`\s+`)
	multipleDashes = regexp.MustCompile(`-+`)
)

// Generate creates a consistent filename from document metadata.
func Generate(doc metadata.Metadata, originalPath string) string {
	var parts []string

	if doc.Year != "" {
		parts = append(parts, doc.Year)
	} else {
		parts = append(parts, "Unknown")
	}

	if doc.Title != "" {
		parts = append(parts, doc.Title)
	}

	if doc.Authors != "" {
		parts = append(parts, doc.Authors)
	}

	// If all metadata fields are missing, preserve original filename.
	if doc.Title == "" && doc.Authors == "" && doc.Year == "" {
		return filepath.Base(originalPath)
	}

	filename := strings.Join(parts, " - ")

	filename = Sanitize(filename)

	// Account for the .pdf extension.
	maxBaseLength := maxFilenameLength - len(".pdf")

	if len([]rune(filename)) > maxBaseLength {
		runes := []rune(filename)
		filename = string(runes[:maxBaseLength])
		filename = strings.TrimRight(filename, " .-_")
	}

	return filename + ".pdf"
}

// Sanitize removes characters that are invalid or undesirable in filenames.
func Sanitize(filename string) string {
	filename = strings.TrimSpace(filename)

	filename = invalidChars.ReplaceAllString(filename, "")

	filename = strings.ReplaceAll(filename, "\n", " ")
	filename = strings.ReplaceAll(filename, "\r", " ")

	filename = multipleSpaces.ReplaceAllString(filename, " ")
	filename = multipleDashes.ReplaceAllString(filename, "-")

	filename = strings.TrimSpace(filename)
	filename = strings.Trim(filename, ". ")

	// Avoid Windows reserved filenames.
	if isReservedName(filename) {
		filename = "_" + filename
	}

	return filename
}

func isReservedName(name string) bool {
	name = strings.ToUpper(name)

	reserved := map[string]bool{
		"CON": true,
		"PRN": true,
		"AUX": true,
		"NUL": true,
	}

	if reserved[name] {
		return true
	}

	if len(name) == 4 &&
		(name[:3] == "COM" || name[:3] == "LPT") {
		last := rune(name[3])
		return last >= '1' && last <= '9'
	}

	return false
}

// Keep unicode imported for future filename normalization if needed.
var _ = unicode.IsLetter
