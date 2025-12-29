package domain

import (
	"errors"
	"time"
)

var (
	ErrDuplicateFolderName = errors.New("folder name already exists for this user")
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

type Folder struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Note struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	FolderID   string    `json:"folder_id"` // Required
	Title      string    `json:"title"`
	BodyText   string    `json:"body_text"`
	BodyBinary []byte    `json:"body_binary,omitempty"`
	MimeType   string    `json:"mime_type,omitempty"`
	IsBinary   bool      `json:"is_binary"`
	Keywords   string    `json:"keywords"`
	CreatedAt  time.Time `json:"created_at"`
}

type SearchParams struct {
	UserID    string
	Query     string // FTS Query
	Keyword   string // Exact keyword match
	StartDate *time.Time
	EndDate   *time.Time
}
