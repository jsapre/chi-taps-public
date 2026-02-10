// Package services implements the core business logic of the application.
package services

import (
	"encoding/base64"
	"errors"
	"log/slog"
	"regexp"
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

	if !authData.EmailVerified {
		return "", false, errors.New("email not verified")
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

	slog.Info("Successful login", "username", user.Username, "user_id", user.ID)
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

func (s *AuthService) Register(user *domain.User, password, humanToken string) (*domain.User, error) {
	if humanToken != "human-verified" {
		return nil, errors.New("human detection failed, please try again")
	}

	if err := s.validateUser(user, password, true); err != nil {
		return nil, err
	}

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

	// Generate Email OTP
	emailOTP, err := auth.GenerateRandomHexStr(6)
	if err != nil {
		return nil, err
	}
	emailOTPExpiry := time.Now().Add(12 * time.Hour)

	user.CreatedAt = time.Now()

	authState := &domain.UserAuthState{
		UserID:           user.ID,
		PasswordHash:     string(hash),
		EncryptionSecret: base64.StdEncoding.EncodeToString(encryptionSecret),
		EmailOTP:         emailOTP,
		EmailOTPExpiry:   emailOTPExpiry,
		EmailVerified:    false,
	}

	// Log OTP for dev
	slog.Info("Registration Email OTP", "username", user.Username, "otp", emailOTP)

	if err := s.repo.CreateUser(user, authState); err != nil {
		return nil, err
	}

	return user, nil
}

// GetProfile retrieves the user profile.
func (s *AuthService) GetProfile(userID string) (*domain.User, error) {
	return s.repo.GetByID(userID)
}

// UpdateProfile updates the user profile.
func (s *AuthService) UpdateProfile(userID string, updates map[string]interface{}) error {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// Create a copy of the user to validate updates
	updatedUser := *user

	if v, ok := updates["first_name"]; ok {
		updatedUser.FirstName = v.(string)
	}
	if v, ok := updates["last_name"]; ok {
		updatedUser.LastName = v.(string)
	}
	if v, ok := updates["email"]; ok {
		updatedUser.Email = v.(string)
	}
	if v, ok := updates["mobile"]; ok {
		updatedUser.Mobile = v.(string)
	}
	if v, ok := updates["dob"]; ok {
		updatedUser.DOB = v.(string)
	}

	// Validate the updated user (skipping password check)
	if err := s.validateUser(&updatedUser, "", false); err != nil {
		return err
	}

	emailChanged := false

	if v, ok := updates["first_name"]; ok {
		user.FirstName = v.(string)
	}
	if v, ok := updates["last_name"]; ok {
		user.LastName = v.(string)
	}
	if v, ok := updates["email"]; ok {
		if user.Email != v.(string) {
			user.Email = v.(string)
			user.EmailVerified = false
			emailChanged = true
		}
	}
	if v, ok := updates["mobile"]; ok {
		if user.Mobile != v.(string) {
			user.Mobile = v.(string)
			user.MobileVerified = false
		}
	}
	if v, ok := updates["dob"]; ok {
		user.DOB = v.(string)
	}

	if err := s.repo.UpdateUser(user); err != nil {
		return err
	}

	// Also update user_auth_state verified status and generate OTP if email changed
	if emailChanged {
		authData, err := s.repo.GetAuthState(userID)
		if err == nil && authData != nil {
			authData.EmailVerified = false
			authData.EmailOTP, err = auth.GenerateRandomHexStr(6)
			if err != nil {
				return err
			}
			authData.EmailOTPExpiry = time.Now().Add(1 * time.Hour)
			_ = s.repo.UpdateAuthState(authData)
			slog.Info("Email change OTP", "userID", userID, "otp", authData.EmailOTP)
		}
	}

	return nil
}

// VerifyEmail verifies the user's email using an OTP.
func (s *AuthService) VerifyEmail(username, otp string) error {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	authData, err := s.repo.GetAuthState(user.ID)
	if err != nil {
		return err
	}
	if authData == nil {
		return errors.New("auth data not found")
	}

	if authData.EmailOTP != otp {
		return errors.New("invalid verification code")
	}

	if time.Now().After(authData.EmailOTPExpiry) {
		return errors.New("verification code expired")
	}

	authData.EmailVerified = true
	authData.EmailOTP = "" // Clear used OTP
	if err := s.repo.UpdateAuthState(authData); err != nil {
		return err
	}

	// Also update users table for consistency
	user.EmailVerified = true
	_ = s.repo.UpdateUser(user)

	return nil
}

// UpdatePassword updates the user's password.
func (s *AuthService) UpdatePassword(userID, oldPassword, newPassword string) error {
	authData, err := s.repo.GetAuthState(userID)
	if err != nil {
		return err
	}
	if authData == nil {
		return errors.New("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(authData.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("invalid old password")
	}

	if len(newPassword) < 10 {
		return errors.New("new password must be at least 10 characters long")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(userID, string(hash))
}

func (s *AuthService) validateUser(user *domain.User, password string, isNew bool) error {
	if len(user.Username) < 5 {
		return errors.New("username must be at least 5 characters long")
	}

	if isNew && len(password) < 10 {
		return errors.New("password must be at least 10 characters long")
	}

	if user.FirstName == "" {
		return errors.New("first name cannot be blank")
	}
	if user.LastName == "" {
		return errors.New("last name cannot be blank")
	}

	if user.Email == "" {
		return errors.New("email cannot be blank")
	}

	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	if !emailRegex.MatchString(user.Email) {
		return errors.New("invalid email format")
	}

	// Check if email already exists
	existing, err := s.repo.GetByEmail(user.Email)
	if err != nil {
		return err
	}
	if existing != nil && existing.ID != user.ID {
		return domain.ErrEmailTaken
	}

	return nil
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
	if len(note.Title) > 100 {
		return errors.New("title must be at most 100 characters long")
	}
	if len(note.Keywords) > 100 {
		return errors.New("keywords must be at most 100 characters long")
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
		slog.Debug("User key found in cache", "user_id", note.UserID)
	}

	// For binary notes, ensure no text encryption happens
	if note.IsBinary {
		note.BodyText = ""
		note.BodyTextEnc = nil
		note.PlaintextBody = ""
	} else if note.BodyText != "" {
		// Save plaintext for FTS (only for non-binary notes)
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
		slog.Debug("User key found in cache", "user_id", userID)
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

// Update modifies an existing note with change detection.
func (s *NoteService) Update(userID, noteID string, updates map[string]interface{}) error {
	// 1. Get current note to detect changes
	current, err := s.Get(userID, noteID)
	if err != nil || current == nil {
		return errors.New("note not found")
	}

	// 2. Check what changed
	titleChanged := false
	if newTitle, ok := updates["title"].(string); ok && newTitle != current.Title {
		if len(newTitle) > 100 {
			return errors.New("title must be at most 100 characters long")
		}
		titleChanged = true
	}

	keywordsChanged := false
	if newKeywords, ok := updates["keywords"].(string); ok && newKeywords != current.Keywords {
		if len(newKeywords) > 100 {
			return errors.New("keywords must be at most 100 characters long")
		}
		keywordsChanged = true
	}

	bodyChanged := false
	newBodyText := ""
	if newBody, ok := updates["body_text"].(string); ok {
		newBodyText = newBody
		bodyChanged = newBody != current.BodyText
	}

	// 3. Skip if nothing changed
	if !titleChanged && !keywordsChanged && !bodyChanged {
		slog.Info("No changes detected, skipping update", "note_id", noteID)
		return nil
	}

	// 4. Get encryption key if needed
	userKey, ok := _UserSecreteCache[userID]
	if !ok {
		authData, err := s.userRepo.GetAuthState(userID)
		if err != nil {
			return err
		}
		userSecret, _ := base64.StdEncoding.DecodeString(authData.EncryptionSecret)
		userKey = auth.DeriveKey([]byte(s.masterKey), userSecret)
		_UserSecreteCache[userID] = userKey
	}

	// 5. Encrypt body if it changed
	if bodyChanged && !current.IsBinary {
		updates["plaintext_body"] = newBodyText
		encrypted, err := auth.Encrypt([]byte(newBodyText), userKey)
		if err != nil {
			return err
		}
		updates["body_text_enc"] = encrypted
		delete(updates, "body_text")
	}

	// 6. Provide old values for FTS update
	if titleChanged || keywordsChanged || bodyChanged {
		updates["old_plaintext_body"] = current.BodyText
		updates["old_title"] = current.Title
		updates["old_keywords"] = current.Keywords
		if !bodyChanged {
			updates["plaintext_body"] = current.BodyText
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
