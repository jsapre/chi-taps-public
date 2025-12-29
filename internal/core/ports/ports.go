package ports

import (
	"tnchi.com/goweb/internal/core/domain"
)

// Driven Ports (Secondary)
type UserRepository interface {
	CreateUser(user *domain.User) error
	GetByUsername(username string) (*domain.User, error)
	GetByID(id string) (*domain.User, error)
}

type FolderRepository interface {
	CreateFolder(folder *domain.Folder) error
	GetFolders(userID string) ([]*domain.Folder, error)
	GetFolder(userID, folderID string) (*domain.Folder, error)
	DeleteFolder(userID, folderID string) error
	// UpdateFolder? - Keeping it simple for CRUD unless requested more
}

type NoteRepository interface {
	CreateNote(note *domain.Note) error
	Update(userID, noteID string, updates map[string]interface{}) error
	Delete(userID, noteID string) error
	Get(userID, noteID string) (*domain.Note, error)
	Search(params domain.SearchParams) ([]*domain.Note, error)
	GetByFolder(userID, folderID string) ([]*domain.Note, error)
	MoveNotes(userID string, noteIDs []string, destFolderID string) error
}

// Driving Ports (Primary) - Services
type AuthService interface {
	Login(username, password string) (string, error)
	Register(username, password string) (*domain.User, error)
}

type NoteService interface {
	CreateNote(note *domain.Note) error
	Get(userID, noteID string) (*domain.Note, error)
	Search(params domain.SearchParams) ([]*domain.Note, error)
	Update(userID, noteID string, updates map[string]interface{}) error
	Delete(userID, noteID string) error
	GetByFolder(userID, folderID string) ([]*domain.Note, error)
	MoveNotes(userID string, noteIDs []string, destFolderID string) error
}

type FolderService interface {
	CreateFolder(name, userID string) (*domain.Folder, error)
	GetFolders(userID string) ([]*domain.Folder, error)
	DeleteFolder(userID, folderID string) error
	// Could add more like RenameFolder
}
