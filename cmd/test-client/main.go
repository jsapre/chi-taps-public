package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	_baseURL    = "http://localhost:8080"
	_bodyLength = 30000
)

var _bodyText string

func init() {
	_bodyText = genBodyText(false, _bodyLength)
}

type User struct {
	Username         string
	Token            string
	UserID           string
	FolderIDs        []string
	NoteIDs          []string
	NoteIDToFolderID map[string]string   // NoteID -> FolderID
	FolderIDToNoteID map[string][]string // FolderID -> []NoteID
	mu               sync.RWMutex
}

func main() {
	numUsers := 200
	duration := 120 * time.Second
	rate := vegeta.Rate{Freq: 400, Per: time.Second}

	fmt.Printf("Starting load test with %d users at %d req/s for %v\n", numUsers, rate.Freq, duration)

	// 1. Prepare Users
	users := prepareUsers(numUsers)
	if len(users) == 0 {
		fmt.Println("Failed to prepare users")
		os.Exit(1)
	}
	var sizeToggle bool // Toggle between small and large body text
	// 2. Define custom targeter for CRUD flow
	targeter := func(tgt *vegeta.Target) error {
		uIdx := rand.Intn(len(users))
		user := users[uIdx]

		// Weighted Operation Selection
		type weightedOp struct {
			name   string
			weight int
		}

		var opPool []string
		addOp := func(name string, weight int) {
			for i := 0; i < weight; i++ {
				opPool = append(opPool, name)
			}
		}

		addOp("get_folders", 2)
		addOp("search", 2)
		addOp("get_notes", 3)

		user.mu.RLock()
		if len(user.FolderIDs) > 0 {
			addOp("create_note", 15) // High weight for creation
			addOp("create_folder", 2)
		}
		if len(user.NoteIDs) > 0 {
			addOp("update_random_note", 8)
			addOp("get_random_note", 5)
			addOp("delete_note", 2) // Lower weight for delete
			addOp("bulk_delete", 1)
		}
		if len(user.FolderIDs) > 1 {
			if len(user.FolderIDs) > 3 { // Only delete if we have many folders
				addOp("delete_folder", 1)
			}
			if len(user.NoteIDs) > 0 {
				addOp("move_note", 4)
			}
		}
		user.mu.RUnlock()

		op := opPool[rand.Intn(len(opPool))]

		tgt.Method = "GET"
		tgt.Header = http.Header{"Authorization": []string{"Bearer " + user.Token}}

		switch op {
		case "get_folders":
			tgt.URL = _baseURL + "/folders"
		case "search":
			query := url.Values{}
			query.Add("q", genBodyText(false, 5))
			tgt.URL = _baseURL + "/notes?" + query.Encode()
		case "create_note":
			user.mu.RLock()
			fIdx := rand.Intn(len(user.FolderIDs))
			folderID := user.FolderIDs[fIdx]
			user.mu.RUnlock()
			tgt.Method = "POST"
			tgt.URL = fmt.Sprintf("%s/notes?uidx=%d&fidx=%d", _baseURL, uIdx, fIdx)
			body, _ := json.Marshal(map[string]string{
				"title":     fmt.Sprintf("Load Test Note %d", rand.Intn(1000)),
				"body_text": genBodyText(sizeToggle, _bodyLength),
				"folder_id": folderID,
			})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
			sizeToggle = !sizeToggle
		case "update_random_note":
			user.mu.RLock()
			noteID := user.NoteIDs[rand.Intn(len(user.NoteIDs))]
			user.mu.RUnlock()
			tgt.Method = "PATCH"
			tgt.URL = _baseURL + "/notes/" + noteID
			body, _ := json.Marshal(map[string]string{
				"title":     fmt.Sprintf("Updated Title %d", rand.Intn(1000)),
				"body_text": genBodyText(sizeToggle, _bodyLength),
			})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
			sizeToggle = !sizeToggle
		case "get_notes":
			user.mu.RLock()
			folderID := user.FolderIDs[rand.Intn(len(user.FolderIDs))]
			user.mu.RUnlock()
			tgt.URL = _baseURL + "/notes?folder_id=" + folderID
		case "get_random_note":
			user.mu.RLock()
			noteID := user.NoteIDs[rand.Intn(len(user.NoteIDs))]
			user.mu.RUnlock()
			tgt.URL = _baseURL + "/notes/" + noteID
		case "delete_note":
			user.mu.Lock()
			if len(user.NoteIDs) > 0 {
				idx := rand.Intn(len(user.NoteIDs))
				noteID := user.NoteIDs[idx]
				user.NoteIDs = append(user.NoteIDs[:idx], user.NoteIDs[idx+1:]...)
				folderID := user.NoteIDToFolderID[noteID]
				delete(user.NoteIDToFolderID, noteID)
				notes := user.FolderIDToNoteID[folderID]
				for i, id := range notes {
					if id == noteID {
						user.FolderIDToNoteID[folderID] = append(notes[:i], notes[i+1:]...)
						break
					}
				}
				tgt.Method = "DELETE"
				tgt.URL = _baseURL + "/notes/" + noteID
			}
			user.mu.Unlock()
		case "bulk_delete":
			user.mu.Lock()
			if len(user.NoteIDs) > 2 {
				count := 2 + rand.Intn(3)
				if count > len(user.NoteIDs) {
					count = len(user.NoteIDs)
				}
				toDelete := user.NoteIDs[:count]
				user.NoteIDs = user.NoteIDs[count:]
				for _, id := range toDelete {
					folderID := user.NoteIDToFolderID[id]
					delete(user.NoteIDToFolderID, id)
					notes := user.FolderIDToNoteID[folderID]
					for i, nid := range notes {
						if nid == id {
							user.FolderIDToNoteID[folderID] = append(notes[:i], notes[i+1:]...)
							break
						}
					}
				}
				tgt.Method = "POST"
				tgt.URL = _baseURL + "/notes/bulk-delete"
				body, _ := json.Marshal(map[string][]string{"note_ids": toDelete})
				tgt.Body = body
				tgt.Header.Set("Content-Type", "application/json")
			}
			user.mu.Unlock()
		case "move_note":
			user.mu.Lock()
			if len(user.NoteIDs) > 0 && len(user.FolderIDs) > 1 {
				idx := rand.Intn(len(user.NoteIDs))
				noteID := user.NoteIDs[idx]
				oldFolder := user.NoteIDToFolderID[noteID]

				// Pick a different folder
				var newFolder string
				for {
					newFolder = user.FolderIDs[rand.Intn(len(user.FolderIDs))]
					if newFolder != oldFolder || len(user.FolderIDs) == 1 {
						break
					}
				}

				user.NoteIDToFolderID[noteID] = newFolder
				notes := user.FolderIDToNoteID[oldFolder]
				for i, id := range notes {
					if id == noteID {
						user.FolderIDToNoteID[oldFolder] = append(notes[:i], notes[i+1:]...)
						break
					}
				}
				user.FolderIDToNoteID[newFolder] = append(user.FolderIDToNoteID[newFolder], noteID)

				tgt.Method = "POST"
				tgt.URL = _baseURL + "/notes/move"
				body, _ := json.Marshal(map[string]interface{}{"note_ids": []string{noteID}, "dest_folder_id": newFolder})
				tgt.Body = body
				tgt.Header.Set("Content-Type", "application/json")
			}
			user.mu.Unlock()
		case "create_folder":
			tgt.Method = "POST"
			tgt.URL = _baseURL + fmt.Sprintf("/folders?uidx=%d", uIdx)
			body, _ := json.Marshal(map[string]string{"name": fmt.Sprintf("DynFolder-%d", rand.Intn(10000))})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
		case "delete_folder":
			user.mu.Lock()
			if len(user.FolderIDs) > 3 {
				idx := rand.Intn(len(user.FolderIDs))
				fID := user.FolderIDs[idx]
				user.FolderIDs = append(user.FolderIDs[:idx], user.FolderIDs[idx+1:]...)
				noteIDs := user.FolderIDToNoteID[fID]
				delete(user.FolderIDToNoteID, fID)
				for _, nid := range noteIDs {
					delete(user.NoteIDToFolderID, nid)
					for i, id := range user.NoteIDs {
						if id == nid {
							user.NoteIDs = append(user.NoteIDs[:i], user.NoteIDs[i+1:]...)
							break
						}
					}
				}
				tgt.Method = "DELETE"
				tgt.URL = _baseURL + "/folders/" + fID
			}
			user.mu.Unlock()
		}

		return nil
	}

	attacker := vegeta.NewAttacker(vegeta.MaxBody(-1))
	var metrics vegeta.Metrics
	for res := range attacker.Attack(targeter, rate, duration, "CRUD Load Test") {
		metrics.Add(res)

		// Capture Note ID from successful creation
		if res.Code == http.StatusCreated || res.Code == http.StatusOK {
			if res.Method == "POST" && bytes.Contains([]byte(res.URL), []byte("/notes?uidx=")) {
				uIdx := -1
				fIdx := -1
				fmt.Sscanf(res.URL, _baseURL+"/notes?uidx=%d&fidx=%d", &uIdx, &fIdx)

				if uIdx >= 0 && uIdx < len(users) {
					var noteData struct {
						ID string `json:"id"`
					}
					if err := json.Unmarshal(res.Body, &noteData); err == nil && noteData.ID != "" {
						users[uIdx].mu.Lock()
						user := users[uIdx]
						user.NoteIDs = append(user.NoteIDs, noteData.ID)
						if fIdx >= 0 && fIdx < len(user.FolderIDs) {
							folderID := user.FolderIDs[fIdx]
							user.NoteIDToFolderID[noteData.ID] = folderID
							user.FolderIDToNoteID[folderID] = append(user.FolderIDToNoteID[folderID], noteData.ID)
						}
						users[uIdx].mu.Unlock()
					}
				}
			} else if res.Method == "POST" && bytes.Contains([]byte(res.URL), []byte("/folders?uidx=")) {
				uIdx := -1
				fmt.Sscanf(res.URL, _baseURL+"/folders?uidx=%d", &uIdx)
				if uIdx >= 0 && uIdx < len(users) {
					var folderData struct {
						ID string `json:"id"`
					}
					if err := json.Unmarshal(res.Body, &folderData); err == nil && folderData.ID != "" {
						users[uIdx].mu.Lock()
						users[uIdx].FolderIDs = append(users[uIdx].FolderIDs, folderData.ID)
						users[uIdx].mu.Unlock()
					}
				}
			}
		}
	}
	metrics.Close()

	fmt.Printf("99th percentile: %s\n", metrics.Latencies.P99)
	fmt.Printf("Success ratio:   %.2f%%\n", metrics.Success*100)
	fmt.Printf("Requests:        %d\n", metrics.Requests)
}

