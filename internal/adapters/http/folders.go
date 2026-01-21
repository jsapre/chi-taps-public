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
	meta := middleware.GetLogMetadataForOp(ctx, domain.CreateFolderOp)

	// Expect JSON body: {"name": "Folder Name"}
	type Request struct {
		Name string `json:"name"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	folder, err := h.Service.CreateFolder(req.Name, meta.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicateFolderName) {
			JSONError(w, err.Error(), http.StatusConflict)
			return
		}
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(folder)
}

// GetFolders handles the request to list all folders for the authenticated user.
func (h *FolderHandler) GetFolders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.GetFoldersOp)

	folders, err := h.Service.GetFolders(meta.UserID)
	if err != nil {
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(folders)
}

// DeleteFolder handles the request to delete a folder by ID.
func (h *FolderHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.DeleteFolderOp)
	// Extract ID from URL /folders/{id}
	// Simplified parsing for standard net/http mux
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		JSONError(w, "Invalid folder ID", http.StatusBadRequest)
		return
	}
	folderID := parts[len(parts)-1]
	meta.FolderID = folderID

	if err := h.Service.DeleteFolder(meta.UserID, folderID); err != nil {
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// RenameFolder handles the request to rename an existing folder.
func (h *FolderHandler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.RenameFolderOp)
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		JSONError(w, "Invalid folder ID", http.StatusBadRequest)
		return
	}
	folderID := parts[len(parts)-1]
	meta.FolderID = folderID
	type Request struct {
		Name string `json:"name"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.Service.RenameFolder(meta.UserID, folderID, req.Name); err != nil {
		if errors.Is(err, domain.ErrDuplicateFolderName) {
			JSONError(w, err.Error(), http.StatusConflict)
			return
		}
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
