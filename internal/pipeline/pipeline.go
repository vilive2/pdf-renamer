package pipeline

import (
	"fmt"
	"path/filepath"
	"sync"

	"pdf-renamer/internal/extractor"
	"pdf-renamer/internal/metadata"
	"pdf-renamer/internal/naming"
	"pdf-renamer/internal/renamer"
	"pdf-renamer/internal/scanner"
)

// PDFContent carries the original PDF path and its extracted text.
type PDFContent struct {
	Path string
	Text string
}

// RenameJob carries the original path and the generated filename.
type RenameJob struct {
	SourcePath  string
	NewFilename string
}

// Result represents the outcome of processing one PDF.
type Result struct {
	SourcePath string
	NewPath    string
	Err        error
}

// Config controls the number of workers and channel capacities.
type Config struct {
	ExtractWorkers int
	ProcessWorkers int
	RenameWorkers  int

	PathBufferSize    int
	ContentBufferSize int
	RenameBufferSize  int

	MaxPages int
}

// Pipeline holds the channels connecting all processing stages.
type Pipeline struct {
	config Config

	metadataProvider metadata.Provider

	pathBuffer    chan string
	contentBuffer chan PDFContent
	renameBuffer  chan RenameJob
	resultBuffer  chan Result
}

// New creates a pipeline with the supplied configuration.
func New(config Config, provider metadata.Provider) *Pipeline {
	if config.ExtractWorkers <= 0 {
		config.ExtractWorkers = 4
	}

	if config.ProcessWorkers <= 0 {
		config.ProcessWorkers = 2
	}

	if config.RenameWorkers <= 0 {
		config.RenameWorkers = 1
	}

	if config.PathBufferSize <= 0 {
		config.PathBufferSize = 100
	}

	if config.ContentBufferSize <= 0 {
		config.ContentBufferSize = 10
	}

	if config.RenameBufferSize <= 0 {
		config.RenameBufferSize = 100
	}

	return &Pipeline{
		config:           config,
		metadataProvider: provider,
		pathBuffer:       make(chan string, config.PathBufferSize),
		contentBuffer:    make(chan PDFContent, config.ContentBufferSize),
		renameBuffer:     make(chan RenameJob, config.RenameBufferSize),
		resultBuffer:     make(chan Result, config.RenameBufferSize),
	}
}

// Scan produces PDF paths and sends them to pathBuffer.
// It closes pathBuffer when scanning is complete.
func (p *Pipeline) scan(dir string) error {
	defer close(p.pathBuffer)

	if err := scanner.Stream(dir, p.pathBuffer); err != nil {
		return fmt.Errorf("scanning directory: %w", err)
	}

	return nil
}

// extractWorker consumes PDF paths, extracts their text,
// and sends the results to contentBuffer.
func (p *Pipeline) extractWorker() {
	for path := range p.pathBuffer {
		text, err := extractor.ExtractText(path, p.config.MaxPages)

		if err != nil {
			p.resultBuffer <- Result{
				SourcePath: path,
				Err:        fmt.Errorf("extracting PDF text: %w", err),
			}
			continue
		}

		p.contentBuffer <- PDFContent{
			Path: path,
			Text: text,
		}
	}
}

// startExtractors starts the configured number of extraction workers.
// It closes contentBuffer after all workers have finished.
func (p *Pipeline) startExtractors() {
	var wg sync.WaitGroup

	for i := 0; i < p.config.ExtractWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			p.extractWorker()
		}()
	}

	go func() {
		wg.Wait()
		close(p.contentBuffer)
	}()
}

// processWorker consumes extracted PDF content,
// generates metadata, and prepares rename jobs.
func (p *Pipeline) processWorker() {
	for content := range p.contentBuffer {
		doc, err := p.metadataProvider.Extract(content.Text)
		if err != nil {
			p.resultBuffer <- Result{
				SourcePath: content.Path,
				Err:        fmt.Errorf("extracting metadata: %w", err),
			}
			continue
		}

		newFilename := naming.Generate(doc, content.Path)

		p.renameBuffer <- RenameJob{
			SourcePath:  content.Path,
			NewFilename: newFilename,
		}
	}
}

// startProcessors starts the configured number of processing workers.
// It closes renameBuffer after all workers have finished.
func (p *Pipeline) startProcessors() {
	var wg sync.WaitGroup

	for i := 0; i < p.config.ProcessWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			p.processWorker()
		}()
	}

	go func() {
		wg.Wait()
		close(p.renameBuffer)
	}()
}

// renamerWorker consumes rename jobs, safely renames PDFs,
// and sends the outcome to resultBuffer.
func (p *Pipeline) renamerWorker() {
	for job := range p.renameBuffer {
		newPath, err := renamer.Rename(
			job.SourcePath,
			job.NewFilename,
		)

		result := Result{
			SourcePath: job.SourcePath,
			NewPath:    newPath,
			Err:        err,
		}

		if err == nil && filepath.Clean(newPath) == filepath.Clean(job.SourcePath) {
			result.NewPath = job.SourcePath
		}

		p.resultBuffer <- result
	}
}

// startRenamers starts the configured number of renaming workers.
// It closes resultBuffer after all workers have finished.
func (p *Pipeline) startRenamers() {
	var wg sync.WaitGroup

	for i := 0; i < p.config.RenameWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			p.renamerWorker()
		}()
	}

	go func() {
		wg.Wait()
		close(p.resultBuffer)
	}()
}

// Run starts the complete PDF processing pipeline and collects results.
func (p *Pipeline) Run(dir string) ([]Result, error) {
	// Start downstream stages before upstream producers.
	p.startExtractors()

	p.startProcessors()

	p.startRenamers()

	// Start scanning after all consumers are ready.
	scanErrors := make(chan error, 1)

	go func() {
		scanErrors <- p.scan(dir)
		close(scanErrors)
	}()

	// Collect results while workers are running.
	var results []Result

	for result := range p.resultBuffer {
		results = append(results, result)
	}

	// Retrieve the directory scanning error.
	scanErr := <-scanErrors

	return results, scanErr
}
