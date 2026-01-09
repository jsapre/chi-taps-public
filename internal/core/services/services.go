// Package services implements the core business logic of the application.
package services

import (
	"encoding/base64"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"tnchi.com/goweb/internal/auth"
	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
)

// _UserSecreteCache stores user secrets for encryption/decryption
var _UserSecreteCache map[string][]byte = make(map[string][]byte)

// AuthService handles user authentication and registration.
type AuthService struct {
	repo      ports.UserRepository
	jwtSecret string
	masterKey string // For AES-256-GCM
}

// NewAuthService creates a new AuthService.
func NewAuthService(repo ports.UserRepository, jwtSecret string, masterKey string) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: jwtSecret,
		masterKey: masterKey,
	}
}

// Login authenticates a user and returns a token if 2FA is not required, or a partial success indicator.
func (s *AuthService) Login(username, password string) (string, bool, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return "", false, err
	}
	if user == nil {
		return "", false, errors.New("invalid credentials")
	}

	authData, err := s.repo.GetAuthState(user.ID)
	if err != nil {
		return "", false, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(authData.PasswordHash), []byte(password)); err != nil {
		return "", false, errors.New("invalid credentials")
	}

	if user.TwoFAEnabled {
		// Generate OTP and return need for 2FA
		otp := "123456" // Mock OTP
		authData.TwoFAOTP = otp
		authData.TwoFAOTPExpiry = time.Now().Add(5 * time.Minute)
		if err := s.repo.UpdateAuthState(authData); err != nil {
			return "", false, err
		}
		// Log OTP for dev/demo
		println("2FA OTP for " + user.Username + ": " + otp)
		return user.ID, true, nil
	}

	token, err := auth.GenerateToken(user.ID, user.Username, s.jwtSecret)
	return token, false, err
}

// Verify2FA verifies the 2FA OTP and returns a JWT token.
func (s *AuthService) Verify2FA(userID, otp string) (string, error) {
	authData, err := s.repo.GetAuthState(userID)
	if err != nil {
		return "", err
	}
	if authData == nil || authData.TwoFAOTP != otp || time.Now().After(authData.TwoFAOTPExpiry) {
		return "", errors.New("invalid or expired OTP")
	}

	user, err := s.repo.GetByID(userID)
	if err != nil {
		return "", err
	}

	return auth.GenerateToken(user.ID, user.Username, s.jwtSecret)
}

// Register creates a new user account.
func (s *AuthService) Register(user *domain.User, password string) (*domain.User, error) {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	encryptionSecret, err := auth.GenerateRandomKey()
	if err != nil {
		return nil, err
	}

	user.CreatedAt = time.Now()

	authState := &domain.UserAuthState{
		UserID:           user.ID,
		PasswordHash:     string(hash),
		EncryptionSecret: base64.StdEncoding.EncodeToString(encryptionSecret),
	}

	if err := s.repo.CreateUser(user, authState); err != nil {
		return nil, err
	}

	return user, nil
}

// NoteService handles note-related operations.
type NoteService struct {
	repo      ports.NoteRepository
	userRepo  ports.UserRepository
	masterKey string
}

// NewNoteService creates a new NoteService.
func NewNoteService(repo ports.NoteRepository, userRepo ports.UserRepository, masterKey string) *NoteService {
	return &NoteService{
		repo:      repo,
		userRepo:  userRepo,
		masterKey: masterKey,
	}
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

	userKey, ok := _UserSecreteCache[note.UserID]
	if !ok {
		// Encryption
		authData, err := s.userRepo.GetAuthState(note.UserID)
		if err != nil {
			return err
		}
		userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
		userKey = auth.DeriveKey([]byte(s.masterKey), userSecret)
		_UserSecreteCache[note.UserID] = userKey
	} else {
		slog.Info("User key found in cache", "user_id", note.UserID)
	}

	if note.BodyText != "" {
		// Save plaintext for FTS
		note.PlaintextBody = note.BodyText

		encryptedBody, err := auth.Encrypt([]byte(note.BodyText), userKey)
		if err != nil {
			return err
		}
		note.BodyTextEnc = encryptedBody
	}
	if len(note.BodyBinary) > 0 {
		encryptedBinary, err := auth.Encrypt(note.BodyBinary, userKey)
		if err != nil {
			return err
		}
		note.BodyBinaryEnc = encryptedBinary
	}

	return s.repo.CreateNote(note)
}

