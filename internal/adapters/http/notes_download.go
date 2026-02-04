package http

import (
	"fmt"
	"net/http"
	"strings"

	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/middleware"
)

// DownloadNote handles binary note downloads
func (h *NoteHandler) DownloadNote(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.DownloadNoteOp)
	path := r.URL.Path
	parts := strings.Split(path, "/")

	// Path is /notes/:id/download
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}
	noteID := parts[2]
	meta.NoteID = noteID

	note, err := h.Service.Get(meta.UserID, noteID)
	if err != nil || note == nil {
		http.NotFound(w, r)
		return
	}

	if !note.IsBinary || len(note.BodyBinary) == 0 {
		http.Error(w, "Not a binary note", http.StatusBadRequest)
		return
	}

	// Set appropriate headers
	w.Header().Set("Content-Type", note.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", note.Title))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(note.BodyBinary)))

	w.Write(note.BodyBinary)
}
