package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const draftUploadDir = "uploads/drafts"

type DraftMedia struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	URL         string `json:"url"`
	filename    string
}

type Draft struct {
	ID       int64        `json:"id"`
	Media    []DraftMedia `json:"media"`
	Date     string       `json:"date"`
	Format   string       `json:"format"`
	Hook     string       `json:"hook"`
	Caption  string       `json:"caption"`
	CTA      string       `json:"cta"`
	Hashtags string       `json:"hashtags"`
}

func CreateDraftsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS drafts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id),
			planned_date TEXT NOT NULL,
			format TEXT NOT NULL,
			hook TEXT NOT NULL DEFAULT '',
			caption TEXT NOT NULL DEFAULT '',
			cta TEXT NOT NULL DEFAULT '',
			hashtags TEXT NOT NULL DEFAULT '',
			UNIQUE(user_id, planned_date)
		);

		CREATE TABLE IF NOT EXISTS draft_media (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			draft_id INTEGER NOT NULL REFERENCES drafts(id),
			stored_filename TEXT NOT NULL UNIQUE,
			original_filename TEXT NOT NULL,
			content_type TEXT NOT NULL,
			position INTEGER NOT NULL
		);
	`)
	return err
}

func (s *Server) saveDraft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return
	}

	var draft Draft

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	if err := json.NewDecoder(r.Body).Decode(&draft); err != nil {
		http.Error(w, "Invalid draft data", http.StatusBadRequest)
		return
	}
	if _, err := time.Parse("2006-01-02", draft.Date); err != nil {
		http.Error(w, "wrong date format, must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	switch draft.Format {
	case "Image", "Reel", "Carousel":
	default:
		http.Error(w, "Invalid post format", http.StatusBadRequest)
		return
	}
	query := `
		INSERT INTO drafts (
			user_id, planned_date, format, hook, caption, cta, hashtags
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, planned_date) DO UPDATE SET
			format = excluded.format,
			hook = excluded.hook,
			caption = excluded.caption,
			cta = excluded.cta,
			hashtags = excluded.hashtags
		RETURNING id
	`

	err := s.db.QueryRowContext(
		r.Context(),
		query,
		userID,
		draft.Date,
		draft.Format,
		draft.Hook,
		draft.Caption,
		draft.CTA,
		draft.Hashtags,
	).Scan(&draft.ID)

	if err != nil {
		http.Error(w, "Unable to save draft", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(draft)
}

func (s *Server) getDraft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return
	}

	date := r.URL.Query().Get("date")
	if _, err := time.Parse("2006-01-02", date); err != nil {
		http.Error(w, "Date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	var draft Draft

	query := `
		SELECT id, planned_date, format, hook, caption, cta, hashtags
		FROM drafts
		WHERE user_id = ? AND planned_date = ?
	`

	err := s.db.QueryRowContext(
		r.Context(), query, userID, date,
	).Scan(
		&draft.ID,
		&draft.Date,
		&draft.Format,
		&draft.Hook,
		&draft.Caption,
		&draft.CTA,
		&draft.Hashtags,
	)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No draft for this date", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load draft", http.StatusInternalServerError)
		return
	}

	draft.Media, err = s.draftMedia(r, draft.ID)
	if err != nil {
		http.Error(w, "Unable to load draft media", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(draft)
}

func (s *Server) draftMedia(r *http.Request, draftID int64) ([]DraftMedia, error) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, original_filename, content_type, stored_filename FROM draft_media WHERE draft_id = ? ORDER BY position, id`, draftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	media := []DraftMedia{}
	for rows.Next() {
		var item DraftMedia
		if err := rows.Scan(&item.ID, &item.Name, &item.ContentType, &item.filename); err != nil {
			return nil, err
		}
		item.URL = fmt.Sprintf("/api/drafts/%d/media/%d", draftID, item.ID)
		media = append(media, item)
	}
	return media, rows.Err()
}

// Every media operation checks the signed-in user's ownership first.
func (s *Server) ownedDraft(w http.ResponseWriter, r *http.Request) (int64, bool) {
	w.Header().Set("Cache-Control", "no-store")
	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "Invalid draft ID", http.StatusBadRequest)
		return 0, false
	}
	var found int64
	err = s.db.QueryRowContext(r.Context(), "SELECT id FROM drafts WHERE id = ? AND user_id = ?", id, userID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Draft not found", http.StatusNotFound)
		return 0, false
	}
	if err != nil {
		http.Error(w, "Unable to load draft", http.StatusInternalServerError)
		return 0, false
	}
	return id, true
}

