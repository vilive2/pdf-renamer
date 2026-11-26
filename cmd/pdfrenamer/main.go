package main

import (
	"fmt"
	"os"
	"path/filepath"

	"pdf-renamer/internal/pipeline"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: pdfrenamer <director-path>")
		return 1
	}

	dir := os.Args[1]

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "Error: provided path is not a directory")
		return 1
	}

	// Configure the concurrent pipeline.
	config := pipeline.Config{
		ExtractWorkers: 4,
		ProcessWorkers: 2,
		RenameWorkers:  1,

		PathBufferSize:    100,
		ContentBufferSize: 10,
		RenameBufferSize:  100,
	}

	p := pipeline.New(config)

	fmt.Println("Starting PDF Renamer...")
	fmt.Printf("Directory: %s\n", dir)
	fmt.Printf(
		"Workers: Extracte=%d, Process=%d, Rename=%d\n\n",
		config.ExtractWorkers,
		config.ProcessWorkers,
		config.RenameWorkers,
	)

	// Execute the concurrent pipeline.
	results, scanErr := p.Run(dir)

	// Display individual results.
	var succeeded int
	var failed int

	for _, result := range results {
		if result.Err != nil {
			failed++

			fmt.Printf(
				"[ERROR] %s: %v\n",
				filepath.Base(result.SourcePath),
				result.Err,
			)

			continue
		}

		succeeded++

		if filepath.Clean(result.SourcePath) == filepath.Clean(result.NewPath) {
			fmt.Printf(
				"[SKIPPED] %s (no changes required)\n",
				filepath.Base(result.SourcePath),
			)

			continue
		}

		fmt.Printf(
			"[RENAMED] %s -> %s\n",
			filepath.Base(result.SourcePath),
			filepath.Base(result.NewPath),
		)
	}

	// Display scanning errors, if any.
	if scanErr != nil {
		failed++
		fmt.Fprintf(os.Stderr, "\n[SCAN ERROR] %v\n", scanErr)
	}

	// Print summary.
	fmt.Println("\n========== Summary ==========")
	fmt.Printf("Successfully processed: %d\n", succeeded)
	fmt.Printf("Failed:                 %d\n", failed)
	fmt.Printf("Total results:          %d\n", len(results))

	if scanErr != nil || failed > 0 {
		return 1
	}

	return 0
}
