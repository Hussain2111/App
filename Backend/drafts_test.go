package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func TestDraftMedia(t *testing.T) {
	t.Chdir(t.TempDir())
	oldManager := sessionManager
	sessionManager = scs.New()
	t.Cleanup(func() { sessionManager = oldManager })
	db, err := sql.Open("sqlite", "test.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateUsersTable(db); err != nil {
		t.Fatal(err)
	}
	if err := CreateDraftsTable(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,name,email,password) VALUES(1,'A','a@test','x'),(2,'B','b@test','x')`); err != nil {
		t.Fatal(err)
	}
	server := &Server{db: db}
	t.Cleanup(func() { server.db.Close() })
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/{user}", func(w http.ResponseWriter, r *http.Request) {
		user := int64(1)
		if r.PathValue("user") == "2" {
			user = 2
		}
		sessionManager.Put(r.Context(), "userID", user)
	})
	mux.HandleFunc("POST /api/drafts", server.saveDraft)
	mux.HandleFunc("GET /api/drafts", server.getDraft)
	mux.HandleFunc("GET /api/drafts/calendar", server.listCalendarDrafts)
	mux.HandleFunc("POST /api/drafts/{id}/media", server.uploadDraftMedia)
	mux.HandleFunc("GET /api/drafts/{id}/media/{mediaID}", server.serveDraftMedia)
	mux.HandleFunc("DELETE /api/drafts/{id}", server.deleteStoredDraft)
	app := sessionManager.LoadAndSave(mux)
	request := func(method, path string, body *bytes.Buffer, contentType string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		if body == nil {
			body = &bytes.Buffer{}
		}
		req := httptest.NewRequest(method, path, body)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("Content-Type", contentType)
		result := httptest.NewRecorder()
		app.ServeHTTP(result, req)
		return result
	}
	cookie := request("POST", "/login/1", nil, "", nil).Result().Cookies()[0]
	other := request("POST", "/login/2", nil, "", nil).Result().Cookies()[0]
	result := request("POST", "/api/drafts", bytes.NewBufferString(`{"date":"2026-11-19","format":"Carousel","caption":"Saved caption"}`), "application/json", cookie)
	var draft Draft
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &draft) != nil {
		t.Fatalf("save: %s", result.Body.String())
	}
	// Calendar markers are month-scoped and private to their owner.
	result = request("GET", "/api/drafts/calendar?month=2026-11", nil, "", cookie)
	var markers []struct {
		ID   int64  `json:"id"`
		Date string `json:"date"`
	}
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &markers) != nil || len(markers) != 1 || markers[0].ID != draft.ID || markers[0].Date != "2026-11-19" {
		t.Fatal("calendar marker missing")
	}
	for _, query := range []string{"2026-10", "2026-12"} {
		result = request("GET", "/api/drafts/calendar?month="+query, nil, "", cookie)
		if result.Code != 200 || strings.TrimSpace(result.Body.String()) != "[]" {
			t.Fatal("calendar leaked dates outside requested month")
		}
	}
	if result := request("GET", "/api/drafts/calendar?month=2026-11", nil, "", other); strings.TrimSpace(result.Body.String()) != "[]" {
		t.Fatal("calendar leaked another user's draft")
	}
	if result := request("GET", "/api/drafts/calendar?month=2026-11", nil, "", nil); result.Code != 401 {
		t.Fatal("calendar allowed anonymous access")
	}
	if result := request("GET", "/api/drafts/calendar?month=invalid", nil, "", cookie); result.Code != 400 {
		t.Fatal("calendar accepted invalid month")
	}
	path := fmt.Sprintf("/api/drafts/%d/media", draft.ID)
	var photo bytes.Buffer
	if err := png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	video := []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}
	upload := func(keep string, files [][]byte, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if err := writer.WriteField("keep", keep); err != nil {
			t.Fatal(err)
		}
		for i, data := range files {
			part, err := writer.CreateFormFile("files", fmt.Sprintf("file-%d", i))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		writer.Close()
		return request("POST", path, &body, writer.FormDataContentType(), cookie)
	}
	if result := upload("[]", [][]byte{photo.Bytes()}, nil); result.Code != 401 {
		t.Fatal("anonymous upload allowed")
	}
	if result := upload("[]", [][]byte{photo.Bytes()}, other); result.Code != 404 {
		t.Fatal("cross-user upload allowed")
	}
	result = upload("[]", [][]byte{photo.Bytes(), video}, cookie)
	var media []DraftMedia
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &media) != nil || len(media) != 2 {
		t.Fatalf("upload: %s", result.Body.String())
	}
	if media[0].ContentType != "image/png" || media[1].ContentType != "video/mp4" {
		t.Fatal("incorrect detected file types")
	}
	if result := request("GET", media[0].URL, nil, "", other); result.Code != 404 {
		t.Fatal("cross-user media read allowed")
	}
	if result := request("GET", media[0].URL, nil, "", nil); result.Code != 401 {
		t.Fatal("anonymous media read allowed")
	}
	result = request("GET", media[0].URL, nil, "", cookie)
	if result.Code != 200 || !bytes.Equal(result.Body.Bytes(), photo.Bytes()) {
		t.Fatal("image bytes not preserved")
	}
	req := httptest.NewRequest("GET", media[1].URL, nil)
	req.AddCookie(cookie)
	req.Header.Set("Range", "bytes=0-3")
	partial := httptest.NewRecorder()
	app.ServeHTTP(partial, req)
	if partial.Code != http.StatusPartialContent || !bytes.Equal(partial.Body.Bytes(), video[:4]) {
		t.Fatal("video range request failed")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	server.db, err = sql.Open("sqlite", "test.db")
	if err != nil {
		t.Fatal(err)
	}
	result = request("GET", "/api/drafts?date=2026-11-19", nil, "", cookie)
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &draft) != nil || len(draft.Media) != 2 || draft.Caption != "Saved caption" {
		t.Fatal("draft/media did not survive database reopen")
	}
	// Saving edited text must retain the existing draft ID and attachments.
	result = request("POST", "/api/drafts", bytes.NewBufferString(`{"date":"2026-11-19","format":"Carousel","caption":"Edited caption"}`), "application/json", cookie)
	var updated Draft
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &updated) != nil || updated.ID != draft.ID {
		t.Fatal("editing changed the draft ID")
	}
	result = upload(fmt.Sprintf("[%d,%d]", media[0].ID, media[1].ID), nil, cookie)
	if result.Code != 200 {
		t.Fatalf("retaining media after edit: %s", result.Body.String())
	}
	result = request("GET", "/api/drafts?date=2026-11-19", nil, "", cookie)
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &updated) != nil || len(updated.Media) != 2 || updated.Caption != "Edited caption" {
		t.Fatal("editing lost saved text or media")
	}
	if result := request("GET", updated.Media[0].URL, nil, "", cookie); !bytes.Equal(result.Body.Bytes(), photo.Bytes()) {
		t.Fatal("editing lost image contents")
	}
	keep := fmt.Sprintf("[%d]", media[1].ID)
	if result := upload(keep, [][]byte{photo.Bytes(), []byte("not media")}, cookie); result.Code != 400 {
		t.Fatal("invalid media accepted")
	}
	files, _ := filepath.Glob(filepath.Join(draftUploadDir, "*"))
	if len(files) != 2 {
		t.Fatal("failed upload left orphan files")
	}
	result = upload(keep, nil, cookie)
	var retained []DraftMedia
	if result.Code != 200 || json.Unmarshal(result.Body.Bytes(), &retained) != nil || len(retained) != 1 || retained[0].ID != media[1].ID {
		t.Fatal("existing media retention failed")
	}
	if result := request("GET", media[0].URL, nil, "", cookie); result.Code != 404 {
		t.Fatal("removed media still available")
	}
	if result := request("DELETE", fmt.Sprintf("/api/drafts/%d", draft.ID), nil, "", other); result.Code != 404 {
		t.Fatal("cross-user delete allowed")
	}
	if result := request("DELETE", fmt.Sprintf("/api/drafts/%d", draft.ID), nil, "", cookie); result.Code != 204 {
		t.Fatal("delete failed")
	}
	if result := request("GET", "/api/drafts?date=2026-11-19", nil, "", cookie); result.Code != 404 {
		t.Fatal("deleted draft still exists")
	}
	files, _ = filepath.Glob(filepath.Join(draftUploadDir, "*"))
	if len(files) != 0 {
		t.Fatal("deleted draft left media files")
	}
	entries, _ := os.ReadDir(draftUploadDir)
	if len(entries) != 0 {
		t.Fatal("unexpected files")
	}
}
