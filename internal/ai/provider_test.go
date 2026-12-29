package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPProviderChatJSONModeAndUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("missing auth header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"test-model","choices":[{"message":{"content":"{\"sql\":\"select 1\"}"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
	}))
	defer server.Close()

	provider := NewHTTPProvider()
	result, err := provider.Chat(context.Background(), ModelConfig{
		Provider: "openai", BaseURL: server.URL, APIKey: "test-key", Model: "test-model",
		Temperature: 0.1, MaxTokens: 128, Timeout: 5 * time.Second,
	}, []ChatMessage{{Role: "user", Content: "hi"}}, true)
	if err != nil {
		t.Fatalf("chat failed: %v", err)
	}
	if result.PromptTokens != 10 || result.OutputTokens != 5 {
		t.Fatalf("unexpected usage: %+v", result)
	}
	if _, err := ExtractJSONObject(result.Content); err != nil {
		t.Fatalf("expected JSON content: %v", err)
	}
}

func TestHTTPProviderMapsUpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
	}))
	defer server.Close()
	provider := NewHTTPProvider()
	_, err := provider.Chat(context.Background(), ModelConfig{
		Provider: "openai", BaseURL: server.URL, Model: "test-model", Timeout: time.Second,
	}, []ChatMessage{{Role: "user", Content: "hi"}}, false)
	if err == nil {
		t.Fatal("expected upstream error")
	}
}

func TestHTTPProviderChatStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"model\":\"stream-model\",\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"好\"}}],\"usage\":{\"prompt_tokens\":7,\"completion_tokens\":2}}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer server.Close()
	provider := NewHTTPProvider()
	var chunks []string
	result, err := provider.ChatStream(context.Background(), ModelConfig{
		Provider: "openai", BaseURL: server.URL, Model: "stream-model", Timeout: 5 * time.Second,
	}, []ChatMessage{{Role: "user", Content: "hi"}}, func(delta string) error {
		chunks = append(chunks, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("stream failed: %v", err)
	}
	if result.Content != "你好" || len(chunks) != 2 {
		t.Fatalf("unexpected stream content=%q chunks=%v", result.Content, chunks)
	}
	if result.PromptTokens != 7 || result.OutputTokens != 2 {
		t.Fatalf("unexpected stream usage: %+v", result)
	}
}

func TestGoldenCasesLoad(t *testing.T) {
	cases, err := GoldenCases()
	if err != nil {
		t.Fatalf("load golden cases: %v", err)
	}
	if len(cases) < 20 {
		t.Fatalf("expected at least 20 cases, got %d", len(cases))
	}
}
