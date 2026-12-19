package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return
	}

	var input struct {
		Message          string        `json:"message"`
		History          []ChatMessage `json:"history"`
		IncludeInstagram bool          `json:"include_instagram"`
		ConversationID   int64         `json:"conversation_id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Send a JSON object containing a message", http.StatusBadRequest)
		return
	}
	if decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(input.Message) == "" {
		http.Error(w, "Send one JSON object with a non-empty message", http.StatusBadRequest)
		return
	}
	if input.ConversationID < 0 {
		http.Error(w, "Invalid conversation", http.StatusBadRequest)
		return
	}
	chat := savedConversation{Messages: []savedChatMessage{}}
	if input.ConversationID > 0 {
		var err error
		chat, err = s.loadConversation(r.Context(), userID, input.ConversationID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Conversation not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Could not load conversation", 500)
			return
		}
		input.History = nil
		start := max(0, len(chat.Messages)-20)
		for _, message := range chat.Messages[start:] {
			input.History = append(input.History, ChatMessage{Role: message.Role, Content: message.Text})
		}
	}
	// Only completed user/assistant turns may precede the new user message.
	if len(input.History) > 20 || len(input.History)%2 != 0 {
		http.Error(w, "Send at most 10 completed conversation turns", http.StatusBadRequest)
		return
	}
	for i, message := range input.History {
		expectedRole := "user"
		if i%2 == 1 {
			expectedRole = "assistant"
		}
		if message.Role != expectedRole || strings.TrimSpace(message.Content) == "" {
			http.Error(w, "Conversation history must contain non-empty user and assistant pairs", http.StatusBadRequest)
			return
		}
	}

	accountContext := ""
	if input.IncludeInstagram {
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		var err error
		accountContext, err = s.chatInstagramContext(w, r.WithContext(ctx))
		if err != nil {
			log.Printf("Chat Instagram context failed: %v", err)
			http.Error(w, "Could not load Instagram posts. Check your connection or turn off Include Instagram posts to continue general chat.", http.StatusBadGateway)
			return
		}
	}
	reply, err := askOpenRouter(input.Message, input.History, accountContext, http.DefaultTransport)
	if err != nil {
		log.Printf("Chat request failed: %v", err)
		if errors.Is(err, errFreeAIUnavailable) {
			http.Error(w, errFreeAIUnavailable.Error(), http.StatusBadGateway)
			return
		}
		http.Error(w, "Could not get an AI reply. Please try again.", http.StatusBadGateway)
		return
	}
	if err := s.saveConversation(r.Context(), userID, &chat, input.Message, reply); err != nil {
		log.Printf("Could not save chat: %v", err)
		http.Error(w, "Could not save the reply. Reload Chat before retrying; your message is still here.", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"reply": reply, "conversation_id": chat.ID, "title": chat.Title})
}
