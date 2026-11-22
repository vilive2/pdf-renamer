package extractor

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const extractionTimeout = 30 * time.Second

func ExtractText(pdfPath string) (string, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		extractionTimeout,
	)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"pdftotext",
		"-enc",
		"UTF-8",
		pdfPath,
		"-",
	)

	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf(
				"PDF extraction timed out: %s",
				pdfPath,
			)
		}

		if _, ok := err.(*exec.Error); ok {
			return "", fmt.Errorf(
				"pdftotext is unavailable: %w",
				err,
			)
		}

		return "", fmt.Errorf(
			"failed to extract text from %s: %w",
			pdfPath,
			err,
		)
	}

	text := strings.TrimSpace(string(output))

	if text == "" {
		return "", fmt.Errorf(
			"no selectable text found in PDF: %s",
			pdfPath,
		)
	}

	return text, nil
}
