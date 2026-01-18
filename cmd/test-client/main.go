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
	_bodyLength = 20000
)

var _bodyText string

func init() {
	_bodyText = genBodyText(false, _bodyLength)
}

type User struct {
	Username string
	Token    string
	UserID   string
	FolderID string
	NoteIDs  []string
	mu       sync.RWMutex
}

func main() {
	numUsers := 1000
	duration := 1800 * time.Second
	rate := vegeta.Rate{Freq: 300, Per: time.Second}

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

		// Randomly pick an operation
		ops := []string{"update_random_note", "create_note", "update_random_note", "search", "update_random_note", "get_folders", "update_random_note",
			"get_notes", "update_random_note", "get_random_note", "update_random_note", "update_random_note"}
		op := ops[rand.Intn(len(ops))]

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
			tgt.Method = "POST"
			// Include user index in query to recover it in the result loop
			tgt.URL = fmt.Sprintf("%s/notes?uidx=%d", _baseURL, uIdx)
			body, _ := json.Marshal(map[string]string{
				"title":     fmt.Sprintf("Load Test Note %d", rand.Intn(1000)),
				"body_text": genBodyText(sizeToggle, _bodyLength),
				"folder_id": user.FolderID,
			})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
			sizeToggle = !sizeToggle
		case "update_random_note":
			user.mu.RLock()
			// Note: each user should have at least one note anyway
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
			tgt.URL = _baseURL + "/notes?folder_id=" + user.FolderID // Fallback to list
		case "get_random_note":
			user.mu.RLock()
			// Note: each user should have at least one note anyway
			noteID := user.NoteIDs[rand.Intn(len(user.NoteIDs))]
			user.mu.RUnlock()
			tgt.URL = _baseURL + "/notes/" + noteID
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
				var uIdx int
				fmt.Sscanf(res.URL, _baseURL+"/notes?uidx=%d", &uIdx)
				if uIdx < len(users) {
					var noteData struct {
						ID string `json:"id"`
					}
					if err := json.Unmarshal(res.Body, &noteData); err == nil && noteData.ID != "" {
						users[uIdx].mu.Lock()
						users[uIdx].NoteIDs = append(users[uIdx].NoteIDs, noteData.ID)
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
			username := fmt.Sprintf("lusr2_%d_%d", idx, time.Now().UnixNano()%1000)
			password := "password123"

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
			defer resp1.Body.Close()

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

			// Create Folder
			folderReq, _ := http.NewRequest("POST", _baseURL+"/folders", bytes.NewBuffer([]byte(`{"name":"LoadTestFolder"}`)))
			folderReq.Header.Set("Authorization", "Bearer "+loginData.Token)
			folderReq.Header.Set("Content-Type", "application/json")
			resp3, err := http.DefaultClient.Do(folderReq)
			if err != nil || resp3.StatusCode != http.StatusOK {
				fmt.Printf("Failed to create folder for user %s:  error=%v\n", username, err)
				return
			}
			defer resp3.Body.Close()
			var folderData struct {
				ID string `json:"id"`
			}
			json.NewDecoder(resp3.Body).Decode(&folderData)

			user := &User{
				Username: username,
				Token:    loginData.Token,
				FolderID: folderData.ID,
			}

			// Pre-create one note to have something to update
			noteReq, _ := http.NewRequest("POST", _baseURL+"/notes", bytes.NewBuffer([]byte(fmt.Sprintf(`{"title":"Initial Note","folder_id":"%s"}`, folderData.ID))))
			noteReq.Header.Set("Authorization", "Bearer "+loginData.Token)
			noteReq.Header.Set("Content-Type", "application/json")
			resp4, err := http.DefaultClient.Do(noteReq)
			if err == nil && resp4.StatusCode >= http.StatusOK {
				var noteData struct {
					ID string `json:"id"`
				}
				json.NewDecoder(resp4.Body).Decode(&noteData)
				user.NoteIDs = append(user.NoteIDs, noteData.ID)
			} else {
				fmt.Printf("Failed to create note for user %s:  error=%v\n", username, err)
			}
			defer resp4.Body.Close()

			mu.Lock()
			users = append(users, user)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Printf("Ready with %d users.\n", len(users))
	return users
}
