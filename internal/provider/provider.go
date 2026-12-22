// Package provider connects to the models we test: mock (offline), OpenAI and Anthropic.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Provider answers one prompt with one model.
type Provider interface {
	Complete(ctx context.Context, model, prompt string) (string, error)
}

// New parses "provider:model", for example "openai:<model-id>", "anthropic:<model-id>", "mock:echo".
// Keys come from the user's environment (OPENAI_API_KEY, ANTHROPIC_API_KEY). We never store or send them anywhere else.
func New(spec string) (Provider, string, error) {
	name, model, ok := strings.Cut(spec, ":")
	if !ok || model == "" {
		return nil, "", fmt.Errorf("model %q: use provider:model, for example mock:echo", spec)
	}
	hc := &http.Client{Timeout: 90 * time.Second}
	switch name {
	case "mock":
		return mock{}, model, nil
	case "openai":
		return openai{key: os.Getenv("OPENAI_API_KEY"), hc: hc}, model, nil
	case "anthropic":
		return anthropic{key: os.Getenv("ANTHROPIC_API_KEY"), hc: hc}, model, nil
	}
	return nil, "", fmt.Errorf("unknown provider %q (use mock, openai or anthropic)", name)
}

// mock needs no network and no key. Models: echo (repeats the prompt), upper, empty.
type mock struct{}

func (mock) Complete(_ context.Context, model, prompt string) (string, error) {
	switch model {
	case "echo":
		return prompt, nil
	case "upper":
		return strings.ToUpper(prompt), nil
	case "empty":
		return "", nil
	}
	return "", fmt.Errorf("mock model %q: use echo, upper or empty", model)
}

type openai struct {
	key string
	hc  *http.Client
}

func (o openai) Complete(ctx context.Context, model, prompt string) (string, error) {
	if o.key == "" {
		return "", fmt.Errorf("OPENAI_API_KEY is not set")
	}
	body, _ := json.Marshal(map[string]any{"model": model, "messages": []map[string]string{{"role": "user", "content": prompt}}})
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+o.key)
	req.Header.Set("Content-Type", "application/json")
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := do(o.hc, req, &out); err != nil {
		return "", err
	}
	if out.Error.Message != "" {
		return "", fmt.Errorf("openai: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("openai: empty response")
	}
	return out.Choices[0].Message.Content, nil
}

type anthropic struct {
	key string
	hc  *http.Client
}

func (a anthropic) Complete(ctx context.Context, model, prompt string) (string, error) {
	if a.key == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY is not set")
	}
	body, _ := json.Marshal(map[string]any{"model": model, "max_tokens": 1024, "messages": []map[string]string{{"role": "user", "content": prompt}}})
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	req.Header.Set("x-api-key", a.key)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := do(a.hc, req, &out); err != nil {
		return "", err
	}
	if out.Error.Message != "" {
		return "", fmt.Errorf("anthropic: %s", out.Error.Message)
	}
	var sb strings.Builder
	for _, c := range out.Content {
		sb.WriteString(c.Text)
	}
	if sb.Len() == 0 {
		return "", fmt.Errorf("anthropic: empty response")
	}
	return sb.String(), nil
}

func do(hc *http.Client, req *http.Request, v any) error {
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("http %d: unreadable response", res.StatusCode)
	}
	return nil
}
