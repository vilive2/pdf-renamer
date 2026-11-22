package renamer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Rename renames a file without overwriting an existing destination.
// It returns the final destination path.
func Rename(sourcePath, newFilename string) (string, error) {
	dir := filepath.Dir(sourcePath)

	// Construct the destination path.
	destinationPath := filepath.Join(dir, newFilename)

	// Skip if source and destination are identical.
	if filepath.Clean(sourcePath) == filepath.Clean(destinationPath) {
		return sourcePath, nil
	}

	// Find an available destination filename.
	uniquePath, err := uniqueDestination(destinationPath)
	if err != nil {
		return "", err
	}

	// Rename the file.
	if err := os.Rename(sourcePath, uniquePath); err != nil {
		return "", fmt.Errorf("renaming file: %w", err)
	}

	return uniquePath, nil
}

// uniqueDestination finds an unused filename.
// If the filename exists, it appends a numeric suffix.
func uniqueDestination(destinationPath string) (string, error) {
	if _, err := os.Lstat(destinationPath); os.IsNotExist(err) {
		return destinationPath, nil
	} else if err != nil {
		return "", fmt.Errorf("checking destination: %w", err)
	}

	dir := filepath.Dir(destinationPath)
	ext := filepath.Ext(destinationPath)
	base := strings.TrimSuffix(filepath.Base(destinationPath), ext)

	for i := 1; ; i++ {
		filename := fmt.Sprintf("%s (%d)%s", base, i, ext)
		candidate := filepath.Join(dir, filename)

		_, err := os.Lstat(candidate)

		if os.IsNotExist(err) {
			return candidate, nil
		}

		if err != nil {
			return "", fmt.Errorf("checking candidate: %w", err)
		}
	}
}
