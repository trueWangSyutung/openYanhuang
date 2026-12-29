package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	ErrAIUpstream   = errors.New("ai upstream error")
	ErrAIInvalidOut = errors.New("ai model returned an invalid response")
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ModelConfig struct {
	Provider    string
	BaseURL     string
	APIKey      string
	Model       string
	Temperature float64
	MaxTokens   int
	Timeout     time.Duration
}

type ChatResult struct {
	Content      string
	PromptTokens int64
	OutputTokens int64
	Model        string
}

type Provider interface {
	Chat(ctx context.Context, model ModelConfig, messages []ChatMessage, jsonMode bool) (*ChatResult, error)
	ChatStream(ctx context.Context, model ModelConfig, messages []ChatMessage, onDelta func(string) error) (*ChatResult, error)
}

type HTTPProvider struct {
	client *http.Client
}

func NewHTTPProvider() *HTTPProvider {
	return &HTTPProvider{client: &http.Client{Timeout: 90 * time.Second}}
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []ChatMessage `json:"messages"`
	Temperature    float64       `json:"temperature"`
	MaxTokens      int           `json:"max_tokens"`
	Stream         bool          `json:"stream"`
	StreamOptions  *streamOpts   `json:"stream_options,omitempty"`
	ResponseFormat *responseFmt  `json:"response_format,omitempty"`
	Format         string        `json:"format,omitempty"`
}

type streamOpts struct {
	IncludeUsage bool `json:"include_usage"`
}

