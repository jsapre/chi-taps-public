package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
	"tnchi.com/goweb/internal/auth"
)

type Middleware func(http.Handler) http.Handler

type LogMetadata struct {
	UserID   string
	FolderID string
	NoteID   string
	Op       string
}

// StatusRecorder wraps ResponseWriter to capture the status code
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Logger logs every request in structured format
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		meta := &LogMetadata{}
		ctx := context.WithValue(r.Context(), LogMetadataKey, meta)
		r = r.WithContext(ctx)

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		// Try to get userID from meta if not set by handlers but available in claims
		if meta.UserID == "" {
			authHeader := r.Header.Get("Authorization")
			if len(authHeader) > 7 && strings.HasPrefix(authHeader, "Bearer ") {
				token := authHeader[7:]
				parts := strings.Split(token, ".")
				if len(parts) == 3 {
					payload, err := base64.RawURLEncoding.DecodeString(parts[1])
					if err == nil {
						var claims struct {
							UserID string `json:"user_id"`
						}
						if err := json.Unmarshal(payload, &claims); err == nil && claims.UserID != "" {
							meta.UserID = claims.UserID
						}
					}
				}
			}
		}

		slog.Info("Request",
			"status", rec.status,
			"op", meta.Op,
			"method", r.Method,
			"time_ms", time.Since(start).Milliseconds(),
			"path", r.URL.Path,
			"ip", r.RemoteAddr,
			"usrid", meta.UserID,
			"folderid", meta.FolderID,
			"noteid", meta.NoteID,
			"ua", r.UserAgent(),
		)
	})
}

var (
	limiters = make(map[string]*rate.Limiter)
	mu       sync.Mutex
)

func getLimiter(ip string, limit, burst int) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	l, exists := limiters[ip]
	if !exists {
		l = rate.NewLimiter(rate.Limit(limit), burst)
		limiters[ip] = l
	}
	return l
}

func RateLimit(limit int, burst int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			limiter := getLimiter(ip, limit, burst)

			if !limiter.Allow() {
				slog.Error("Too Many Requests", "ip", fmt.Sprintf("%q", ip), "remoteAddr", fmt.Sprintf("%q", r.RemoteAddr))
				http.Error(w, fmt.Sprintf("Too Many Requests From ip:%q, remoteAddr:%q", ip, r.RemoteAddr), http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type contextKey string

const (
	UserIDKey      contextKey = "userID"
	LogMetadataKey contextKey = "logMetadata"
)

func GetLogMetadata(ctx context.Context) *LogMetadata {
	if meta, ok := ctx.Value(LogMetadataKey).(*LogMetadata); ok {
		return meta
	}
	return nil
}

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid auth header", http.StatusUnauthorized)
				return
			}

			claims, err := auth.ValidateToken(parts[1], secret)
			if err != nil {
				http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			if meta, ok := ctx.Value(LogMetadataKey).(*LogMetadata); ok {
				meta.UserID = claims.UserID
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
