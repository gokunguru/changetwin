package nexus

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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
	if cfg.APIKey != "test-key" || cfg.BaseURL != "https://example.test/v1" || cfg.Model != "auto" || cfg.Timeout != DefaultTimeout {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	t.Setenv("FIREWORKS_TIMEOUT_SECONDS", "600")
	if cfg, err := ConfigFromEnv(); err != nil || cfg.Timeout != 600*time.Second {
		t.Fatalf("timeout override not applied: %+v %v", cfg, err)
	}
	t.Setenv("FIREWORKS_TIMEOUT_SECONDS", "soon")
	if _, err := ConfigFromEnv(); err == nil {
		t.Fatal("invalid timeout must be an error")
	}
	t.Setenv("FIREWORKS_TIMEOUT_SECONDS", "")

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
	// Two attempts (one retry), each bounded by the 20ms client timeout.
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("client did not time out promptly: %v", elapsed)
	}
}

func TestCompleteRetriesOnceAfterTimeout(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			select {
			case <-r.Context().Done():
			case <-time.After(250 * time.Millisecond):
			}
			return
		}
		_, _ = w.Write([]byte(`{"model":"m","choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()
	client := NewClient(Config{BaseURL: server.URL, Model: "auto", Timeout: 50 * time.Millisecond})
	out, err := client.Complete(context.Background(), "", "")
	if err != nil || out != "ok" || atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("want success on retry, got out=%q err=%v calls=%d", out, err, calls)
	}
}

func TestCompleteSendsMaxTokensAndWithModel(t *testing.T) {
	var got []chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		got = append(got, req)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"m","choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer server.Close()

	base := NewClient(Config{APIKey: "k", BaseURL: server.URL, Model: "auto"})
	if _, err := base.Complete(context.Background(), "s", "u"); err != nil {
		t.Fatal(err)
	}
	other := base.WithModel("glm-latest")
	if _, err := other.Complete(context.Background(), "s", "u"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Model != "auto" || got[1].Model != "glm-latest" {
		t.Fatalf("unexpected models: %+v", got)
	}
	if got[0].MaxTokens != DefaultMaxTokens || got[1].MaxTokens != DefaultMaxTokens {
		t.Fatalf("max_tokens not sent: %+v", got)
	}
	if base.Model() != "auto" {
		t.Fatalf("WithModel must not mutate the original client")
	}
}

func TestConfigFromEnvMaxTokens(t *testing.T) {
	t.Setenv("FIREWORKS_API_KEY", "k")
	t.Setenv("FIREWORKS_MAX_TOKENS", "1000")
	cfg, err := ConfigFromEnv()
	if err != nil || cfg.MaxTokens != 1000 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("FIREWORKS_MAX_TOKENS", "zero")
	if _, err := ConfigFromEnv(); err == nil {
		t.Fatal("expected error for invalid FIREWORKS_MAX_TOKENS")
	}
}
