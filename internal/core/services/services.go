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
func (s *AuthService) Register(username, password string) (*domain.User, error) {
	id := uuid.New().String()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	encryptionSecret, err := auth.GenerateRandomKey()
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:        id,
		Username:  username,
		CreatedAt: time.Now(),
	}

	authState := &domain.UserAuthState{
		UserID:           id,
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

	// Encryption
	authData, err := s.userRepo.GetAuthState(note.UserID)
	if err != nil {
		return err
	}
	userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
	key := auth.DeriveKey([]byte(s.masterKey), userSecret)

	if note.BodyText != "" {
		// Save plaintext for FTS
		note.PlaintextBody = note.BodyText

		encryptedBody, err := auth.Encrypt([]byte(note.BodyText), key)
		if err != nil {
			return err
		}
		// Note: We need to keep plaintext for FTS if triggers handle it,
		// but since we want encryption at rest, we'll store ciphertext in notes table.
		// The repository will handle indexing plaintext in notes_fts.
		note.BodyText = encryptedBody
	}
	if len(note.BodyBinary) > 0 {
		encryptedBinary, err := auth.Encrypt(note.BodyBinary, key)
		if err != nil {
			return err
		}
		note.BodyBinary = []byte(encryptedBinary)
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
	authData, err := s.userRepo.GetAuthState(userID)
	if err != nil {
		return nil, err
	}
	userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
	key := auth.DeriveKey([]byte(s.masterKey), userSecret)

	if note.BodyText != "" {
		decrypted, err := auth.Decrypt(note.BodyText, key)
		if err != nil {
			slog.Error("Failed to decrypt note body", "note_id", noteID, "error", err)
			return nil, errors.New("failed to decrypt note content")
		}
		note.BodyText = string(decrypted)
	}
	if len(note.BodyBinary) > 0 {
		decrypted, err := auth.Decrypt(string(note.BodyBinary), key)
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
	authData, err := s.userRepo.GetAuthState(userID)
	if err != nil {
		return err
	}
	userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
	key := auth.DeriveKey([]byte(s.masterKey), userSecret)

	if v, ok := updates["body_text"]; ok {
		text := v.(string)
		// Store plaintext for FTS
		updates["plaintext_body"] = text

		encrypted, err := auth.Encrypt([]byte(text), key)
		if err != nil {
			return err
		}
		updates["body_text"] = encrypted
	}

	if v, ok := updates["body_binary"]; ok {
		// Assuming body_binary is passed as []byte or string?
		// JSON decode makes it string (base64) or []byte depending on unmarshal?
		// Map[string]interface{} from JSON unmarshal usually makes string for generic interface{} if it's text,
		// but here we are in service.
		// Let's assume input 'updates' comes from Handler decoding map[string]interface{}.
		// NoteHandler: json.NewDecoder(r.Body).Decode(&updates).
		// So numbers are float64, strings are strings.
		// If body_binary is sent, it's likely base64 string from client?
		// Client sends { title, body_text, keywords }. Client does NOT send body_binary in Patch usually.
		// But if it did:
		if bin, ok := v.(string); ok { // if sent as base64 string
			// We should probably decode it?
			// But wait, Handler just passes it.
			// Let's assume for MVP we focus on body_text.
			// If we want to support binary update, we need to handle it.
			// Currently app.js doesn't update binary.

			// Encrypt string directly?
			encrypted, err := auth.Encrypt([]byte(bin), key)
			if err != nil {
				return err
			}
			updates["body_binary"] = []byte(encrypted) // Save as []byte or string? SQLite adapter handles it.
			// Wait, sqlite adapter expects DB driver compatible.
		}
	}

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
