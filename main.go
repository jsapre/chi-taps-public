package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/natefinch/lumberjack/v3"
	"tnchi.com/goweb/config"
	adapterHTTP "tnchi.com/goweb/internal/adapters/http"
	"tnchi.com/goweb/internal/adapters/sqlite"
	"tnchi.com/goweb/internal/core/services"
	"tnchi.com/goweb/internal/middleware"
)

func main() {
	// 1. Load Configuration
	cfg := config.GetConfig()

	// 1.1 Initialize Logger
	logFile := cfg.LogFile
	// Ensure log directory exists
	if err := os.MkdirAll("logs", 0755); err != nil {
		slog.Error("Failed to create logs directory", "error", err)
		os.Exit(1)
	}

	lj, err := lumberjack.NewRoller(logFile, int64(cfg.LogMaxSize*1024*1024), &lumberjack.Options{
		MaxBackups: cfg.LogMaxBackups,
		MaxAge:     time.Duration(cfg.LogMaxAge) * 24 * time.Hour,
		Compress:   cfg.LogCompress,
	})
	if err != nil {
		slog.Error("Failed to initialize lumberjack", "error", err)
		os.Exit(1)
	}

	handler := slog.NewJSONHandler(lj, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	// 2. Initialize Adapters (Driven)
	repoAdapter, err := sqlite.NewAdapter(&cfg)
	if err != nil {
		slog.Error("Failed to init sqlite adapter", "error", err)
		os.Exit(1)
	}
	defer repoAdapter.Close()

	// 3. Initialize Services (Core)
	// Inject repository adapter as realization of ports
	authService := services.NewAuthService(repoAdapter, cfg.JWTSecret, cfg.MasterKey)
	noteService := services.NewNoteService(repoAdapter, repoAdapter, cfg.MasterKey)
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
			switch r.URL.Path {
			case "/notes", "/notes/":
				noteHandler.GetNotes(w, r)
			default:
				noteHandler.GetNote(w, r)
			}
		case http.MethodPost:
			switch r.URL.Path {
			case "/notes", "/notes/":
				noteHandler.CreateNote(w, r)
			case "/notes/move", "/notes/move/":
				noteHandler.MoveNotes(w, r)
			case "/notes/bulk-delete", "/notes/bulk-delete/":
				noteHandler.BulkDeleteNotes(w, r)
			default:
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

	profileMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			authHandler.GetProfile(w, r)
		case http.MethodPatch:
			authHandler.UpdateProfile(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	passwordMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			authHandler.UpdatePassword(w, r)
		} else {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.Handle("/notes", chain(notesMux))
	mux.Handle("/notes/", chain(notesMux))
	mux.Handle("/folders", chain(foldersMux))
	mux.Handle("/folders/", chain(foldersMux))
	mux.Handle("/profile", chain(profileMux))
	mux.Handle("/password", chain(passwordMux))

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

	slog.Info("Server starting...", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
