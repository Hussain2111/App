package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func TestSavedChatLifecycle(t *testing.T) {
	oldManager, oldTransport := sessionManager, http.DefaultTransport
	t.Cleanup(func() { sessionManager, http.DefaultTransport = oldManager, oldTransport })
	sessionManager = scs.New()
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "test/model:free")
	db := newChatTestDB(t)
	server := &Server{db: db}
	userID := int64(1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/chat", server.chat)
	mux.HandleFunc("GET /api/conversations", server.listConversations)
	mux.HandleFunc("DELETE /api/conversations/{id}", server.deleteConversation)
	app := sessionManager.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userID > 0 {
			sessionManager.Put(r.Context(), "userID", userID)
		}
		mux.ServeHTTP(w, r)
	}))
	calls, status := 0, 200
	http.DefaultTransport = openRouterTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var request struct {
			Messages []ChatMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if calls == 2 {
			if len(request.Messages) != 4 || request.Messages[1].Content != "My topic is sunscreen" || request.Messages[2].Content != "Sunscreen reply" || request.Messages[3].Content != "Give an opening" {
				t.Fatalf("saved history missing: %+v", request.Messages)
			}
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"Sunscreen reply"}}]}`)), Header: make(http.Header)}, nil
	})
	request := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
		if response.Code != want {
			t.Fatalf("%s %s: %d want %d: %s", method, path, response.Code, want, response.Body.String())
		}
		return response
	}
	created := request("POST", "/api/chat", `{"message":"My topic is sunscreen"}`, 200)
	var result struct {
		ID int64 `json:"conversation_id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil || result.ID == 0 {
		t.Fatal("conversation not created")
	}
	// Reconstruct the server to simulate reopening with no in-memory conversation state.
	server = &Server{db: db}
	listed := request("GET", "/api/conversations", "", 200)
	var chats []savedConversation
	if err := json.Unmarshal(listed.Body.Bytes(), &chats); err != nil || len(chats) != 1 || len(chats[0].Messages) != 2 {
		t.Fatal("saved conversation did not reload")
	}
	request("POST", "/api/chat", fmt.Sprintf(`{"message":"Give an opening","conversation_id":%d,"history":[{"role":"user","content":"FAKE"},{"role":"assistant","content":"FAKE"}]}`, result.ID), 200)
	status = 402
	request("POST", "/api/chat", fmt.Sprintf(`{"message":"Failed request","conversation_id":%d}`, result.ID), 502)
	stored, err := server.loadConversation(context.Background(), 1, result.ID)
	if err != nil || len(stored.Messages) != 4 {
		t.Fatal("failed request changed saved messages")
	}
	userID = 2
	if request("GET", "/api/conversations", "", 200).Body.String() != "[]\n" {
		t.Fatal("another user's conversation leaked")
	}
	before := calls
	request("POST", "/api/chat", fmt.Sprintf(`{"message":"Read it","conversation_id":%d}`, result.ID), 404)
	request("DELETE", fmt.Sprintf("/api/conversations/%d", result.ID), "", 404)
	if calls != before {
		t.Fatal("unauthorized conversation reached OpenRouter")
	}
	userID = 0
	request("GET", "/api/conversations", "", 401)
	request("DELETE", fmt.Sprintf("/api/conversations/%d", result.ID), "", 401)
	userID = 1
	request("DELETE", fmt.Sprintf("/api/conversations/%d", result.ID), "", 204)
	if request("GET", "/api/conversations", "", 200).Body.String() != "[]\n" {
		t.Fatal("deleted conversation returned")
	}
	status = 200
	request("POST", "/api/chat", fmt.Sprintf(`{"message":"Read it","conversation_id":%d}`, result.ID), 404)
}

func TestChatConcurrentSaveDoesNotOverwrite(t *testing.T) {
	server := &Server{db: newChatTestDB(t)}
	ctx := context.Background()
	chat := savedConversation{Messages: []savedChatMessage{}}
	if err := server.saveConversation(ctx, 1, &chat, "First", "Reply"); err != nil {
		t.Fatal(err)
	}
	one, err := server.loadConversation(ctx, 1, chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	two := one
	if err := server.saveConversation(ctx, 1, &one, "Next", "Answer"); err != nil {
		t.Fatal(err)
	}
	if err := server.saveConversation(ctx, 1, &two, "Stale", "Answer"); err == nil {
		t.Fatal("stale request overwrote the newer conversation")
	}
}
