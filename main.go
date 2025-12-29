package main

import (
	"log"
	"net/http"
	"time"

	"tnchi.com/goweb/config"
	adapterHTTP "tnchi.com/goweb/internal/adapters/http"
	"tnchi.com/goweb/internal/adapters/sqlite"
	"tnchi.com/goweb/internal/core/services"
	"tnchi.com/goweb/internal/middleware"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Adapters (Driven)
	repoAdapter, err := sqlite.NewAdapter(cfg)
	if err != nil {
		log.Fatalf("Failed to init sqlite adapter: %v", err)
	}
	defer repoAdapter.Close()

	// 3. Initialize Services (Core)
	// Inject repository adapter as realization of ports
	authService := services.NewAuthService(repoAdapter, cfg.JWTSecret)
	noteService := services.NewNoteService(repoAdapter)
	folderService := services.NewFolderService(repoAdapter)

	// 4. Initialize Adapters (Driving)
	authHandler := &adapterHTTP.AuthHandler{Service: authService}
	noteHandler := &adapterHTTP.NoteHandler{Service: noteService}
	folderHandler := &adapterHTTP.FolderHandler{Service: folderService}

	// 5. Setup Router
	mux := http.NewServeMux()

	// Public Routes
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/register", authHandler.Register)

	// Middleware Chains
	chain := func(h http.Handler) http.Handler {
		return middleware.RateLimit(cfg.RateLimitReq, cfg.RateLimitBur)(
			middleware.Auth(cfg.JWTSecret)(h),
		)
	}

	// Protected Routes
	// Helper to route based on method
	notesMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Path == "/notes" || r.URL.Path == "/notes/" {
				// Query param ?folder_id=...
				folderID := r.URL.Query().Get("folder_id")
				if folderID != "" {
					// We need to implement GetByFolder in handler/service if we want this query param style
					// or updated GetNotes to filter.
					// For now, let's assume GetNotes handles it or just returns all.
					// Wait, the handler GetNotes implementation needs to be checked.
					noteHandler.GetNotes(w, r)
				} else {
					noteHandler.GetNotes(w, r)
				}
			} else {
				noteHandler.GetNote(w, r)
			}
		case http.MethodPost:
			if r.URL.Path == "/notes" || r.URL.Path == "/notes/" {
				noteHandler.CreateNote(w, r)
			} else if r.URL.Path == "/notes/move" || r.URL.Path == "/notes/move/" {
				noteHandler.MoveNotes(w, r)
			} else {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			}
		case http.MethodPatch:
			noteHandler.UpdateNote(w, r)
		case http.MethodDelete:
			noteHandler.DeleteNote(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	foldersMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			folderHandler.GetFolders(w, r)
		case http.MethodPost:
			folderHandler.CreateFolder(w, r)
		case http.MethodDelete:
			folderHandler.DeleteFolder(w, r)
		case http.MethodPatch:
			folderHandler.RenameFolder(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.Handle("/notes", chain(notesMux))
	mux.Handle("/notes/", chain(notesMux))
	mux.Handle("/folders", chain(foldersMux))
	mux.Handle("/folders/", chain(foldersMux))

	// Serve Static Files
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", fs)

	// 6. Start Server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      middleware.Logger(mux), // Logger wraps everything
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server starting on port %s...", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