type responseFmt struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
		TotalTokens      int64 `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (p *HTTPProvider) Chat(ctx context.Context, model ModelConfig, messages []ChatMessage, jsonMode bool) (*ChatResult, error) {
	if strings.TrimSpace(model.BaseURL) == "" || strings.TrimSpace(model.Model) == "" {
		return nil, fmt.Errorf("%w: base_url and model are required", ErrAIUpstream)
	}
	timeout := model.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	baseURL := strings.TrimRight(model.BaseURL, "/")
	endpoint := baseURL + "/chat/completions"
	provider := strings.ToLower(model.Provider)
	request := chatRequest{
		Model:       model.Model,
		Messages:    messages,
		Temperature: model.Temperature,
		MaxTokens:   model.MaxTokens,
		Stream:      false,
	}
	if jsonMode {
		if provider == "ollama" {
			request.Format = "json"
		} else {
			request.ResponseFormat = &responseFmt{Type: "json_object"}
		}
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	var response *http.Response
	for attempt := 0; attempt < 2; attempt++ {
		req, reqErr := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
		if reqErr != nil {
			return nil, reqErr
		}
		req.Header.Set("Content-Type", "application/json")
		if strings.TrimSpace(model.APIKey) != "" && provider != "ollama" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(model.APIKey))
		}
		response, err = p.client.Do(req)
		if err == nil {
			break
		}
		if attempt == 0 && isRetryableNetworkError(err) {
			select {
			case <-requestCtx.Done():
				return nil, fmt.Errorf("%w: request timed out", ErrAIUpstream)
			case <-time.After(300 * time.Millisecond):
			}
			continue
		}
		return nil, fmt.Errorf("%w: %v", ErrAIUpstream, err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read response", ErrAIUpstream)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: upstream returned HTTP %d", ErrAIUpstream, response.StatusCode)
	}
	var decoded chatResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON", ErrAIInvalidOut)
	}
	if decoded.Error != nil && decoded.Error.Message != "" {
		return nil, fmt.Errorf("%w: %s", ErrAIUpstream, decoded.Error.Message)
	}
	if len(decoded.Choices) == 0 {
		return nil, fmt.Errorf("%w: no choices", ErrAIInvalidOut)
	}
	content := strings.TrimSpace(decoded.Choices[0].Message.Content)
	if content == "" {
		return nil, fmt.Errorf("%w: empty content", ErrAIInvalidOut)
	}
	usedModel := decoded.Model
	if usedModel == "" {
		usedModel = model.Model
	}
	return &ChatResult{
		Content:      content,
		PromptTokens: decoded.Usage.PromptTokens,
		OutputTokens: decoded.Usage.CompletionTokens,
		Model:        usedModel,
	}, nil
}

// ChatStream calls an OpenAI-compatible streaming endpoint and invokes onDelta for each text delta.
func (p *HTTPProvider) ChatStream(ctx context.Context, model ModelConfig, messages []ChatMessage, onDelta func(string) error) (*ChatResult, error) {
	if strings.TrimSpace(model.BaseURL) == "" || strings.TrimSpace(model.Model) == "" {
		return nil, fmt.Errorf("%w: base_url and model are required", ErrAIUpstream)
	}
	timeout := model.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	endpoint := strings.TrimRight(model.BaseURL, "/") + "/chat/completions"
	body, err := json.Marshal(chatRequest{
		Model: model.Model, Messages: messages, Temperature: model.Temperature,
		MaxTokens: model.MaxTokens, Stream: true,
		StreamOptions: &streamOpts{IncludeUsage: true},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if strings.TrimSpace(model.APIKey) != "" && strings.ToLower(model.Provider) != "ollama" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(model.APIKey))
	}
	response, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAIUpstream, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
		return nil, fmt.Errorf("%w: upstream returned HTTP %d", ErrAIUpstream, response.StatusCode)
	}
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	usedModel := model.Model
	var content strings.Builder
	var promptTokens, completionTokens int64
	if !strings.Contains(contentType, "text/event-stream") {
		raw, readErr := io.ReadAll(io.LimitReader(response.Body, 2<<20))
		if readErr != nil {
			return nil, fmt.Errorf("%w: failed to read response", ErrAIUpstream)
		}
		var decoded chatResponse
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return nil, fmt.Errorf("%w: invalid JSON", ErrAIInvalidOut)
		}
		if len(decoded.Choices) == 0 {
			return nil, fmt.Errorf("%w: no choices", ErrAIInvalidOut)
		}
		content.WriteString(strings.TrimSpace(decoded.Choices[0].Message.Content))
		if content.Len() > 0 {
			if err := onDelta(content.String()); err != nil {
				return nil, err
			}
		}
		if decoded.Model != "" {
			usedModel = decoded.Model
		}
		return &ChatResult{Content: content.String(), PromptTokens: decoded.Usage.PromptTokens, OutputTokens: decoded.Usage.CompletionTokens, Model: usedModel}, nil
	}

	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 64<<10), 2<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		var chunk struct {
			Model   string `json:"model"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *struct {
				PromptTokens     int64 `json:"prompt_tokens"`
				CompletionTokens int64 `json:"completion_tokens"`
			} `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error,omitempty"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return nil, fmt.Errorf("%w: %s", ErrAIUpstream, chunk.Error.Message)
		}
		if chunk.Model != "" {
			usedModel = chunk.Model
		}
		if chunk.Usage != nil {
			promptTokens = chunk.Usage.PromptTokens
			completionTokens = chunk.Usage.CompletionTokens
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			content.WriteString(choice.Delta.Content)
			if err := onDelta(choice.Delta.Content); err != nil {
				return nil, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%w: stream interrupted", ErrAIUpstream)
	}
	if content.Len() == 0 {
		return nil, fmt.Errorf("%w: stream returned no content", ErrAIInvalidOut)
	}
	return &ChatResult{Content: content.String(), PromptTokens: promptTokens, OutputTokens: completionTokens, Model: usedModel}, nil
}

func isRetryableNetworkError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}

// ExtractJSONObject extracts the first JSON object from a model response.
func ExtractJSONObject(content string) (string, error) {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return "", fmt.Errorf("%w: expected JSON object", ErrAIInvalidOut)
	}
	candidate := content[start : end+1]
	if !json.Valid([]byte(candidate)) {
		return "", fmt.Errorf("%w: invalid JSON object", ErrAIInvalidOut)
	}
	return candidate, nil
}
