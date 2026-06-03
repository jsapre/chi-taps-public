package main

import (
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/natefinch/lumberjack/v3"
	"tnchi.com/goweb/config"
	"tnchi.com/goweb/internal/adapters/dynamodb"
	adapterHTTP "tnchi.com/goweb/internal/adapters/http"
	"tnchi.com/goweb/internal/adapters/s3"
	"tnchi.com/goweb/internal/core/services"
	"tnchi.com/goweb/internal/middleware"
)

func parseLevel(levelStr string) slog.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func initLogger(cfg config.Config) {
	// Ensure log directory exists
	logDir := path.Dir(cfg.LogFile)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		slog.Error("Failed to create logs directory", "error", err)
		os.Exit(1)
	}

	level := parseLevel(cfg.LogLevel)

	lj, err := lumberjack.NewRoller(cfg.LogFile, int64(cfg.LogMaxSize*1024*1024), &lumberjack.Options{
		MaxBackups: cfg.LogMaxBackups,
		MaxAge:     time.Duration(cfg.LogMaxAge) * 24 * time.Hour,
		Compress:   cfg.LogCompress,
	})
	if err != nil {
		slog.Error("Failed to initialize lumberjack", "file", cfg.LogFile, "error", err)
		os.Exit(1)
	}

	handler := slog.NewJSONHandler(lj, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.String("ts", a.Value.Time().UTC().Format(time.RFC3339Nano))
			}
			return a
		},
	})

	logger := slog.New(handler).With()
	slog.SetDefault(logger)
}

func main() {
	// 1. Load Configuration
	cfg := config.GetConfig()

	// 1.1 Initialize Logger
	initLogger(cfg)

	// 2. Initialize Adapters (Driven)
	s3Adapter, err := s3.NewAdapter(cfg.AWSRegion, cfg.S3BucketName, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey)
	if err != nil {
		slog.Error("Failed to init s3 adapter", "error", err)
		os.Exit(1)
	}

	repoAdapter, err := dynamodb.NewAdapter(
		cfg.AWSRegion,
		cfg.DynamoDBTableUsers,
		cfg.DynamoDBTableFolders,
		cfg.DynamoDBTableNotes,
		cfg.UserQuota,
		s3Adapter,
		cfg.AWSAccessKeyID,
		cfg.AWSSecretAccessKey,
	)
	if err != nil {
		slog.Error("Failed to init dynamodb adapter", "error", err)
		os.Exit(1)
	}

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
	mux.HandleFunc("/verify-email", authHandler.VerifyEmail)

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
			switch {
			case r.URL.Path == "/notes" || r.URL.Path == "/notes/":
				noteHandler.GetNotes(w, r)
			case strings.HasSuffix(r.URL.Path, "/download"):
				noteHandler.DownloadNote(w, r)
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
			if r.URL.Path == "/profile/quota" || r.URL.Path == "/profile/quota/" {
				authHandler.GetQuota(w, r)
			} else {
				authHandler.GetProfile(w, r)
			}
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

	// Protected Routes
	mux.Handle("/notes", chain(notesMux))
	mux.Handle("/notes/", chain(notesMux))
	mux.Handle("/folders", chain(foldersMux))
	mux.Handle("/folders/", chain(foldersMux))
	mux.Handle("/profile", chain(profileMux))
	mux.Handle("/profile/", chain(profileMux))
	mux.Handle("/password", chain(passwordMux))

	// Serve Static Files - disabled for now
	// fs := http.FileServer(http.Dir("web"))
	// mux.Handle("/", fs)

	// 6. Start Server
	server := &http.Server{
		Addr:         "127.0.0.1:" + cfg.Port, // Listen only on localhost so that Nginx can proxy to it
		Handler:      middleware.Logger(mux),  // Logger wraps everything
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	// Start rate limit clients cleanup daemon
	middleware.StartRateLimitClientsCleanupDaemon()

	slog.Info("Server starting...", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
