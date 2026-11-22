package main

import (
	"fmt"
	"os"
	"path/filepath"

	"pdf-renamer/internal/extractor"
	"pdf-renamer/internal/metadata"
	"pdf-renamer/internal/naming"
	"pdf-renamer/internal/renamer"
	"pdf-renamer/internal/scanner"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: pdfrenamer <director-path>")
		os.Exit(1)
	}

	dir := os.Args[1]

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "Error: provided path is not a directory")
		os.Exit(1)
	}

	pdfFiles, err := scanner.Scan(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro scanning directory: %v\n", err)
		os.Exit(1)
	}

	if len(pdfFiles) == 0 {
		fmt.Println("No PDF files found.")
		return
	}

	fmt.Printf("Found %d PDF file(s):\n\n", len(pdfFiles))

	for i, file := range pdfFiles {
		fmt.Printf("[%d/%d] %s\n", i+1, len(pdfFiles), file)

		text, err := extractor.ExtractText(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, " Extraction failed: %v\n\n", err)
			continue
		}

		doc := metadata.Extract(text)

		newFilename := naming.Generate(doc, file)

		newPath, err := renamer.Rename(file, newFilename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Rename failed: %v\n\n", err)
			continue
		}

		if newPath == file {
			fmt.Println("  No changes required.")
			continue
		}

		fmt.Printf("  Renamed successfully:\n")
		fmt.Printf("  Old: %s\n", filepath.Base(file))
		fmt.Printf("  New: %s\n\n", filepath.Base(newPath))

		// fmt.Printf("  Type:    %s\n", doc.Type)
		// fmt.Printf("  Title:   %s\n", doc.Title)
		// fmt.Printf("  Authors: %s\n", doc.Authors)
		// fmt.Printf("  Year:    %s\n\n", doc.Year)
	}
}
