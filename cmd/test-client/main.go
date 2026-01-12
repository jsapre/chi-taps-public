package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	baseURL = "http://localhost:8080"
)

var _bodyText string

func init() {
	_bodyText = genBodyText()
}

type User struct {
	Username string
	Token    string
	UserID   string
	FolderID string
	NoteIDs  []string
}

func main() {
	numUsers := 200
	duration := 100 * time.Second
	rate := vegeta.Rate{Freq: 1000, Per: time.Second}

	fmt.Printf("Starting load test with %d users at %d req/s for %v\n", numUsers, rate.Freq, duration)

	// 1. Prepare Users
	users := prepareUsers(numUsers)
	if len(users) == 0 {
		fmt.Println("Failed to prepare users")
		os.Exit(1)
	}

	// 2. Define custom targeter for CRUD flow
	targeter := func(tgt *vegeta.Target) error {
		user := users[rand.Intn(len(users))]

		// Randomly pick an operation
		ops := []string{"create_note", "search", "update_random_note", "get_folders", "get_notes", "get_random_note"}
		op := ops[rand.Intn(len(ops))]

		tgt.Method = "GET"
		tgt.Header = http.Header{"Authorization": []string{"Bearer " + user.Token}}

		switch op {
		case "get_folders":
			tgt.URL = baseURL + "/folders"
		case "search":
			tgt.URL = baseURL + "/notes?q=test"
		case "create_note":
			tgt.Method = "POST"
			tgt.URL = baseURL + "/notes"
			body, _ := json.Marshal(map[string]string{
				"title":     fmt.Sprintf("Load Test Note %d", rand.Intn(1000)),
				"body_text": _bodyText,
				"folder_id": user.FolderID,
			})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
		case "update_random_note":
			noteID := user.NoteIDs[rand.Intn(len(user.NoteIDs))]
			tgt.Method = "PATCH"
			tgt.URL = baseURL + "/notes/" + noteID
			body, _ := json.Marshal(map[string]string{
				"title":     fmt.Sprintf("Updated Title %d", rand.Intn(1000)),
				"body_text": genBodyText(),
			})
			tgt.Body = body
			tgt.Header.Set("Content-Type", "application/json")
		case "get_notes":
			tgt.URL = baseURL + "/notes" // Fallback to list
		case "get_random_note":
			noteID := user.NoteIDs[rand.Intn(len(user.NoteIDs))]
			tgt.URL = baseURL + "/notes/" + noteID
		}

		return nil
	}

	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics
	for res := range attacker.Attack(targeter, rate, duration, "CRUD Load Test") {
		metrics.Add(res)
	}
	metrics.Close()

	fmt.Printf("99th percentile: %s\n", metrics.Latencies.P99)
	fmt.Printf("Success ratio:   %.2f%%\n", metrics.Success*100)
	fmt.Printf("Requests:        %d\n", metrics.Requests)
}

func genBodyText() string {
	// Generate random text
	const charset = `
eeeeeeeeeeee ttttttttt aaaaaaaa ooooooo iiiiiii nnnnnn ssssss hhhhhh rrrrrr dddd llll
ccc uuu mmm www fff gg yy pp bb vv kk j x q z
eeeeeeeeeeee ttttttttt aaaaaaaa ooooooo iiiiiii nnnnnn ssssss hhhhhh rrrrrr dddd llll
the the the and and and to to to of of of in in in that that is is it it for for on on
with with as as was was be be by by are are this this from from at at or or have have
etaoin shrdlu etaoin shrdlu
the quick brown fox jumps over the lazy dog
`
	const length = 40000
	var result bytes.Buffer
	result.WriteString("This is a note created during load testing.\n")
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
			username := fmt.Sprintf("loaduser_%d_%d", idx, time.Now().UnixNano()%1000)
			password := "password123"

			// Register
			regBody, _ := json.Marshal(map[string]string{
				"username": username,
				"password": password,
			})
			resp, err := http.Post(baseURL+"/register", "application/json", bytes.NewBuffer(regBody))
			if err != nil || resp.StatusCode != http.StatusCreated {
				return
			}
			defer resp.Body.Close()

			// Login
			loginBody, _ := json.Marshal(map[string]string{
				"username": username,
				"password": password,
			})
			resp, err = http.Post(baseURL+"/login", "application/json", bytes.NewBuffer(loginBody))
			if err != nil || resp.StatusCode != http.StatusOK {
				return
			}
			defer resp.Body.Close()
			var loginData struct {
				Token string `json:"token"`
			}
			json.NewDecoder(resp.Body).Decode(&loginData)

			// Create Folder
			folderReq, _ := http.NewRequest("POST", baseURL+"/folders", bytes.NewBuffer([]byte(`{"name":"LoadTestFolder"}`)))
			folderReq.Header.Set("Authorization", "Bearer "+loginData.Token)
			folderReq.Header.Set("Content-Type", "application/json")
			resp, err = http.DefaultClient.Do(folderReq)
			if err != nil || resp.StatusCode != http.StatusOK {
				return
			}
			defer resp.Body.Close()
			var folderData struct {
				ID string `json:"id"`
			}
			json.NewDecoder(resp.Body).Decode(&folderData)

			user := &User{
				Username: username,
				Token:    loginData.Token,
				FolderID: folderData.ID,
			}

			// Pre-create one note to have something to update
			noteReq, _ := http.NewRequest("POST", baseURL+"/notes", bytes.NewBuffer([]byte(fmt.Sprintf(`{"title":"Initial Note","folder_id":"%s"}`, folderData.ID))))
			noteReq.Header.Set("Authorization", "Bearer "+loginData.Token)
			noteReq.Header.Set("Content-Type", "application/json")
			resp, err = http.DefaultClient.Do(noteReq)
			if err == nil && resp.StatusCode >= http.StatusOK {
				var noteData struct {
					ID string `json:"id"`
				}
				json.NewDecoder(resp.Body).Decode(&noteData)
				user.NoteIDs = append(user.NoteIDs, noteData.ID)
			}

			mu.Lock()
			users = append(users, user)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Printf("Ready with %d users.\n", len(users))
	return users
}
