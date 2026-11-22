package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Scan returns all PDF files directly inside the given directory.
func Scan(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory: %w", err)
	}

	var pdfFiles []string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if strings.EqualFold(filepath.Ext(entry.Name()), ".pdf") {
			pdfFiles = append(
				pdfFiles,
				filepath.Join(dir, entry.Name()),
			)
		}
	}

	return pdfFiles, nil
}
