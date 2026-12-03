package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxResponseSize = 1 << 20 // 1 MB

type Client struct {
	httpClient *http.Client
}

func NewClient(timeout time.Duration) (*Client, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("HTTP timeout must be greater than zero")
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (c *Client) PostJSON(
	ctx context.Context,
	endpoint string,
	headers map[string]string,
	requestBody any,
	responseBody any,
) error {
	if endpoint == "" {
		return fmt.Errorf("API endpoint cannot be empty")
	}

	if responseBody == nil {
		return fmt.Errorf("response body target cannot be nil")
	}

	// Serialize request body.
	data, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("encoding API request: %w", err)
	}

	// Create HTTP request.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(data),
	)
	if err != nil {
		return fmt.Errorf("creating API request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Execute HTTP request.
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending API request: %w", err)
	}
	defer resp.Body.Close()

	// Read a bounded response body.
	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxResponseSize+1),
	)
	if err != nil {
		return fmt.Errorf("reading API response: %w", err)
	}

	if len(body) > maxResponseSize {
		return fmt.Errorf("API response exceeds maximum size of %d bytes", maxResponseSize)
	}

	// Check HTTP status.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"API returned HTTP %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	// Deserialize response.
	if err := json.Unmarshal(body, responseBody); err != nil {
		return fmt.Errorf("decoding API response: %w", err)
	}

	return nil
}
