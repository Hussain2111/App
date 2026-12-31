package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAssessContentEmptySampleSkipsAI(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = openRouterTestTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("An empty sample must not call AI")
		return nil, nil
	})
	result, err := assessContentSample(`{"posts":[],"retrieved_at_utc":"2026-12-28T12:00:00Z"}`, "")
	if err != nil || result.PostCount != 0 || !strings.Contains(result.Assessment, "No posts") {
		t.Fatalf("Unexpected empty sample result: %+v, %v", result, err)
	}
	result, err = assessContentSample(`{"posts":[{"id":"a","format":"VIDEO"}]}`, "")
	if err != nil || result.CaptionCount != 0 || result.Formats["Video"] != 1 || !strings.Contains(result.Assessment, "No captions") {
		t.Fatalf("Missing captions should skip AI: %+v, %v", result, err)
	}
}

func TestAssessContentPreservesEvidenceAndDateRange(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = openRouterTestTransport(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "lifetime_metrics") || !strings.Contains(string(body), "not full account history") || !strings.Contains(string(body), "Sensitive skin reviews") {
			t.Fatal("Evidence or scope instructions missing")
		}
		answer := `{"assessment":"Caption observations.","recommendation":"Make the sensitive-skin focus clearer in your routine captions.","evidence_index":0}`
		bodyJSON, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(bodyJSON))), Header: make(http.Header)}, nil
	})
	result, err := assessContentSample(`{"retrieved_at_utc":"2026-12-28T12:00:00Z","posts":[{"format":"VIDEO","caption":"Reviews and routines","published":"2026-12-20T10:00:00+0300","lifetime_metrics":{"saved":0}},{"format":"IMAGE","published":"2026-11-01T12:00:00Z","lifetime_metrics":{}},{"published":"invalid"}]}`, "Sensitive skin reviews")
	if err != nil || result.Formats["Video"] != 1 || result.Formats["Image"] != 1 || result.Formats["Unknown"] != 1 || result.Activity["2026-12"] != 1 || result.Activity["2026-11"] != 1 || result.CaptionCount != 1 || result.Rankings["saved"].Available != 1 || result.Rankings["saved"].Value != 0 || result.Evidence != "Sensitive skin reviews" || result.Recommendation == "" || result.PostCount != 3 || result.Oldest != "2026-11-01T12:00:00Z" || result.Newest != "2026-12-20T07:00:00Z" || result.Assessment != "Caption observations." {
		t.Fatalf("Incorrect sample metadata: %+v, %v", result, err)
	}
}

func TestRecommendationRejectsInvalidEvidenceSelection(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = openRouterTestTransport(func(*http.Request) (*http.Response, error) {
		answer := `{"assessment":"Reviews.","recommendation":"Clarify your credentials.","evidence_index":99}`
		body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body))), Header: make(http.Header)}, nil
	})
	result, err := assessContentSample(`{"posts":[{"caption":"My routine","format":"VIDEO"}]}`, "Honest reviews")
	if err == nil {
		t.Fatal("Invalid evidence selection must be rejected")
	}
	if result.Formats["Video"] != 1 || result.Assessment != "Reviews." || result.Recommendation != "" {
		t.Fatal("Validated captions and counts must survive a rejected recommendation")
	}
}

func TestContentProviderFailureKeepsCounts(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = openRouterTestTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}, nil
	})
	result, err := assessContentSample(`{"posts":[{"caption":"My routine","format":"VIDEO","published":"2026-12-20T10:00:00Z"}]}`, "Honest reviews")
	if err == nil || result.PostCount != 1 || result.Formats["Video"] != 1 || result.Activity["2026-12"] != 1 {
		t.Fatal("Provider failures must preserve independently calculated data")
	}
}
