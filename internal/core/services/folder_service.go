package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
)

type FolderService struct {
	repo ports.FolderRepository
}

func NewFolderService(repo ports.FolderRepository) *FolderService {
	return &FolderService{repo: repo}
}

func (s *FolderService) CreateFolder(name, userID string) (*domain.Folder, error) {
	if name == "" {
		return nil, errors.New("folder name cannot be empty")
	}

	id := uuid.New().String()
	folder := &domain.Folder{
		ID:        id,
		UserID:    userID,
		Name:      name,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateFolder(folder); err != nil {
		return nil, err
	}

	return folder, nil
}

func (s *FolderService) GetFolders(userID string) ([]*domain.Folder, error) {
	return s.repo.GetFolders(userID)
}

func (s *FolderService) DeleteFolder(userID, folderID string) error {
	return s.repo.DeleteFolder(userID, folderID)
}

func (s *FolderService) RenameFolder(userID, folderID, name string) error {
	if name == "" {
		return errors.New("folder name cannot be empty")
	}
	return s.repo.RenameFolder(userID, folderID, name)
}
