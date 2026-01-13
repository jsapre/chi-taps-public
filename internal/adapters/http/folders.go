package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
	"tnchi.com/goweb/internal/middleware"
)

// FolderHandler handles HTTP requests for folder management.
type FolderHandler struct {
	Service ports.FolderService
}

// CreateFolder handles the request to create a new folder.
func (h *FolderHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "CreateFolder"
	}
	// Expect JSON body: {"name": "Folder Name"}
	type Request struct {
		Name string `json:"name"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	folder, err := h.Service.CreateFolder(req.Name, userID)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicateFolderName) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(folder)
}

// GetFolders handles the request to list all folders for the authenticated user.
func (h *FolderHandler) GetFolders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "GetFolders"
	}
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	folders, err := h.Service.GetFolders(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(folders)
}

// DeleteFolder handles the request to delete a folder by ID.
func (h *FolderHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "DeleteFolder"
	}
	// Extract ID from URL /folders/{id}
	// Simplified parsing for standard net/http mux
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid folder ID", http.StatusBadRequest)
		return
	}
	folderID := parts[len(parts)-1]
	if meta != nil {
		meta.FolderID = folderID
	}

	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.Service.DeleteFolder(userID, folderID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// RenameFolder handles the request to rename an existing folder.
func (h *FolderHandler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadata(ctx)
	if meta != nil {
		meta.Op = "RenameFolder"
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid folder ID", http.StatusBadRequest)
		return
	}
	folderID := parts[len(parts)-1]
	if meta != nil {
		meta.FolderID = folderID
	}
	type Request struct {
		Name string `json:"name"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.Service.RenameFolder(userID, folderID, req.Name); err != nil {
		if errors.Is(err, domain.ErrDuplicateFolderName) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
