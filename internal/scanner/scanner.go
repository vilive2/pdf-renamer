package scanner

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Stream reads directory entries in batches and sends PDF paths
// to the output channel.
//
// The caller is responsible for closing the output channel.
func Stream(dir string, output chan<- string) error {
	directory, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("opening directory: %w", err)
	}
	defer directory.Close()

	const batchSize = 100

	for {
		entries, err := directory.ReadDir(batchSize)

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			if strings.EqualFold(filepath.Ext(entry.Name()), ".pdf") {
				path := filepath.Join(dir, entry.Name())
				output <- path
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("reading directory entries: %w", err)
		}
	}

	return nil
}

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