// Get retrieves a single note by ID.
func (s *NoteService) Get(userID, noteID string) (*domain.Note, error) {
	note, err := s.repo.Get(userID, noteID)
	if err != nil || note == nil {
		return note, err
	}

	// Decryption
	userKey, ok := _UserSecreteCache[userID]
	if !ok {
		// Encryption
		authData, err := s.userRepo.GetAuthState(userID)
		if err != nil {
			return nil, err
		}
		userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
		userKey = auth.DeriveKey([]byte(s.masterKey), userSecret)
		_UserSecreteCache[userID] = userKey
	} else {
		slog.Info("User key found in cache", "user_id", userID)
	}

	if len(note.BodyTextEnc) > 0 && !note.IsBinary {
		decrypted, err := auth.Decrypt(note.BodyTextEnc, userKey)
		if err != nil {
			slog.Error("Failed to decrypt note body", "note_id", noteID, "error", err)
			return nil, errors.New("failed to decrypt note content")
		}
		note.BodyText = string(decrypted)
	}
	if len(note.BodyBinaryEnc) > 0 && note.IsBinary {
		decrypted, err := auth.Decrypt(note.BodyBinaryEnc, userKey)
		if err != nil {
			slog.Error("Failed to decrypt note binary", "note_id", noteID, "error", err)
			return nil, errors.New("failed to decrypt note content")
		}
		note.BodyBinary = decrypted
	}

	return note, nil
}

// Search performs a search for notes based on criteria.
func (s *NoteService) Search(params domain.SearchParams) ([]*domain.Note, error) {
	return s.repo.Search(params)
}

// Update modifies an existing note.
// Update modifies an existing note.
func (s *NoteService) Update(userID, noteID string, updates map[string]interface{}) error {
	// Encryption Logic
	userKey, ok := _UserSecreteCache[userID]
	if !ok {
		// Encryption
		authData, err := s.userRepo.GetAuthState(userID)
		if err != nil {
			return err
		}
		userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
		userKey = auth.DeriveKey([]byte(s.masterKey), userSecret)
		_UserSecreteCache[userID] = userKey
	} else {
		slog.Info("User key found in cache", "user_id", userID)
	}

	if v, ok := updates["body_text"]; ok {
		text := v.(string)
		// Store plaintext for FTS
		updates["plaintext_body"] = text

		encrypted, err := auth.Encrypt([]byte(text), userKey)
		if err != nil {
			return err
		}
		updates["body_text_enc"] = encrypted
		delete(updates, "body_text")
	}

	// If we are updating title or keywords but NOT body_text, we must provide the existing plaintext body
	// to the adapter so it can update the contentless FTS index correctly (delete old, insert new).
	// Contentless FTS requires all columns for the insert.
	// We check if body_text is missing but title/keywords are present.
	_, hasBody := updates["body_text_enc"] // Check if we already encrypted it
	_, hasTitle := updates["title"]
	_, hasKeywords := updates["keywords"]

	if (hasTitle || hasKeywords) && !hasBody {
		// Need to fetch current note to get body
		currentNote, err := s.Get(userID, noteID) // Get decrypts body
		if err != nil {
			return err
		}
		if currentNote != nil && !currentNote.IsBinary {
			updates["plaintext_body"] = currentNote.BodyText
		} else {
			updates["plaintext_body"] = ""
		}
	}

	return s.repo.Update(userID, noteID, updates)
}

// BulkDelete removes multiple notes.
func (s *NoteService) BulkDelete(userID string, noteIDs []string) error {
	return s.repo.BulkDelete(userID, noteIDs)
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
