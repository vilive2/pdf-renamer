package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Workers WorkerConfig `json:"workers"`
	Buffers BufferConfig `json:"buffers"`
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

	return nil
}
