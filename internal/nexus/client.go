// Package nexus provides a minimal OpenAI-compatible HTTP client targeting
// Fireworks AI / Fireworks Nexus inference endpoints.
package nexus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gokunguru/changetwin/internal/schema"
)

const DefaultBaseURL = "https://api.fireworks.ai/inference/v1"

// APIError preserves the provider HTTP status for controlled retry handling.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("fireworks API error (%d): %s", e.StatusCode, e.Message)
}

// IsRateLimit reports whether err is a Fireworks HTTP 429 response.
func IsRateLimit(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests
}

// Config configures the Fireworks Nexus client from environment or explicit options.
type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

// ConfigFromEnv loads Nexus settings from environment variables.
func ConfigFromEnv() (Config, error) {
	key := strings.TrimSpace(os.Getenv("FIREWORKS_API_KEY"))
	if key == "" {
		return Config{}, errors.New("missing FIREWORKS_API_KEY")
	}
	baseURL := strings.TrimSpace(os.Getenv("FIREWORKS_BASE_URL"))
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	model := strings.TrimSpace(os.Getenv("FIREWORKS_MODEL"))
	if model == "" {
		model = "auto"
	}
	return Config{
		APIKey:  key,
		BaseURL: strings.TrimRight(baseURL, "/"),
		Model:   model,
		Timeout: 45 * time.Second,
	}, nil
}

// Client calls the Fireworks OpenAI-compatible chat completions API.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient constructs a Nexus API client.
func NewClient(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: timeout},
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

type chatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		TotalTokens         int `json:"total_tokens"`
		CachedTokens        int `json:"cached_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Complete sends a prompt and returns the assistant message content.
func (c *Client) Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	content, _, err := c.CompleteWithUsage(ctx, systemPrompt, userPrompt)
	return content, err
}

// CompleteWithUsage sends a prompt and returns both the assistant content and
// provider-reported routing/token metadata.
func (c *Client) CompleteWithUsage(ctx context.Context, systemPrompt, userPrompt string) (string, schema.NexusUsage, error) {
	payload := chatRequest{
		Model: c.cfg.Model,
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return "", schema.NexusUsage{}, &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
	}

	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil {
		return "", schema.NexusUsage{}, fmt.Errorf("fireworks API returned error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", schema.NexusUsage{}, errors.New("fireworks API returned empty choices")
	}
	cached := parsed.Usage.PromptTokensDetails.CachedTokens
	if cached == 0 {
		cached = parsed.Usage.CachedTokens
	}
	usage := schema.NexusUsage{
		ResolvedModel:    parsed.Model,
		PromptTokens:     parsed.Usage.PromptTokens,
		CompletionTokens: parsed.Usage.CompletionTokens,
		CachedTokens:     cached,
		TotalTokens:      parsed.Usage.TotalTokens,
	}
	return parsed.Choices[0].Message.Content, usage, nil
}
