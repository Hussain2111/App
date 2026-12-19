package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
)

// CreateProfileTable creates the schema expected by SCS's SQLite store.
func CreateProfileTable(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS profiles (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id),
		username TEXT NOT NULL,
		name TEXT NOT NULL,
		biography TEXT NOT NULL,
		website TEXT NOT NULL
	)`); err != nil {
		return err
	}
	return nil
}

type Profile struct {
	ID      string `json:"id"`
	Bio     string `json:"biography"`
	Name    string `json:"name"`
	User    string `json:"username"`
	Website string `json:"website"`
}

func (s *Server) getProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")

	user := sessionManager.GetInt64(ctx, "userID")
	if user == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return
	}

	params := url.Values{}
	params.Set("fields", "id,username,name,biography,website")

	resp, instagramID, err := s.helper(w, r, "?"+params.Encode(), "")
	if err != nil {
		writeInstagramError(w, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Instagram could not return the profile", http.StatusBadGateway)
		return
	}

	var profile Profile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		http.Error(w, "Cannot decode profile", http.StatusBadGateway)
		return
	}

	if profile.ID != instagramID || profile.User == "" {
		http.Error(w, "Instagram returned an incomplete or incorrect profile", http.StatusBadGateway)
		return
	}

	query := `
		INSERT INTO profiles
			(id, user_id, username, name, biography, website)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			username = excluded.username,
			name = excluded.name,
			biography = excluded.biography,
			website = excluded.website
		WHERE profiles.user_id = excluded.user_id`

	result, err := s.db.ExecContext(
		ctx, query,
		profile.ID, user, profile.User,
		profile.Name, profile.Bio, profile.Website,
	)
	if err != nil {
		http.Error(w, "Failed to save profile", http.StatusInternalServerError)
		return
	}

	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Could not confirm profile save", http.StatusInternalServerError)
		return
	}
	if count != 1 {
		http.Error(w, "Profile belongs to another user", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}
