package api

import (
	"context"
	"fmt"
	"strings"

	"pdf-renamer/internal/metadata"
)

const openAIEndpoint = "https://api.openai.com/v1/responses"

type OpenAIProvider struct {
	client   *Client
	apiKey   string
	model    string
	endpoint string
}

func NewOpenAIProvider(
	client *Client,
	apiKey string,
	model string,
) (*OpenAIProvider, error) {
	if client == nil {
		return nil, fmt.Errorf("HTTP client cannot be nil")
	}

	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("OpenAI API key cannot be empty")
	}

	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("OpenAI model cannot be empty")
	}

	return &OpenAIProvider{
		client:   client,
		apiKey:   apiKey,
		model:    model,
		endpoint: openAIEndpoint,
	}, nil
}

type openAIRequest struct {
	Model           string `json:"model"`
	Input           string `json:"input"`
	MaxOutputTokens int    `json:"max_output_tokens"`
	Text            struct {
		Format struct {
			Type   string         `json:"type"`
			Name   string         `json:"name"`
			Strict bool           `json:"strict"`
			Schema map[string]any `json:"schema"`
		} `json:"format"`
	} `json:"text"`
}

type openAIResponse struct {
	Status string `json:"status"`
	Output []struct {
		Type    string `json:"type"`
		Content []struct {
			Type    string `json:"type"`
			Text    string `json:"text"`
			Refusal string `json:"refusal"`
		} `json:"content"`
	} `json:"output"`
}

func (p *OpenAIProvider) Extract(text string) (metadata.Metadata, error) {
	var result metadata.Metadata

	if strings.TrimSpace(text) == "" {
		return result, fmt.Errorf("PDF text cannot be empty")
	}

	request := openAIRequest{
		Model:           p.model,
		Input:           buildMetadataPrompt(text),
		MaxOutputTokens: 256,
	}

	request.Text.Format.Type = "json_schema"
	request.Text.Format.Name = "pdf_metadata"
	request.Text.Format.Strict = true
	request.Text.Format.Schema = openAIMetadataSchema()

	headers := map[string]string{
		"Authorization": "Bearer " + p.apiKey,
	}

	var response openAIResponse

	err := p.client.PostJSON(
		context.Background(),
		p.endpoint,
		headers,
		request,
		&response,
	)
	if err != nil {
		return result, fmt.Errorf("OpenAI metadata request: %w", err)
	}

	if response.Status != "completed" {
		return result, fmt.Errorf(
			"OpenAI response was not completed: %s",
			response.Status,
		)
	}

	var responseText string

	for _, item := range response.Output {
		if item.Type != "message" {
			continue
		}

		for _, content := range item.Content {
			if content.Type == "refusal" {
				return result, fmt.Errorf(
					"OpenAI refused metadata extraction: %s",
					content.Refusal,
				)
			}

			if content.Type == "output_text" {
				responseText += content.Text
			}
		}
	}

	if strings.TrimSpace(responseText) == "" {
		return result, fmt.Errorf("OpenAI returned empty metadata")
	}

	if err := decodeOpenAIMetadata(responseText, &result); err != nil {
		return metadata.Metadata{}, err
	}

	return result, nil
}

func openAIMetadataSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{
				"type": "string",
			},
			"authors": map[string]any{
				"type": "string",
			},
			"year": map[string]any{
				"type": "string",
			},
			"type": map[string]any{
				"type": "string",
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
		"additionalProperties": false,
	}
}

func decodeOpenAIMetadata(
	responseText string,
	result *metadata.Metadata,
) error {
	return decodeGeminiMetadata(responseText, result)
}
