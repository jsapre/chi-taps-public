package ports

import (
	"tnchi.com/goweb/internal/core/domain"
)

// Driven Ports (Secondary)
type UserRepository interface {
	CreateUser(user *domain.User, auth *domain.UserAuthState) error
	GetByUsername(username string) (*domain.User, error)
	GetByEmail(email string) (*domain.User, error)
	GetByID(id string) (*domain.User, error)
	GetAuthState(userID string) (*domain.UserAuthState, error)
	UpdateAuthState(auth *domain.UserAuthState) error
	UpdateUser(user *domain.User) error
	UpdatePassword(userID, passwordHash string) error
}

type FolderRepository interface {
	CreateFolder(folder *domain.Folder) error
	GetFolders(userID string) ([]*domain.Folder, error)
	GetFolder(userID, folderID string) (*domain.Folder, error)
	DeleteFolder(userID, folderID string) error
	RenameFolder(userID, folderID, name string) error
}

type NoteRepository interface {
	CreateNote(note *domain.Note) error
	Update(userID, noteID string, updates map[string]interface{}) error
	Delete(userID, noteID string) error
	Get(userID, noteID string) (*domain.Note, error)
	Search(params domain.SearchParams) ([]*domain.Note, error)
	GetByFolder(userID, folderID string) ([]*domain.Note, error)
	MoveNotes(userID string, noteIDs []string, destFolderID string) error
	BulkDelete(userID string, noteIDs []string) error
}

// Driving Ports (Primary) - Services
type AuthService interface {
	Login(username, password string) (string, bool, error) // Returns token OR userID, needs2FA, error
	Register(user *domain.User, password, humanToken string) (*domain.User, error)
	Verify2FA(userID, otp string) (string, error)
	GetProfile(userID string) (*domain.User, error)
	UpdateProfile(userID string, updates map[string]interface{}) error
	UpdatePassword(userID, oldPassword, newPassword string) error
	VerifyEmail(username, otp string) error
}

type NoteService interface {
	CreateNote(note *domain.Note) error
	Get(userID, noteID string) (*domain.Note, error)
	Search(params domain.SearchParams) ([]*domain.Note, error)
	Update(userID, noteID string, updates map[string]interface{}) error
	Delete(userID, noteID string) error
	GetByFolder(userID, folderID string) ([]*domain.Note, error)
	MoveNotes(userID string, noteIDs []string, destFolderID string) error
	BulkDelete(userID string, noteIDs []string) error
}

type FolderService interface {
	CreateFolder(name, userID string) (*domain.Folder, error)
	GetFolders(userID string) ([]*domain.Folder, error)
	DeleteFolder(userID, folderID string) error
	RenameFolder(userID, folderID, name string) error
}
