package metadata

import (
	"fmt"
	"strings"
)

type FallbackProvider struct {
	primary  Provider
	fallback Provider
}

func NewFallbackProvider(primary, fallback Provider) *FallbackProvider {
	return &FallbackProvider{
		primary:  primary,
		fallback: fallback,
	}
}

func (p *FallbackProvider) Extract(text string) (Metadata, error) {
	if p.primary != nil {
		doc, err := p.primary.Extract(text)

		if err == nil && isValidMetadata(doc) {
			return doc, nil
		}
	}

	if p.fallback == nil {
		return Metadata{}, fmt.Errorf("no fallback metadata provider configured")
	}

	return p.fallback.Extract(text)
}

func isValidMetadata(doc Metadata) bool {
	// A title is required for an API result to be accepted.
	return strings.TrimSpace(doc.Title) != ""
}
