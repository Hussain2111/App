package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type savedChatMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type savedConversation struct {
	ID       int64              `json:"id"`
	Title    string             `json:"title"`
	Messages []savedChatMessage `json:"messages"`
	version  int64
}

func CreateChatTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS chat_conversations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL REFERENCES users(id),
		title TEXT NOT NULL,
		messages TEXT NOT NULL,
		version INTEGER NOT NULL DEFAULT 1
	);
	CREATE INDEX IF NOT EXISTS chat_owner ON chat_conversations(user_id);`)
	return err
}

func (s *Server) loadConversation(ctx context.Context, userID, id int64) (savedConversation, error) {
	var chat savedConversation
	var messages string
	err := s.db.QueryRowContext(ctx, `SELECT id,title,messages,version FROM chat_conversations WHERE id=? AND user_id=?`, id, userID).
		Scan(&chat.ID, &chat.Title, &messages, &chat.version)
	if err != nil {
		return chat, err
	}
	err = json.Unmarshal([]byte(messages), &chat.Messages)
	return chat, err
}

// Save the question and reply together. A failed request never saves half a turn.
func (s *Server) saveConversation(ctx context.Context, userID int64, chat *savedConversation, message, reply string) error {
	chat.Messages = append(chat.Messages, savedChatMessage{Role: "user", Text: message}, savedChatMessage{Role: "assistant", Text: reply})
	data, err := json.Marshal(chat.Messages)
	if err != nil {
		return err
	}
	if chat.ID == 0 {
		title := []rune(message)
		if len(title) > 32 {
			title = title[:32]
		}
		chat.Title = string(title)
		result, err := s.db.ExecContext(ctx, `INSERT INTO chat_conversations(user_id,title,messages) VALUES(?,?,?)`, userID, chat.Title, string(data))
		if err != nil {
			return err
		}
		chat.ID, err = result.LastInsertId()
		return err
	}
	result, err := s.db.ExecContext(ctx, `UPDATE chat_conversations SET messages=?,version=version+1 WHERE id=? AND user_id=? AND version=?`, string(data), chat.ID, userID, chat.version)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("conversation changed or was deleted")
	}
	return nil
}

func (s *Server) listConversations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", 401)
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,messages FROM chat_conversations WHERE user_id=? ORDER BY id DESC`, userID)
	if err != nil {
		http.Error(w, "Could not load conversations", 500)
		return
	}
	defer rows.Close()
	chats := []savedConversation{}
	for rows.Next() {
		var chat savedConversation
		var messages string
		if err := rows.Scan(&chat.ID, &chat.Title, &messages); err != nil {
			http.Error(w, "Could not load conversations", 500)
			return
		}
		if err := json.Unmarshal([]byte(messages), &chat.Messages); err != nil {
			http.Error(w, "Could not read saved messages", 500)
			return
		}
		chats = append(chats, chat)
	}
	if rows.Err() != nil {
		http.Error(w, "Could not load conversations", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chats)
}

func (s *Server) deleteConversation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", 401)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid conversation", 400)
		return
	}
	result, err := s.db.ExecContext(r.Context(), `DELETE FROM chat_conversations WHERE id=? AND user_id=?`, id, userID)
	if err != nil {
		http.Error(w, "Could not delete conversation", 500)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Could not delete conversation", 500)
		return
	}
	if count == 0 {
		http.Error(w, "Conversation not found", 404)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
