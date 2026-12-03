package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"pdf-renamer/internal/config"
	"pdf-renamer/internal/metadata"
	"pdf-renamer/internal/metadata/api"
	"pdf-renamer/internal/pipeline"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: pdfrenamer <directory-path>")
		return 1
	}

	dir := os.Args[1]

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error accessing directory: %v\n", err)
		return 1
	}

	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "Error: provided path is not a directory")
		return 1
	}

	// Load configuration from the current working directory.
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		return 1
	}

	metadataProvider, err := createMetadataProvider(cfg.Metadata)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing metadata provider: %v\n", err)
		return 1
	}

	// Map application configuration to pipeline configuration.
	pipelineConfig := pipeline.Config{
		ExtractWorkers: cfg.Workers.Extract,
		ProcessWorkers: cfg.Workers.Process,
		RenameWorkers:  cfg.Workers.Rename,

		PathBufferSize:    cfg.Buffers.Path,
		ContentBufferSize: cfg.Buffers.Content,
		RenameBufferSize:  cfg.Buffers.Rename,

		MaxPages: cfg.Extraction.MaxPages,
	}

	p := pipeline.New(pipelineConfig, metadataProvider)

	fmt.Println("Starting PDF Renamer...")
	fmt.Printf("Directory: %s\n", dir)
	fmt.Printf("Configuration: config.json\n")
	fmt.Printf(
		"Workers: Extract=%d, Process=%d, Rename=%d\n",
		pipelineConfig.ExtractWorkers,
		pipelineConfig.ProcessWorkers,
		pipelineConfig.RenameWorkers,
	)
	fmt.Printf(
		"Buffers: Path=%d, Content=%d, Rename=%d\n\n",
		pipelineConfig.PathBufferSize,
		pipelineConfig.ContentBufferSize,
		pipelineConfig.RenameBufferSize,
	)
	fmt.Printf("Maximum pages per PDF: %d\n", pipelineConfig.MaxPages)

	results, scanErr := p.Run(dir)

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
			fmt.Printf("[SKIPPED] %s (no changes required)\n",
				filepath.Base(result.SourcePath))
			continue
		}

		fmt.Printf("[RENAMED] %s -> %s\n",
			filepath.Base(result.SourcePath),
			filepath.Base(result.NewPath))
	}

	if scanErr != nil {
		failed++
		fmt.Fprintf(os.Stderr, "\n[SCAN ERROR] %v\n", scanErr)
	}

	fmt.Println("\n========== Summary ==========")
	fmt.Printf("Successfully processed: %d\n", succeeded)
	fmt.Printf("Failed:                 %d\n", failed)
	fmt.Printf("Total results:          %d\n", len(results))

	if scanErr != nil || failed > 0 {
		return 1
	}

	return 0
}

func createMetadataProvider(
	cfg config.MetadataConfig,
) (metadata.Provider, error) {
	heuristic := metadata.NewHeuristicProvider()

	if cfg.Provider == "heuristic" {
		return heuristic, nil
	}

	var apiKey string

	switch cfg.Provider {
	case "gemini":
		apiKey = os.Getenv("GEMINI_API_KEY")
	case "openai":
		apiKey = os.Getenv("OPENAI_API_KEY")
	default:
		return nil, fmt.Errorf("unsupported metadata provider: %s", cfg.Provider)
	}

	// Missing credentials should not prevent PDF processing.
	if apiKey == "" {
		fmt.Fprintf(
			os.Stderr,
			"Warning: API key for %s is missing. Using heuristic extraction.\n",
			cfg.Provider,
		)
		return heuristic, nil
	}

	client, err := api.NewClient(
		time.Duration(cfg.API.TimeoutSeconds) * time.Second,
	)
	if err != nil {
		return nil, err
	}

	var apiProvider metadata.Provider

	switch cfg.Provider {
	case "gemini":
		apiProvider, err = api.NewGeminiProvider(
			client,
			apiKey,
			cfg.API.Model,
		)
	case "openai":
		apiProvider, err = api.NewOpenAIProvider(
			client,
			apiKey,
			cfg.API.Model,
		)
	}

	if err != nil {
		return nil, err
	}

	return metadata.NewFallbackProvider(apiProvider, heuristic), nil
}
