package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"pdf-renamer/internal/metadata"
)

const geminiEndpoint = "https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent"

type GeminiProvider struct {
	client   *Client
	endpoint string
	apiKey   string
}

func NewGeminiProvider(
	client *Client,
	apiKey string,
	model string,
) (*GeminiProvider, error) {
	if client == nil {
		return nil, fmt.Errorf("HTTP client cannot be nil")
	}

	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("Gemini API key cannot be empty")
	}

	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("Gemini model cannot be empty")
	}

	endpoint := fmt.Sprintf(
		geminiEndpoint,
		url.PathEscape(model),
	)

	return &GeminiProvider{
		client:   client,
		endpoint: endpoint,
		apiKey:   apiKey,
	}, nil
}

type geminiRequest struct {
	Contents         []geminiContent `json:"contents"`
	GenerationConfig struct {
		ResponseMimeType string         `json:"responseMimeType"`
		ResponseSchema   map[string]any `json:"responseSchema"`
		Temperature      float64        `json:"temperature"`
		MaxOutputTokens  int            `json:"maxOutputTokens"`
	} `json:"generationConfig"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func (p *GeminiProvider) Extract(text string) (metadata.Metadata, error) {
	var result metadata.Metadata

	if strings.TrimSpace(text) == "" {
		return result, fmt.Errorf("PDF text cannot be empty")
	}

	request := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						Text: buildMetadataPrompt(text),
					},
				},
			},
		},
	}

	request.GenerationConfig.ResponseMimeType = "application/json"
	request.GenerationConfig.Temperature = 0.1
	request.GenerationConfig.MaxOutputTokens = 256
	request.GenerationConfig.ResponseSchema = geminiMetadataSchema()

	var response geminiResponse

	headers := map[string]string{
		"x-goog-api-key": p.apiKey,
	}

	err := p.client.PostJSON(
		context.Background(),
		p.endpoint,
		headers,
		request,
		&response,
	)
	if err != nil {
		return result, fmt.Errorf("Gemini metadata request: %w", err)
	}

	if len(response.Candidates) == 0 {
		return result, fmt.Errorf("Gemini returned no candidates")
	}

	var responseText strings.Builder

	for _, part := range response.Candidates[0].Content.Parts {
		responseText.WriteString(part.Text)
	}

	if responseText.Len() == 0 {
		return result, fmt.Errorf("Gemini returned an empty response")
	}

	if err := decodeGeminiMetadata(responseText.String(), &result); err != nil {
		return metadata.Metadata{}, err
	}

	return result, nil
}

func buildMetadataPrompt(text string) string {
	return fmt.Sprintf(`
Extract bibliographic metadata from the following PDF text.

Return only metadata explicitly supported by the document.
Do not invent or guess missing information.

Rules:
- Title: the document's actual title.
- Authors: author names, separated by commas.
- Year: publication year, if identifiable.
- Type: choose exactly one of "Book", "Research Paper", or "Unknown".
- Use an empty string for missing title, authors, or year.
- If the document type cannot be determined, use "Unknown".

PDF text:
%s
`, text)
}

func geminiMetadataSchema() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"title": map[string]any{
				"type": "STRING",
			},
			"authors": map[string]any{
				"type": "STRING",
			},
			"year": map[string]any{
				"type": "STRING",
			},
			"type": map[string]any{
				"type": "STRING",
				"enum": []string{
					"Book",
					"Research Paper",
					"Unknown",
				},
			},
		},
		"required": []string{
			"title",
			"authors",
			"year",
			"type",
		},
	}
}

func decodeGeminiMetadata(
	responseText string,
	result *metadata.Metadata,
) error {
	var extracted struct {
		Title   string `json:"title"`
		Authors string `json:"authors"`
		Year    string `json:"year"`
		Type    string `json:"type"`
	}

	if err := json.Unmarshal([]byte(responseText), &extracted); err != nil {
		return fmt.Errorf("decoding Gemini metadata: %w", err)
	}

	extracted.Title = strings.TrimSpace(extracted.Title)
	extracted.Authors = strings.TrimSpace(extracted.Authors)
	extracted.Year = strings.TrimSpace(extracted.Year)
	extracted.Type = strings.TrimSpace(extracted.Type)

	if extracted.Title == "" {
		return fmt.Errorf("Gemini returned metadata without a title")
	}

	var documentType metadata.DocumentType

	switch extracted.Type {
	case string(metadata.Book):
		documentType = metadata.Book
	case string(metadata.ResearchPaper):
		documentType = metadata.ResearchPaper
	case string(metadata.Unknown):
		documentType = metadata.Unknown
	default:
		return fmt.Errorf("Gemini returned invalid document type: %q", extracted.Type)
	}

	*result = metadata.Metadata{
		Title:   extracted.Title,
		Authors: extracted.Authors,
		Year:    extracted.Year,
		Type:    documentType,
	}

	return nil
}
