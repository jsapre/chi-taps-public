package services

import (
	"errors"
	"testing"

	"tnchi.com/goweb/internal/core/domain"
)

// MockUserRepository implements ports.UserRepository
type MockUserRepository struct {
	users map[string]*domain.User
	auth  map[string]*domain.UserAuthState
}

func (m *MockUserRepository) CreateUser(user *domain.User, auth *domain.UserAuthState) error {
	if _, ok := m.users[user.Username]; ok {
		return errors.New("already exists")
	}
	m.users[user.Username] = user
	m.auth[user.ID] = auth
	return nil
}

func (m *MockUserRepository) GetByUsername(username string) (*domain.User, error) {
	return m.users[username], nil
}

func (m *MockUserRepository) GetByEmail(email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) GetByID(id string) (*domain.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) GetAuthState(userID string) (*domain.UserAuthState, error) {
	return m.auth[userID], nil
}

func (m *MockUserRepository) UpdateAuthState(auth *domain.UserAuthState) error {
	m.auth[auth.UserID] = auth
	return nil
}

func (m *MockUserRepository) UpdateUser(user *domain.User) error {
	for k, u := range m.users {
		if u.ID == user.ID {
			m.users[k] = user
			break
		}
	}
	return nil
}

func (m *MockUserRepository) UpdatePassword(userID, passwordHash string) error {
	if a, ok := m.auth[userID]; ok {
		a.PasswordHash = passwordHash
	}
	return nil
}

func TestAuthService_Register(t *testing.T) {
	repo := &MockUserRepository{users: make(map[string]*domain.User), auth: make(map[string]*domain.UserAuthState)}
	svc := NewAuthService(repo, "secret", "masterkey")

	user, err := svc.Register(&domain.User{
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
		Email:     "test@example.com",
	}, "password123", "human-verified")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username testuser, got %s", user.Username)
	}

	if user.ID == "" {
		t.Error("Expected user ID to be generated")
	}
}

func TestAuthService_Login(t *testing.T) {
	repo := &MockUserRepository{users: make(map[string]*domain.User), auth: make(map[string]*domain.UserAuthState)}
	svc := NewAuthService(repo, "secret", "masterkey")

	user, _ := svc.Register(&domain.User{
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
		Email:     "test@example.com",
	}, "password123", "human-verified")

	// Must verify email before login
	_ = svc.VerifyEmail(user.Username, "112233")

	token, needs2FA, err := svc.Login("testuser", "password123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if needs2FA {
		t.Error("Expected no 2FA for default user")
	}

	if token == "" {
		t.Error("Expected token, got empty string")
	}

	_, _, err = svc.Login("testuser", "wrongpassword")
	if err == nil {
		t.Error("Expected error for wrong password, got nil")
	}
}

// MockNoteRepository implements ports.NoteRepository
type MockNoteRepository struct {
	notes map[string]*domain.Note
}

func (m *MockNoteRepository) CreateNote(note *domain.Note) error {
	m.notes[note.ID] = note
	return nil
}

func (m *MockNoteRepository) Get(userID, noteID string) (*domain.Note, error) {
	n, ok := m.notes[noteID]
	if ok && n.UserID == userID {
		return n, nil
	}
	return nil, nil
}

func (m *MockNoteRepository) Search(params domain.SearchParams) ([]*domain.Note, error) {
	var result []*domain.Note
	for _, n := range m.notes {
		if n.UserID == params.UserID {
			result = append(result, n)
		}
	}
	return result, nil
}

func (m *MockNoteRepository) Update(userID, noteID string, updates map[string]interface{}) error {
	return nil
}

func (m *MockNoteRepository) Delete(userID, noteID string) error {
	delete(m.notes, noteID)
	return nil
}

func (m *MockNoteRepository) GetByFolder(userID, folderID string) ([]*domain.Note, error) {
	var result []*domain.Note
	for _, n := range m.notes {
		if n.UserID == userID && n.FolderID == folderID {
			result = append(result, n)
		}
	}
	return result, nil
}

func (m *MockNoteRepository) MoveNotes(userID string, noteIDs []string, destFolderID string) error {
	for _, id := range noteIDs {
		if n, ok := m.notes[id]; ok && n.UserID == userID {
			n.FolderID = destFolderID
		}
	}
	return nil
}

