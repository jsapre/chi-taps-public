package http

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"time"

	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
	"tnchi.com/goweb/internal/middleware"
)

// NoteHandler handles HTTP requests for note management.
type NoteHandler struct {
	Service ports.NoteService
}

// CreateNote handles the request to create a new note.
func (h *NoteHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "CreateNote"
	}

	var n domain.Note

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB limit
			http.Error(w, "Parse Form Error", http.StatusBadRequest)
			return
		}

		n.Title = r.FormValue("title")
		n.FolderID = r.FormValue("folder_id")
		if meta != nil {
			meta.FolderID = n.FolderID
		}
		n.IsBinary = r.FormValue("is_binary") == "true"

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "File Error", http.StatusBadRequest)
			return
		}
		defer file.Close()

		n.MimeType = header.Header.Get("Content-Type")
		if n.MimeType == "" {
			n.MimeType = "application/octet-stream"
		}

		buf := new(bytes.Buffer)
		if _, err := io.Copy(buf, file); err != nil {
			http.Error(w, "File Read Error", http.StatusInternalServerError)
			return
		}
		n.BodyBinary = buf.Bytes()
	} else {
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, "Invalid Body", http.StatusBadRequest)
			return
		}
		if meta != nil {
			meta.FolderID = n.FolderID
		}
	}

	n.UserID = userID
	// Service handles ID/Time generation if not provided, but we can trust creation there.

	// We used CreateFull in service or just Create. Service has CreateFull helper.
	// But let's use the core port interface.
	// NoteService interface has CreateNote(note).

	if err := h.Service.CreateNote(&n); err != nil {
		http.Error(w, "Create Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}

// GetNotes handles the request to list or search for notes.
func (h *NoteHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "GetNotes"
	}

	folderID := r.URL.Query().Get("folder_id")
	if meta != nil {
		meta.FolderID = folderID
	}
	if folderID != "" {
		notes, err := h.Service.GetByFolder(userID, folderID)
		if err != nil {
			slog.Error("GetByFolder failed", "user_id", userID, "folder_id", folderID, "error", err)
			http.Error(w, "Get By Folder Failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(notes)
		return
	}

	q := r.URL.Query().Get("q")
	keyword := r.URL.Query().Get("keyword")

	// Date parsing
	var start, end *time.Time
	if s := r.URL.Query().Get("start_date"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			start = &t
		}
	}
	if e := r.URL.Query().Get("end_date"); e != "" {
		if t, err := time.Parse(time.RFC3339, e); err == nil {
			end = &t
		}
	}

	params := domain.SearchParams{
		UserID:    userID,
		Query:     q,
		Keyword:   keyword,
		StartDate: start,
		EndDate:   end,
	}

	notes, err := h.Service.Search(params)
	if err != nil {
		slog.Error("Search failed", "user_id", userID, "params", params, "error", err)
		http.Error(w, "Search Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

// GetNote handles the request to retrieve a single note by ID.
func (h *NoteHandler) GetNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "GetNote"
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		http.NotFound(w, r)
		return
	}
	noteID := parts[len(parts)-1]
	if meta != nil {
		meta.NoteID = noteID
	}

	n, err := h.Service.Get(userID, noteID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if n == nil {
		http.NotFound(w, r)
		return
	}

	json.NewEncoder(w).Encode(n)
}

// DeleteNote handles the request to delete a note by ID.
func (h *NoteHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "DeleteNote"
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	noteID := parts[len(parts)-1]
	if meta != nil {
		meta.NoteID = noteID
	}

	if err := h.Service.Delete(userID, noteID); err != nil {
		http.Error(w, "Delete Failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateNote handles the request to update an existing note.
func (h *NoteHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "UpdateNote"
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	noteID := parts[len(parts)-1]
	if meta != nil {
		meta.NoteID = noteID
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid Body", http.StatusBadRequest)
		return
	}

	if err := h.Service.Update(userID, noteID, updates); err != nil {
		http.Error(w, "Update Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

type MoveNotesRequest struct {
	NoteIDs      []string `json:"note_ids"`
	DestFolderID string   `json:"dest_folder_id"`
}

// MoveNotes handles the request to move notes between folders.
func (h *NoteHandler) MoveNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "MoveNotes"
	}

	var req MoveNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}
	if meta != nil {
		meta.FolderID = req.DestFolderID
	}

	if err := h.Service.MoveNotes(userID, req.NoteIDs, req.DestFolderID); err != nil {
		http.Error(w, "Move Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

type BulkDeleteNotesRequest struct {
	NoteIDs []string `json:"note_ids"`
}

// BulkDeleteNotes handles the request to delete multiple notes.
func (h *NoteHandler) BulkDeleteNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserIDKey).(string)
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "BulkDeleteNotes"
	}

	var req BulkDeleteNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	// Service assumes validation of IDs ownership via repository or we trust ID + UserID combo in SQL
	if err := h.Service.BulkDelete(userID, req.NoteIDs); err != nil {
		http.Error(w, "Bulk Delete Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
