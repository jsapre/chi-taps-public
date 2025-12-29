package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"tnchi.com/goweb/internal/core/domain"
)

type APIClient struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *APIClient) Login(username, password string) error {
	reqBody, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})

	resp, err := c.HTTPClient.Post(c.BaseURL+"/login", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed: %s", string(body))
	}

	var res struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return err
	}

	c.Token = res.Token
	return nil
}

func (c *APIClient) GetFolders() ([]domain.Folder, error) {
	req, _ := http.NewRequest(http.MethodGet, c.BaseURL+"/folders", nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get folders: %d", resp.StatusCode)
	}

	var folders []domain.Folder
	if err := json.NewDecoder(resp.Body).Decode(&folders); err != nil {
		return nil, err
	}
	return folders, nil
}

func (c *APIClient) GetNotes(folderID string) ([]domain.Note, error) {
	url := c.BaseURL + "/notes"
	if folderID != "" {
		url += "?folder_id=" + folderID
	}

	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get notes: %d", resp.StatusCode)
	}

	var notes []domain.Note
	if err := json.NewDecoder(resp.Body).Decode(&notes); err != nil {
		return nil, err
	}
	return notes, nil
}

func (c *APIClient) GetNote(id string) (*domain.Note, error) {
	req, _ := http.NewRequest(http.MethodGet, c.BaseURL+"/notes/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get note: %d", resp.StatusCode)
	}

	var note domain.Note
	if err := json.NewDecoder(resp.Body).Decode(&note); err != nil {
		return nil, err
	}
	return &note, nil
}
func (c *APIClient) Register(username, password string) error {
	reqBody, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})

	resp, err := c.HTTPClient.Post(c.BaseURL+"/register", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("registration failed: %s", string(body))
	}

	return nil
}

func (c *APIClient) CreateFolder(name string) error {
	reqBody, _ := json.Marshal(map[string]string{
		"name": name,
	})

	req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/folders", bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create folder: %s", string(body))
	}
	return nil
}

func (c *APIClient) DeleteFolder(id string) error {
	req, _ := http.NewRequest(http.MethodDelete, c.BaseURL+"/folders/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete folder: %s", string(body))
	}
	return nil
}

func (c *APIClient) RenameFolder(id, name string) error {
	reqBody, _ := json.Marshal(map[string]string{
		"name": name,
	})

	req, _ := http.NewRequest(http.MethodPatch, c.BaseURL+"/folders/"+id, bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to rename folder: %s", string(body))
	}
	return nil
}

func (c *APIClient) CreateBinaryNote(title, folderID, mimeType, base64Data string) error {
	note := &domain.Note{
		Title:      title,
		FolderID:   folderID,
		IsBinary:   true,
		MimeType:   mimeType,
		BodyBinary: []byte(base64Data), // JSON marshaller will Base64 encode it if it's []byte
	}
	// Wait, the domain object has BodyBinary as []byte.
	// The API expects base64 string "body_binary": "...", but Go's json.Marshal handles []byte as Base64 string automatically.

	reqBody, _ := json.Marshal(note)

	req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/notes", bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create binary note: %s", string(body))
	}
	return nil
}

func (c *APIClient) SearchNotes(params domain.SearchParams) ([]domain.Note, error) {
	url := c.BaseURL + "/notes?"
	if params.Query != "" {
		url += "q=" + params.Query + "&"
	}
	if params.Keyword != "" {
		url += "keyword=" + params.Keyword + "&"
	}
	if params.StartDate != nil {
		url += "start_date=" + params.StartDate.Format(time.RFC3339) + "&"
	}
	if params.EndDate != nil {
		url += "end_date=" + params.EndDate.Format(time.RFC3339) + "&"
	}

	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to search notes: %d", resp.StatusCode)
	}

	var notes []domain.Note
	if err := json.NewDecoder(resp.Body).Decode(&notes); err != nil {
		return nil, err
	}
	return notes, nil
}

func (c *APIClient) CreateNote(note *domain.Note) error {
	reqBody, _ := json.Marshal(note)

	req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/notes", bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create note: %s", string(body))
	}
	return nil
}

func (c *APIClient) DeleteNote(id string) error {
	req, _ := http.NewRequest(http.MethodDelete, c.BaseURL+"/notes/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete note: %s", string(body))
	}
	return nil
}
