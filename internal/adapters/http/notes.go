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
	meta := middleware.GetLogMetadataForOp(ctx, domain.CreateNoteOp)

	var n domain.Note

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB limit
			JSONError(w, "Parse Form Error", http.StatusBadRequest)
			return
		}

		n.Title = r.FormValue("title")
		n.FolderID = r.FormValue("folder_id")
		meta.FolderID = n.FolderID
		n.IsBinary = true // Implicitly true for file uploads

		file, header, err := r.FormFile("file")
		if err != nil {
			JSONError(w, "File Error", http.StatusBadRequest)
			return
		}
		defer file.Close()

		n.MimeType = header.Header.Get("Content-Type")
		if n.MimeType == "" {
			n.MimeType = "application/octet-stream"
		}

		buf := new(bytes.Buffer)
		if _, err := io.Copy(buf, file); err != nil {
			JSONError(w, "File Read Error", http.StatusInternalServerError)
			return
		}
		n.BodyBinary = buf.Bytes()
	} else {
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			JSONError(w, "Invalid Body", http.StatusBadRequest)
			return
		}
		meta.FolderID = n.FolderID
	}

	n.UserID = meta.UserID
	// Service handles ID/Time generation if not provided, but we can trust creation there.

	// We used CreateFull in service or just Create. Service has CreateFull helper.
	// But let's use the core port interface.
	// NoteService interface has CreateNote(note).

	if err := h.Service.CreateNote(&n); err != nil {
		JSONError(w, "Create Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}

// GetNotes handles the request to list or search for notes.
func (h *NoteHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.ListNotesOp)

	folderID := r.URL.Query().Get("folder_id")
	meta.FolderID = folderID
	// List by folder
	if folderID != "" {
		notes, err := h.Service.GetByFolder(meta.UserID, folderID)
		if err != nil {
			slog.Error("GetByFolder failed", "user_id", meta.UserID, "folder_id", folderID, "error", err)
			JSONError(w, "Get By Folder Failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(notes)
		return
	}
	// Search
	meta.Op = domain.SearchNotesOp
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
		UserID:    meta.UserID,
		Query:     q,
		Keyword:   keyword,
		StartDate: start,
		EndDate:   end,
	}

	notes, err := h.Service.Search(params)
	if err != nil {
		slog.Error("Search failed", "user_id", meta.UserID, "params", params, "error", err)
		JSONError(w, "Search Failed: "+err.Error(), http.StatusInternalServerError)
		return
	} else {
		slog.Info("Search Successful", "user_id", meta.UserID, "params", params, "# of notes", len(notes))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

// GetNote handles the request to retrieve a single note by ID.
func (h *NoteHandler) GetNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.GetNoteOp)
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		http.NotFound(w, r)
		return
	}
	noteID := parts[len(parts)-1]
	meta.NoteID = noteID

	n, err := h.Service.Get(meta.UserID, noteID)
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
	meta := middleware.GetLogMetadataForOp(ctx, domain.DeleteNoteOp)
	path := r.URL.Path
	parts := strings.Split(path, "/")
	noteID := parts[len(parts)-1]
	meta.NoteID = noteID

	if err := h.Service.Delete(meta.UserID, noteID); err != nil {
		JSONError(w, "Delete Failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateNote handles the request to update an existing note.
func (h *NoteHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.UpdateNoteOp)
	path := r.URL.Path
	parts := strings.Split(path, "/")
	noteID := parts[len(parts)-1]
	meta.NoteID = noteID

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		JSONError(w, "Invalid Body", http.StatusBadRequest)
		return
	}

	if err := h.Service.Update(meta.UserID, noteID, updates); err != nil {
		JSONError(w, "Update Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Fetch the updated note to return it
	updatedNote, err := h.Service.Get(meta.UserID, noteID)
	if err != nil {
		// Update succeeded but fetch failed. Return 200 OK but log error, or just empty body?
		// Frontend expects body. Let's error if we can't get it, or just return OK and let frontend handle empty (but frontend code expects JSON).
		// Better to return 500 if we can't fetch it, effectively.
		slog.Error("Failed to fetch updated note", "error", err)
		JSONError(w, "Update succeeded but failed to fetch result", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedNote)
}

type MoveNotesRequest struct {
	NoteIDs      []string `json:"note_ids"`
	DestFolderID string   `json:"dest_folder_id"`
}

// MoveNotes handles the request to move notes between folders.
func (h *NoteHandler) MoveNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.MoveNotesOp)

	var req MoveNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}
	meta.FolderID = req.DestFolderID

	if err := h.Service.MoveNotes(meta.UserID, req.NoteIDs, req.DestFolderID); err != nil {
		JSONError(w, "Move Failed: "+err.Error(), http.StatusInternalServerError)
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
	meta := middleware.GetLogMetadataForOp(ctx, domain.BulkDeleteNotesOp)

	var req BulkDeleteNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	// Service assumes validation of IDs ownership via repository or we trust ID + UserID combo in SQL
	if err := h.Service.BulkDelete(meta.UserID, req.NoteIDs); err != nil {
		JSONError(w, "Bulk Delete Failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