// genBodyText halfSize decides if the body text should be half the size of the given length
func genBodyText(halfSize bool, length int) string {
	// Generate random text
	const charset = `
eeeeeeeeeeee ttttttttt aaaaaaaa ooooooo iiiiiii nnnnnn ssssss hhhhhh rrrrrr dddd llll
ccc uuu mmm www fff gg yy pp bb vv kk j x q z
`
	var result bytes.Buffer
	if length > 100 {
		result.WriteString("This is a note created during load testing.\n")
	}
	if halfSize {
		length /= 2
	}
	for range length {
		result.WriteByte(charset[rand.Intn(len(charset))])
	}
	return result.String()
}

func prepareUsers(n int) []*User {
	var users []*User
	var mu sync.Mutex
	var wg sync.WaitGroup

	fmt.Println("Registering and preparing users...")
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Add(-1)
			username := fmt.Sprintf("luser%03d", idx)
			password := "password123"
			user := &User{
				Username:         username,
				NoteIDToFolderID: make(map[string]string),
				FolderIDToNoteID: make(map[string][]string),
			}
			// Register
			regBody, _ := json.Marshal(map[string]string{
				"username":    username,
				"password":    password,
				"first_name":  "First" + username,
				"last_name":   "Last" + username,
				"email":       username + "@tnchi.com",
				"human_token": "human-verified",
			})
			resp1, err := http.Post(_baseURL+"/register", "application/json", bytes.NewBuffer(regBody))
			if err != nil || resp1.StatusCode != http.StatusCreated {
				fmt.Printf("Failed to register  user %s:  error=%v\n", username, err)
				return
			}
			resp1.Body.Close()

			// Automatic Email Verification
			verifyBody, _ := json.Marshal(map[string]string{
				"username": username,
				"otp":      "112233", // Backend mock OTP
			})
			respV, err := http.Post(_baseURL+"/verify-email", "application/json", bytes.NewBuffer(verifyBody))
			if err != nil || respV.StatusCode != http.StatusOK {
				fmt.Printf("Failed to verify email for user %s:  error=%v\n", username, err)
				return
			}
			respV.Body.Close()

			// Login
			loginBody, _ := json.Marshal(map[string]string{
				"username": username,
				"password": password,
			})
			resp2, err := http.Post(_baseURL+"/login", "application/json", bytes.NewBuffer(loginBody))
			if err != nil || resp2.StatusCode != http.StatusOK {
				fmt.Printf("Failed to login for user %s:  error=%v\n", username, err)
				return
			}
			defer resp2.Body.Close()
			var loginData struct {
				Token string `json:"token"`
			}
			json.NewDecoder(resp2.Body).Decode(&loginData)
			user.Token = loginData.Token

			// Create Folder
			var folderData struct {
				ID string `json:"id"`
			}
			folderReq, _ := http.NewRequest("POST", _baseURL+"/folders", bytes.NewBuffer([]byte(`{"name":"LTest-Folder-1"}`)))
			folderReq.Header.Set("Authorization", "Bearer "+user.Token)
			folderReq.Header.Set("Content-Type", "application/json")
			resp3, err := http.DefaultClient.Do(folderReq)
			if err != nil || resp3.StatusCode != http.StatusOK {
				fmt.Printf("Failed to create folder for user %s:  error=%v\n", username, err)
				return
			}
			defer resp3.Body.Close()
			json.NewDecoder(resp3.Body).Decode(&folderData)
			user.FolderIDs = append(user.FolderIDs, folderData.ID)

			// Create Another Folder
			folderReq, _ = http.NewRequest("POST", _baseURL+"/folders", bytes.NewBuffer([]byte(`{"name":"LTest-Folder-2"}`)))
			folderReq.Header.Set("Authorization", "Bearer "+user.Token)
			folderReq.Header.Set("Content-Type", "application/json")
			resp4, err := http.DefaultClient.Do(folderReq)
			if err != nil || resp4.StatusCode != http.StatusOK {
				fmt.Printf("Failed to create folder for user %s:  error=%v\n", username, err)
				return
			}
			defer resp4.Body.Close()
			json.NewDecoder(resp4.Body).Decode(&folderData)
			user.FolderIDs = append(user.FolderIDs, folderData.ID)

			// Pre-create one note to have something to update
			noteReq, _ := http.NewRequest("POST", _baseURL+"/notes", bytes.NewBuffer([]byte(fmt.Sprintf(`{"title":"Initial Note","folder_id":"%s"}`, folderData.ID))))
			noteReq.Header.Set("Authorization", "Bearer "+loginData.Token)
			noteReq.Header.Set("Content-Type", "application/json")
			resp5, err := http.DefaultClient.Do(noteReq)
			if err == nil && resp4.StatusCode >= http.StatusOK {
				var noteData struct {
					ID string `json:"id"`
				}
				json.NewDecoder(resp5.Body).Decode(&noteData)
				user.NoteIDs = append(user.NoteIDs, noteData.ID)
				user.NoteIDToFolderID[noteData.ID] = folderData.ID
				user.FolderIDToNoteID[folderData.ID] = append(user.FolderIDToNoteID[folderData.ID], noteData.ID)
			} else {
				fmt.Printf("Failed to create note for user %s:  error=%v\n", username, err)
			}
			defer resp5.Body.Close()

			mu.Lock()
			users = append(users, user)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Printf("Ready with %d users.\n", len(users))
	return users
}
