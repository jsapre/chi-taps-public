package domain

import (
	"errors"
	"time"
)

var (
	ErrDuplicateFolderName = errors.New("folder name already exists for this user")
	ErrEmailTaken          = errors.New("email address is already in use")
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
	QuotaBytes     int64     `json:"quota_bytes"`
	UsedBytes      int64     `json:"used_bytes"`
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
	QuotaBytes       int64     `json:"-"`
	UsedBytes        int64     `json:"-"`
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
	UpdatedAt     time.Time `json:"updated_at"`
}

type SearchParams struct {
	UserID    string
	Query     string // FTS Query
	Keyword   string // Exact keyword match
	StartDate *time.Time
	EndDate   *time.Time
}

type Operation string

const (
	CreateNoteOp      Operation = "CRE_N"
	UpdateNoteOp      Operation = "UPD_N"
	DeleteNoteOp      Operation = "DEL_N"
	MoveNotesOp       Operation = "MOV_N"
	BulkDeleteNotesOp Operation = "BULK_DEL_N"
	GetNoteOp         Operation = "GET_N"
	DownloadNoteOp    Operation = "DNLD_N"
	ListNotesOp       Operation = "LIST_N"
	SearchNotesOp     Operation = "SRCH_N"

	DeleteFolderOp Operation = "DEL_F"
	CreateFolderOp Operation = "CRE_F"
	RenameFolderOp Operation = "REN_F"
	GetFoldersOp   Operation = "GET_F"

	UpdatePasswordOp Operation = "UPD_P"
	LoginOp          Operation = "LOGIN"
	Verify2FAOp      Operation = "VERIFY_2FA"
	RegisterOp       Operation = "REG_U"
	GetProfileOp     Operation = "GET_PROF"
	GetQuotaOp       Operation = "GET_QUOTA"
	UpdateProfileOp  Operation = "UPD_PROF"
	VerifyEmailOp    Operation = "VERIFY_EMAIL"
)
