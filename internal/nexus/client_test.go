package nexus

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("FIREWORKS_API_KEY", "  test-key  ")
	t.Setenv("FIREWORKS_BASE_URL", " https://example.test/v1/ ")
	t.Setenv("FIREWORKS_MODEL", "  ")
	cfg, err := ConfigFromEnv()
	if err != nil {
		t.Fatalf("ConfigFromEnv failed: %v", err)
	}
	if cfg.APIKey != "test-key" || cfg.BaseURL != "https://example.test/v1" || cfg.Model != "auto" || cfg.Timeout != 45*time.Second {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	t.Setenv("FIREWORKS_API_KEY", "")
	if _, err := ConfigFromEnv(); err == nil || !strings.Contains(err.Error(), "FIREWORKS_API_KEY") {
		t.Fatalf("expected missing-key error, got %v", err)
	}
}

func TestCompleteWithUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Method != http.MethodPost {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("missing request headers: %+v", r.Header)
		}
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.Model != "auto" || len(req.Messages) != 2 || req.Messages[1].Content != "user" {
			t.Errorf("unexpected request payload: %+v", req)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"accounts/fireworks/models/test-model","choices":[{"message":{"role":"assistant","content":"pong"}}],"usage":{"prompt_tokens":120,"completion_tokens":7,"total_tokens":127,"prompt_tokens_details":{"cached_tokens":80}}}`))
	}))
	defer server.Close()

	client := NewClient(Config{APIKey: "test-key", BaseURL: server.URL + "/v1", Model: "auto"})
	content, usage, err := client.CompleteWithUsage(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("CompleteWithUsage failed: %v", err)
	}
	if content != "pong" || usage.ResolvedModel != "accounts/fireworks/models/test-model" || usage.PromptTokens != 120 || usage.CompletionTokens != 7 || usage.CachedTokens != 80 || usage.TotalTokens != 127 {
		t.Fatalf("unexpected response: content=%q usage=%+v", content, usage)
	}
}

func TestCompleteWithUsageTopLevelCachedTokens(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"model":"resolved","choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":2,"cached_tokens":4}}`))
	}))
	defer server.Close()
	client := NewClient(Config{BaseURL: server.URL, Model: "auto"})
	_, usage, err := client.CompleteWithUsage(context.Background(), "", "")
	if err != nil || usage.CachedTokens != 4 || usage.TotalTokens != 0 {
		t.Fatalf("unexpected usage=%+v err=%v", usage, err)
	}
}

func TestCompleteErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{name: "HTTP rate limit", status: http.StatusTooManyRequests, body: `{"error":"slow down"}`, wantErr: "429"},
		{name: "provider error object", status: http.StatusOK, body: `{"error":{"message":"bad request"}}`, wantErr: "bad request"},
		{name: "empty choices", status: http.StatusOK, body: `{"choices":[]}`, wantErr: "empty choices"},
		{name: "invalid JSON", status: http.StatusOK, body: `{`, wantErr: "decode response"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client := NewClient(Config{BaseURL: server.URL, Model: "auto"})
			_, err := client.Complete(context.Background(), "system", "user")
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
			if got := IsRateLimit(err); got != (tc.status == http.StatusTooManyRequests) {
				t.Fatalf("IsRateLimit=%v for status %d", got, tc.status)
			}
		})
	}
}

func TestCompleteTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(250 * time.Millisecond):
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"late"}}]}`))
		}
	}))
	defer server.Close()
	client := NewClient(Config{BaseURL: server.URL, Model: "auto", Timeout: 20 * time.Millisecond})
	start := time.Now()
	_, err := client.Complete(context.Background(), "", "")
	if err == nil || !strings.Contains(err.Error(), "execute request") {
		t.Fatalf("expected timeout error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("client did not time out promptly: %v", elapsed)
	}
}
