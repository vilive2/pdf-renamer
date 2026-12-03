package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Workers    WorkerConfig     `json:"workers"`
	Buffers    BufferConfig     `json:"buffers"`
	Extraction ExtractionConfig `json:"extraction"`
	Metadata   MetadataConfig   `json:"metadata"`
}

type ExtractionConfig struct {
	MaxPages int `json:"max_pages"`
}

type WorkerConfig struct {
	Extract int `json:"extract"`
	Process int `json:"process"`
	Rename  int `json:"rename"`
}

type BufferConfig struct {
	Path    int `json:"path"`
	Content int `json:"content"`
	Rename  int `json:"rename"`
}

type MetadataConfig struct {
	Provider string    `json:"provider"`
	API      APIConfig `json:"api"`
}

type APIConfig struct {
	Model          string `json:"model"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("reading config file: %w", err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parsing config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.Extraction.MaxPages <= 0 {
		return fmt.Errorf("extraction.max_pages must be greater than zero")
	}

	if c.Workers.Extract <= 0 {
		return fmt.Errorf("workers.extract must be greater than zero")
	}

	if c.Workers.Process <= 0 {
		return fmt.Errorf("workers.process must be greater than zero")
	}

	if c.Workers.Rename <= 0 {
		return fmt.Errorf("workers.rename must be greater than zero")
	}

	if c.Buffers.Path <= 0 {
		return fmt.Errorf("buffers.path must be greater than zero")
	}

	if c.Buffers.Content <= 0 {
		return fmt.Errorf("buffers.content must be greater than zero")
	}

	if c.Buffers.Rename <= 0 {
		return fmt.Errorf("buffers.rename must be greater than zero")
	}

	switch c.Metadata.Provider {
	case "heuristic":
		// No API configuration required.

	case "gemini", "openai":
		if c.Metadata.API.Model == "" {
			return fmt.Errorf("metadata.api.model is required for provider %q",
				c.Metadata.Provider)
		}

		if c.Metadata.API.TimeoutSeconds <= 0 {
			return fmt.Errorf("metadata.api.timeout_seconds must be greater than zero")
		}

	default:
		return fmt.Errorf(
			"unsupported metadata provider %q: use heuristic, gemini, or openai",
			c.Metadata.Provider,
		)
	}

	return nil
}
