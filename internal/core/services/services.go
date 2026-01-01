// Package services implements the core business logic of the application.
package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"tnchi.com/goweb/internal/auth"
	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
)

// AuthService handles user authentication and registration.
type AuthService struct {
	repo      ports.UserRepository
	jwtSecret string
}

// NewAuthService creates a new AuthService.
func NewAuthService(repo ports.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

// Login authenticates a user and returns a JWT token.
func (s *AuthService) Login(username, password string) (string, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return auth.GenerateToken(user.ID, user.Username, s.jwtSecret)
}

// Register creates a new user account.
func (s *AuthService) Register(username, password string) (*domain.User, error) {
	// Domain logic: ID generation could be here or passed in.
	// Let's generate here for clean service API.
	id := uuid.New().String()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           id,
		Username:     username,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

// NoteService handles note-related operations.
type NoteService struct {
	repo ports.NoteRepository
}

// NewNoteService creates a new NoteService.
func NewNoteService(repo ports.NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

// CreateNote saves a new note to the repository.
func (s *NoteService) CreateNote(note *domain.Note) error {
	if note.FolderID == "" {
		return errors.New("note must belong to a folder")
	}
	if note.ID == "" {
		note.ID = uuid.New().String()
	}
	note.CreatedAt = time.Now()
	// Validation domain logic could go here
	return s.repo.CreateNote(note)
}

// Get retrieves a single note by ID.
func (s *NoteService) Get(userID, noteID string) (*domain.Note, error) {
	return s.repo.Get(userID, noteID)
}

// Search performs a search for notes based on criteria.
func (s *NoteService) Search(params domain.SearchParams) ([]*domain.Note, error) {
	return s.repo.Search(params)
}

// Update modifies an existing note.
func (s *NoteService) Update(userID, noteID string, updates map[string]interface{}) error {
	return s.repo.Update(userID, noteID, updates)
}

// Delete removes a note from the repository.
func (s *NoteService) Delete(userID, noteID string) error {
	return s.repo.Delete(userID, noteID)
}

// GetByFolder retrieves all notes in a specific folder.
func (s *NoteService) GetByFolder(userID, folderID string) ([]*domain.Note, error) {
	return s.repo.GetByFolder(userID, folderID)
}

// MoveNotes moves multiple notes to a different folder.
func (s *NoteService) MoveNotes(userID string, noteIDs []string, destFolderID string) error {
	if destFolderID == "" {
		return errors.New("destination folder id is required")
	}
	if len(noteIDs) == 0 {
		return nil
	}
	return s.repo.MoveNotes(userID, noteIDs, destFolderID)
}
