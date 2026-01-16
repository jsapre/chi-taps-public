package internal

import (
	"fmt"
	"os"
	"testing"

	"tnchi.com/goweb/config"
	"tnchi.com/goweb/internal/adapters/sqlite"
	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/services"
)

func BenchmarkConcurrency(b *testing.B) {
	// Setup app
	cfg := &config.Config{
		DBPaths:      []string{"data/perf_test_1.db", "data/perf_test_2.db"},
		JWTSecret:    "perf-secret",
		MasterKey:    "perf-master-key-32-chars-long----",
		RateLimitReq: 1000,
		RateLimitBur: 2000,
	}

	_ = os.MkdirAll("data", 0755)
	repo, err := sqlite.NewAdapter(cfg)
	if err != nil {
		b.Fatalf("Failed to create adapter: %v", err)
	}
	defer repo.Close()
	defer os.Remove("data/perf_test_1.db")
	defer os.Remove("data/perf_test_2.db")

	authSvc := services.NewAuthService(repo, cfg.JWTSecret, cfg.MasterKey)
	noteSvc := services.NewNoteService(repo, repo, cfg.MasterKey)
	folderSvc := services.NewFolderService(repo)

	// Create N users
	numUsers := 10
	userIDs := make([]string, numUsers)

	for i := 0; i < numUsers; i++ {
		username := fmt.Sprintf("user%05d", b.N+i) // Username >= 5
		password := "password12345"                // Password >= 10
		u, _ := authSvc.Register(&domain.User{
			Username:  username,
			FirstName: "Test",
			LastName:  "User",
			Email:     fmt.Sprintf("test%d@example.com", b.N+i),
		}, password, "human-verified")
		userIDs[i] = u.ID
	}

	// Create 1 folder for each user
	folderIDs := make([]string, numUsers)
	for i := 0; i < numUsers; i++ {
		f, _ := folderSvc.CreateFolder("My Folder", userIDs[i])
		folderIDs[i] = f.ID
	}

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			userID := userIDs[i%numUsers]
			folderID := folderIDs[i%numUsers]

			// Simulating direct service call for speed
			_ = noteSvc.CreateNote(&domain.Note{
				UserID:   userID,
				FolderID: folderID,
				Title:    "Perf Note",
				BodyText: "Some content",
			})
			i++
		}
	})
}
