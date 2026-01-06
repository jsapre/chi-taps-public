package sqlite

import (
	"os"
	"path/filepath"
	"testing"

	"tnchi.com/goweb/config"
	"tnchi.com/goweb/internal/core/domain"
)

func TestSqliteAdapter(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "sqlite_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath1 := filepath.Join(tmpDir, "test1.db")
	dbPath2 := filepath.Join(tmpDir, "test2.db")

	cfg := &config.Config{
		DBPaths: []string{dbPath1, dbPath2},
	}

	adapter, err := NewAdapter(cfg)
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	// Test User Creation
	user := &domain.User{
		ID:       "u1",
		Username: "testuser",
	}
	auth := &domain.UserAuthState{
		UserID:       "u1",
		PasswordHash: "hash",
	}
	err = adapter.CreateUser(user, auth)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// Test Get User
	found, err := adapter.GetByUsername("testuser")
	if err != nil || found == nil {
		t.Fatalf("GetByUsername failed: %v", err)
	}
	if found.ID != user.ID {
		t.Errorf("Expected user ID %s, got %s", user.ID, found.ID)
	}

	// Test Folder Creation
	folder := &domain.Folder{
		ID:     "f1",
		UserID: "u1",
		Name:   "Test Folder",
	}
	err = adapter.CreateFolder(folder)
	if err != nil {
		t.Fatalf("CreateFolder failed: %v", err)
	}

	// Test Note Creation
	note := &domain.Note{
		ID:       "n1",
		UserID:   "u1",
		FolderID: "f1",
		Title:    "Test Note",
		BodyText: "Content",
	}
	err = adapter.CreateNote(note)
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}

	// Test Search
	params := domain.SearchParams{UserID: "u1", Query: "Test"}
	results, err := adapter.Search(params)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("Expected 1 search result, got %d", len(results))
	}
}
