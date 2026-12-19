package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func TestChatPostRankings(t *testing.T) {
	posts := []chatPost{
		{ID: "a", Metrics: map[string]int64{"saved": 12, "views": 0}},
		{ID: "b", Metrics: map[string]int64{"saved": 12}},
		{ID: "c", Metrics: map[string]int64{"likes": 26, "comments": 12, "saved": 12, "shares": 2, "total_interactions": 56}},
	}
	ranks := rankChatPosts(posts)
	if ranks["saved"].Value != 12 || len(ranks["saved"].PostIDs) != 3 || ranks["saved"].Available != 3 {
		t.Fatal("tied save leaders were lost")
	}
	if ranks["views"].Available != 1 || ranks["views"].PostIDs[0] != "a" || ranks["views"].Value != 0 {
		t.Fatal("a missing value was treated as zero")
	}
	if !strings.Contains(posts[2].Mismatch, "sum to 52") || !strings.Contains(posts[2].Mismatch, "reports 56") {
		t.Fatal("interaction discrepancy was not calculated")
	}
}

func TestChatInstagramAccountContext(t *testing.T) {
	oldManager, oldKey, oldTransport := sessionManager, tokenEncryptionKey, http.DefaultTransport
	t.Cleanup(func() { sessionManager, tokenEncryptionKey, http.DefaultTransport = oldManager, oldKey, oldTransport })
	sessionManager = scs.New()
	tokenEncryptionKey = []byte("01234567890123456789012345678901")
	t.Setenv("OPENROUTER_API_KEY", "router-test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := CreateUsersTable(db); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateInstaTable(db); err != nil {
		t.Fatal(err)
	}
	if err := CreateChatTable(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,name,email,password) VALUES(1,'One','one@example.test','unused'),(2,'Two','two@example.test','unused')`); err != nil {
		t.Fatal(err)
	}
	token, err := Cypher("private-instagram-token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO instagram_connections VALUES(1,'account-one','creator','business',?)`, token); err != nil {
		t.Fatal(err)
	}
	server := &Server{db: db}
	userID := int64(1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		sessionManager.Put(r.Context(), "userID", userID)
		server.chat(w, r)
	})
	providerCalls, graphCalls := 0, 0
	mediaStatus := 200
	http.DefaultTransport = openRouterTestTransport(func(r *http.Request) (*http.Response, error) {
		body, status := "", 200
		if r.URL.Host == "graph.facebook.com" {
			graphCalls++
			if r.Header.Get("Authorization") != "Bearer private-instagram-token" {
				t.Fatal("saved token not used")
			}
			switch r.URL.Path {
			case "/v27.0/account-one/media":
				q := r.URL.Query()
				if q.Has("since") || q.Has("until") || q.Get("limit") != "10" {
					t.Fatal("unexpected publication cutoff or sample size")
				}
				status = mediaStatus
				body = `{"data":[{"id":"post-one","caption":"A real older caption","media_type":"IMAGE","timestamp":"2021-06-04T10:45:45+0000"}]}`
			case "/v27.0/post-one/insights":
				body = `{"data":[{"name":"saved","period":"lifetime","values":[{"value":12}]},{"name":"views","period":"lifetime","values":[{"value":0}]},{"name":"reach","period":"lifetime","values":[{"value":null}]}]}`
			default:
				t.Fatalf("unexpected account request %s", r.URL.Path)
			}
		} else if r.URL.Host == "openrouter.ai" {
			providerCalls++
			payload, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(payload), "private-instagram-token") || strings.Contains(string(payload), "router-test-key") {
				t.Fatal("credentials leaked into AI input")
			}
			var request struct {
				Messages []ChatMessage `json:"messages"`
			}
			if err := json.Unmarshal(payload, &request); err != nil {
				t.Fatal(err)
			}
			if len(request.Messages) != 3 || request.Messages[1].Role != "system" || request.Messages[2].Content != "Which post got most saves?" {
				t.Fatal("wrong context/message order")
			}
			_, data, ok := strings.Cut(request.Messages[1].Content, "\n")
			if !ok {
				t.Fatal("missing account context")
			}
			var context struct {
				Posts    []chatPost             `json:"posts"`
				Rankings map[string]chatRanking `json:"rankings_calculated_by_go"`
			}
			if err := json.Unmarshal([]byte(data), &context); err != nil {
				t.Fatal(err)
			}
			if len(context.Posts) != 1 || context.Posts[0].Caption != "A real older caption" || context.Rankings["saved"].Value != 12 {
				t.Fatal("real captions or computed rankings missing")
			}
			if _, exists := context.Posts[0].Metrics["reach"]; exists {
				t.Fatal("missing reach became zero")
			}
			if value, exists := context.Posts[0].Metrics["views"]; !exists || value != 0 {
				t.Fatal("explicit zero lost")
			}
			body = `{"choices":[{"message":{"content":"Post one leads in this sample."}}]}`
		} else {
			t.Fatalf("unexpected host %s", r.URL.Host)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	request := func(want int) {
		t.Helper()
		response := httptest.NewRecorder()
		// Client account IDs must not select a different user's connection.
		sessionManager.LoadAndSave(mux).ServeHTTP(response, httptest.NewRequest("POST", "/api/chat", strings.NewReader(`{"message":"Which post got most saves?","include_instagram":true,"user_id":2,"instagram_id":"account-two"}`)))
		if response.Code != want {
			t.Fatalf("got %d want %d: %s", response.Code, want, response.Body.String())
		}
	}
	request(200)
	if providerCalls != 1 || graphCalls != 2 {
		t.Fatal("unexpected request count")
	}
	mediaStatus = 502
	request(502)
	if providerCalls != 1 {
		t.Fatal("AI must not answer as if failed retrieval succeeded")
	}
	userID = 2
	before := graphCalls
	request(502)
	if graphCalls != before || providerCalls != 1 {
		t.Fatal("missing account used another user's connection")
	}
}