func (m *MockNoteRepository) BulkDelete(userID string, noteIDs []string) error {
	for _, id := range noteIDs {
		if n, ok := m.notes[id]; ok && n.UserID == userID {
			delete(m.notes, id)
		}
	}
	return nil
}

func TestNoteService_CreateNote(t *testing.T) {
	repo := &MockNoteRepository{notes: make(map[string]*domain.Note)}
	userRepo := &MockUserRepository{users: make(map[string]*domain.User), auth: make(map[string]*domain.UserAuthState)}
	svc := NewNoteService(repo, userRepo, "masterkey")

	// Pre-create user and auth state for encryption
	userRepo.CreateUser(&domain.User{ID: "user1", Username: "user1"}, &domain.UserAuthState{UserID: "user1", EncryptionSecret: "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY="})

	note := &domain.Note{
		UserID:   "user1",
		FolderID: "folder1",
		Title:    "Test Note",
		BodyText: "Hello World",
	}

	err := svc.CreateNote(note)
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}

	if note.ID == "" {
		t.Error("Expected note ID to be generated")
	}

	if len(repo.notes) != 1 {
		t.Errorf("Expected 1 note in repo, got %d", len(repo.notes))
	}

	// Test validation
	err = svc.CreateNote(&domain.Note{UserID: "user1"})
	if err == nil {
		t.Error("Expected error for missing folder ID, got nil")
	}
}

func TestNoteService_MoveNotes(t *testing.T) {
	repo := &MockNoteRepository{notes: make(map[string]*domain.Note)}
	userRepo := &MockUserRepository{users: make(map[string]*domain.User), auth: make(map[string]*domain.UserAuthState)}
	svc := NewNoteService(repo, userRepo, "masterkey")

	n1 := &domain.Note{ID: "n1", UserID: "u1", FolderID: "f1"}
	n2 := &domain.Note{ID: "n2", UserID: "u1", FolderID: "f1"}
	repo.notes["n1"] = n1
	repo.notes["n2"] = n2

	err := svc.MoveNotes("u1", []string{"n1", "n2"}, "f2")
	if err != nil {
		t.Fatalf("MoveNotes failed: %v", err)
	}

	if n1.FolderID != "f2" || n2.FolderID != "f2" {
		t.Error("Notes were not moved to destination folder")
	}
}

// MockFolderRepository implements ports.FolderRepository
type MockFolderRepository struct {
	folders map[string]*domain.Folder
}

func (m *MockFolderRepository) CreateFolder(folder *domain.Folder) error {
	m.folders[folder.ID] = folder
	return nil
}

func (m *MockFolderRepository) GetFolders(userID string) ([]*domain.Folder, error) {
	var result []*domain.Folder
	for _, f := range m.folders {
		if f.UserID == userID {
			result = append(result, f)
		}
	}
	return result, nil
}

func (m *MockFolderRepository) GetFolder(userID, folderID string) (*domain.Folder, error) {
	f, ok := m.folders[folderID]
	if ok && f.UserID == userID {
		return f, nil
	}
	return nil, nil
}

func (m *MockFolderRepository) DeleteFolder(userID, folderID string) error {
	delete(m.folders, folderID)
	return nil
}

func (m *MockFolderRepository) RenameFolder(userID, folderID, name string) error {
	if f, ok := m.folders[folderID]; ok && f.UserID == userID {
		f.Name = name
	}
	return nil
}

func TestFolderService_CreateFolder(t *testing.T) {
	repo := &MockFolderRepository{folders: make(map[string]*domain.Folder)}
	svc := NewFolderService(repo)

	folder, err := svc.CreateFolder("My Folder", "user1")
	if err != nil {
		t.Fatalf("CreateFolder failed: %v", err)
	}

	if folder.Name != "My Folder" {
		t.Errorf("Expected folder name My Folder, got %s", folder.Name)
	}

	if folder.ID == "" {
		t.Error("Expected folder ID to be generated")
	}

	// Test empty name validation
	_, err = svc.CreateFolder("", "user1")
	if err == nil {
		t.Error("Expected error for empty folder name, got nil")
	}
}
