package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type openRouterTestTransport func(*http.Request) (*http.Response, error)

func (f openRouterTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestAskOpenRouter(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	for _, test := range []struct {
		name   string
		status int
		body   string
		fail   bool
	}{
		{"answer", 200, `{"choices":[{"message":{"content":"OK"}}]}`, false},
		{"credit error", 402, `{"error":{"message":"private provider details"}}`, true},
		{"empty answer", 200, `{"choices":[]}`, true},
		{"invalid response", 200, `<html>Error</html>`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			transport := openRouterTestTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() != "https://openrouter.ai/api/v1/chat/completions" || r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-key" {
					t.Fatal("incorrect endpoint or authentication")
				}
				var payload struct {
					Model    string                           `json:"model"`
					Messages []struct{ Role, Content string } `json:"messages"`
					Provider struct {
						AllowFallbacks *bool          `json:"allow_fallbacks"`
						MaxPrice       map[string]int `json:"max_price"`
					} `json:"provider"`
					Models []string `json:"models"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload.Model != "test/model:free" || len(payload.Messages) != 2 {
					t.Fatal("incorrect model or check message")
				}
				if payload.Provider.AllowFallbacks == nil || *payload.Provider.AllowFallbacks || len(payload.Models) != 0 {
					t.Fatal("fallbacks must be disabled")
				}
				for _, field := range []string{"prompt", "completion", "request", "image"} {
					if price, ok := payload.Provider.MaxPrice[field]; !ok || price != 0 {
						t.Fatal("request must explicitly cap each price at zero")
					}
				}
				if payload.Messages[0].Role != "system" || payload.Messages[0].Content != trellisInstructions {
					t.Fatal("Trellis instructions must be supplied as the system message")
				}
				if payload.Messages[1].Role != "user" || payload.Messages[1].Content != "Reply with a greeting." {
					t.Fatal("the user's message must stay separate from the system instructions")
				}
				return &http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.body)), Header: make(http.Header)}, nil
			})
			answer, err := askOpenRouter("Reply with a greeting.", nil, "", transport)
			if (err != nil) != test.fail {
				t.Fatalf("answer=%q, error=%v", answer, err)
			}
			if !test.fail && answer != "OK" {
				t.Fatalf("unexpected answer %q", answer)
			}
		})
	}
}

func TestAskOpenRouterRejectsPaidModels(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	for _, model := range []string{"deepseek/deepseek-v4.1-flash-1017", "openrouter/auto", "openrouter/free"} {
		t.Run(model, func(t *testing.T) {
			t.Setenv("OPENROUTER_MODEL", model)
			transport := openRouterTestTransport(func(*http.Request) (*http.Response, error) {
				t.Fatal("disallowed model must be rejected before a request is sent")
				return nil, nil
			})
			if _, err := askOpenRouter("Hello", nil, "", transport); err == nil {
				t.Fatal("expected model configuration error")
			}
		})
	}
}

func TestAskOpenRouterRejectsEmptyMessage(t *testing.T) {
	transport := openRouterTestTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("an empty message must not make a request")
		return nil, nil
	})
	if _, err := askOpenRouter("   ", nil, "", transport); err == nil {
		t.Fatal("expected an error for an empty message")
	}
}

func TestAskOpenRouterJSONMode(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	for _, finish := range []string{"stop", "length"} {
		transport := openRouterTestTransport(func(r *http.Request) (*http.Response, error) {
			var body struct {
				MaxTokens int `json:"max_tokens"`
				Format    struct {
					Type string `json:"type"`
				} `json:"response_format"`
				Provider struct {
					AllowFallbacks bool           `json:"allow_fallbacks"`
					MaxPrice       map[string]int `json:"max_price"`
				} `json:"provider"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.MaxTokens != 512 || body.Format.Type != "json_object" || body.Provider.AllowFallbacks || len(body.Provider.MaxPrice) != 4 {
				t.Fatal("JSON request must retain free-only limits and enough output room")
			}
			for _, price := range body.Provider.MaxPrice {
				if price != 0 {
					t.Fatal("Nonzero price cap")
				}
			}
			response, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": map[string]string{"content": `{}`}}}})
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(response))), Header: make(http.Header)}, nil
		})
		_, err := askOpenRouter("Return JSON", nil, "", transport, true)
		if (err != nil) != (finish == "length") {
			t.Fatalf("Unexpected finish handling for %s: %v", finish, err)
		}
	}
}