func (s *Server) uploadDraftMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := s.ownedDraft(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		if r.MultipartForm != nil {
			r.MultipartForm.RemoveAll()
		}
		http.Error(w, "Invalid upload or upload exceeds 100 MB", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()
	var keep []int64
	if err := json.Unmarshal([]byte(r.FormValue("keep")), &keep); err != nil {
		http.Error(w, "Invalid retained media", http.StatusBadRequest)
		return
	}
	old, err := s.draftMedia(r, id)
	if err != nil {
		http.Error(w, "Unable to load media", http.StatusInternalServerError)
		return
	}
	media := []DraftMedia{}
	kept := map[int64]bool{}
	for _, keepID := range keep {
		found := false
		for _, item := range old {
			if item.ID == keepID && !kept[keepID] {
				media = append(media, item)
				kept[keepID] = true
				found = true
				break
			}
		}
		if !found {
			http.Error(w, "Invalid retained media", http.StatusBadRequest)
			return
		}
	}
	if err := os.MkdirAll(draftUploadDir, 0700); err != nil {
		http.Error(w, "Unable to store uploads", http.StatusInternalServerError)
		return
	}
	created := []string{}
	committed := false
	defer func() {
		if !committed {
			for _, name := range created {
				os.Remove(filepath.Join(draftUploadDir, name))
			}
		}
	}()
	for _, header := range r.MultipartForm.File["files"] {
		source, err := header.Open()
		if err != nil {
			http.Error(w, "Unable to read upload", http.StatusBadRequest)
			return
		}
		head := make([]byte, 512)
		n, readErr := io.ReadFull(source, head)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			source.Close()
			http.Error(w, "Unable to read upload", http.StatusBadRequest)
			return
		}
		contentType := http.DetectContentType(head[:n])
		switch contentType {
		case "image/jpeg", "image/png", "image/gif", "image/webp", "video/mp4", "video/webm", "video/quicktime":
		default:
			source.Close()
			http.Error(w, "Use JPEG, PNG, GIF, WebP, MP4 or WebM media", http.StatusBadRequest)
			return
		}
		target, err := os.CreateTemp(draftUploadDir, "media-*")
		if err != nil {
			source.Close()
			http.Error(w, "Unable to store upload", http.StatusInternalServerError)
			return
		}
		name := filepath.Base(target.Name())
		created = append(created, name)
		_, err = io.Copy(target, io.MultiReader(bytes.NewReader(head[:n]), source))
		source.Close()
		closeErr := target.Close()
		if err != nil || closeErr != nil {
			http.Error(w, "Unable to store upload", http.StatusInternalServerError)
			return
		}
		media = append(media, DraftMedia{Name: header.Filename, ContentType: contentType, filename: name})
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "Unable to save media", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM draft_media WHERE draft_id = ?", id); err == nil {
		for position := range media {
			item := &media[position]
			var existingID any
			if item.ID != 0 {
				existingID = item.ID
			}
			err = tx.QueryRowContext(r.Context(), `INSERT INTO draft_media(id, draft_id, stored_filename, original_filename, content_type, position) VALUES(?, ?, ?, ?, ?, ?) RETURNING id`, existingID, id, item.filename, item.Name, item.ContentType, position).Scan(&item.ID)
			if err != nil {
				break
			}
			item.URL = fmt.Sprintf("/api/drafts/%d/media/%d", id, item.ID)
		}
	}
	if err != nil {
		http.Error(w, "Unable to save media", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "Unable to save media", http.StatusInternalServerError)
		return
	}
	committed = true
	for _, item := range old {
		if !kept[item.ID] {
			os.Remove(filepath.Join(draftUploadDir, item.filename))
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(media)
}

func (s *Server) serveDraftMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := s.ownedDraft(w, r)
	if !ok {
		return
	}
	var filename, contentType string
	err := s.db.QueryRowContext(r.Context(), "SELECT stored_filename, content_type FROM draft_media WHERE id = ? AND draft_id = ?", r.PathValue("mediaID"), id).Scan(&filename, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load media", http.StatusInternalServerError)
		return
	}
	file, err := os.Open(filepath.Join(draftUploadDir, filepath.Base(filename)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, "Unable to read media", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filename, info.ModTime(), file)
}

func (s *Server) deleteStoredDraft(w http.ResponseWriter, r *http.Request) {
	id, ok := s.ownedDraft(w, r)
	if !ok {
		return
	}
	media, err := s.draftMedia(r, id)
	if err != nil {
		http.Error(w, "Unable to load media", http.StatusInternalServerError)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "Unable to delete draft", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM draft_media WHERE draft_id = ?", id); err == nil {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM drafts WHERE id = ?", id)
	}
	if err != nil {
		http.Error(w, "Unable to delete draft", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "Unable to delete draft", http.StatusInternalServerError)
		return
	}
	for _, item := range media {
		os.Remove(filepath.Join(draftUploadDir, item.filename))
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listCalendarDrafts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID := sessionManager.GetInt64(r.Context(), "userID")
	if userID == 0 {
		http.Error(w, "Not signed in", http.StatusUnauthorized)
		return
	}
	start, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "Month must be YYYY-MM", http.StatusBadRequest)
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, planned_date FROM drafts WHERE user_id = ? AND planned_date >= ? AND planned_date < ? ORDER BY planned_date`, userID, start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02"))
	if err != nil {
		http.Error(w, "Unable to load calendar drafts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type marker struct {
		ID   int64  `json:"id"`
		Date string `json:"date"`
	}
	drafts := []marker{}
	for rows.Next() {
		var item marker
		if err := rows.Scan(&item.ID, &item.Date); err != nil {
			http.Error(w, "Unable to load calendar drafts", http.StatusInternalServerError)
			return
		}
		drafts = append(drafts, item)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Unable to load calendar drafts", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(drafts)
}
