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
	"net"
	"net/http"
	"os"
	"strconv"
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
	// MaxTokens caps one completion so a runaway generation fails fast instead of
	// burning the provider's maximum (0 = DefaultMaxTokens).
	MaxTokens int
}

// DefaultMaxTokens bounds one completion. Complete plans observed on the corpus use
// 5k-25k completion tokens; a few first-pass generations ran to 65,536 without valid JSON.
const DefaultMaxTokens = 32768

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
	timeout := DefaultTimeout
	if v := strings.TrimSpace(os.Getenv("FIREWORKS_TIMEOUT_SECONDS")); v != "" {
		secs, err := strconv.Atoi(v)
		if err != nil || secs <= 0 {
			return Config{}, fmt.Errorf("invalid FIREWORKS_TIMEOUT_SECONDS %q", v)
		}
		timeout = time.Duration(secs) * time.Second
	}
	maxTokens := DefaultMaxTokens
	if v := strings.TrimSpace(os.Getenv("FIREWORKS_MAX_TOKENS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("invalid FIREWORKS_MAX_TOKENS %q", v)
		}
		maxTokens = n
	}
	return Config{
		APIKey:    key,
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Model:     model,
		Timeout:   timeout,
		MaxTokens: maxTokens,
	}, nil
}

// DefaultTimeout bounds one chat completion. Full plans (baseline invariants plus
// change-specific checks) can take several minutes of generation on open-weights models.
const DefaultTimeout = 300 * time.Second

// Client calls the Fireworks OpenAI-compatible chat completions API.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient constructs a Nexus API client.
func NewClient(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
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
	MaxTokens   int       `json:"max_tokens,omitempty"`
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

func (c *Client) maxTokens() int {
	if c.cfg.MaxTokens > 0 {
		return c.cfg.MaxTokens
	}
	return DefaultMaxTokens
}

// Model returns the model identifier requested from Fireworks.
func (c *Client) Model() string { return c.cfg.Model }

// WithModel returns a client sharing this configuration but requesting another model,
// so several Nexus models can be queried in parallel.
func (c *Client) WithModel(model string) *Client {
	cfg := c.cfg
	cfg.Model = model
	return &Client{cfg: cfg, http: c.http}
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
		MaxTokens:   c.maxTokens(),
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
	if err != nil && isTimeout(err) && ctx.Err() == nil {
		// One retry for a slow generation; the request is idempotent (temperature 0).
		retry, rerr := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
		if rerr != nil {
			return "", schema.NexusUsage{}, fmt.Errorf("create retry request: %w", rerr)
		}
		retry.Header = req.Header.Clone()
		resp, err = c.http.Do(retry)
	}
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

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
