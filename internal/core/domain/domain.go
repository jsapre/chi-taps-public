package domain

import (
	"errors"
	"time"
)

var (
	ErrDuplicateFolderName = errors.New("folder name already exists for this user")
)

type User struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Email          string    `json:"email"`
	Mobile         string    `json:"mobile"`
	DOB            string    `json:"dob"` // Format: YYYY-MM-DD
	EmailVerified  bool      `json:"email_verified"`
	MobileVerified bool      `json:"mobile_verified"`
	TwoFAEnabled   bool      `json:"two_fa_enabled"`
	CreatedAt      time.Time `json:"created_at"`
}

type UserAuthState struct {
	UserID           string    `json:"user_id"`
	PasswordHash     string    `json:"-"`
	EncryptionSecret string    `json:"-"`
	EmailOTP         string    `json:"-"`
	MobileOTP        string    `json:"-"`
	TwoFAOTP         string    `json:"-"`
	EmailOTPExpiry   time.Time `json:"-"`
	MobileOTPExpiry  time.Time `json:"-"`
	TwoFAOTPExpiry   time.Time `json:"-"`
	EmailVerified    bool      `json:"-"`
	MobileVerified   bool      `json:"-"`
	UpdatedAt        time.Time `json:"-"`
}

type Folder struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Note struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	FolderID      string    `json:"folder_id"` // Required
	Title         string    `json:"title"`
	BodyText      string    `json:"body_text"`
	BodyTextEnc   []byte    `json:"-"` // Encrypted blob
	PlaintextBody string    `json:"-"` // Internal use for FTS indexing
	BodyBinary    []byte    `json:"body_binary,omitempty"`
	BodyBinaryEnc []byte    `json:"-"` // Encrypted blob
	MimeType      string    `json:"mime_type,omitempty"`
	IsBinary      bool      `json:"is_binary"`
	Keywords      string    `json:"keywords"`
	CreatedAt     time.Time `json:"created_at"`
}

type SearchParams struct {
	UserID    string
	Query     string // FTS Query
	Keyword   string // Exact keyword match
	StartDate *time.Time
	EndDate   *time.Time
}
