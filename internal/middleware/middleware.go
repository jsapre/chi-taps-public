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

	"github.com/google/uuid"
	"golang.org/x/time/rate"
	"tnchi.com/goweb/internal/auth"
	"tnchi.com/goweb/internal/core/domain"
)

type Middleware func(http.Handler) http.Handler

type LogMetadata struct {
	UserID   string
	FolderID string
	NoteID   string
	Op       domain.Operation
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
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}
		ctx = context.WithValue(ctx, "req_id", reqID)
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

		// log only the fields of meta that are not empty
		var fields []any
		fields = append(fields, "status", rec.status)
		fields = appendOnlyIfNotEmpty(fields, "op", string(meta.Op))
		fields = appendOnlyIfNotEmpty(fields, "method", r.Method)
		fields = append(fields, "duration_ms", time.Since(start).Milliseconds())
		fields = appendOnlyIfNotEmpty(fields, "path", r.URL.Path)
		fields = appendOnlyIfNotEmpty(fields, "usr_id", meta.UserID)
		fields = appendOnlyIfNotEmpty(fields, "query", r.URL.Query().Get("q"))
		fields = appendOnlyIfNotEmpty(fields, "keyword", r.URL.Query().Get("keyword"))
		fields = appendOnlyIfNotEmpty(fields, "folder_id", meta.FolderID)
		fields = appendOnlyIfNotEmpty(fields, "note_id", meta.NoteID)
		fields = append(fields, "req_id", reqID)
		fields = appendOnlyIfNotEmpty(fields, "client_addr", r.RemoteAddr)
		fields = appendOnlyIfNotEmpty(fields, "real_ip", r.Header.Get("X-Real-IP"))
		fields = appendOnlyIfNotEmpty(fields, "fwd_for", r.Header.Get("X-Forwarded-For"))
		fields = appendOnlyIfNotEmpty(fields, "user_agent", r.UserAgent())
		slog.Info("Request", fields...)
	})
}

func appendOnlyIfNotEmpty(fields []any, key string, value string) []any {
	if value != "" {
		fields = append(fields, key, value)
	}
	return fields
}

// Rate Limiting
type RateLimitClient struct {
	limiter *rate.Limiter
	lastReq time.Time
}

var (
	_clients        = make(map[string]*RateLimitClient)
	_rateLimitMutex sync.Mutex
)

func getLimiter(ip string, limit, burst int) *rate.Limiter {
	_rateLimitMutex.Lock()
	defer _rateLimitMutex.Unlock()

	client, exists := _clients[ip]
	if !exists {
		client = &RateLimitClient{
			limiter: rate.NewLimiter(rate.Limit(limit), burst),
		}
		_clients[ip] = client
	}
	client.lastReq = time.Now() // Update last request time
	return client.limiter
}

func RateLimit(limit int, burst int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Extract the IP from the Nginx header
			ip := r.Header.Get("X-Real-IP")
			var err error
			if ip == "" {
				ip, _, err = net.SplitHostPort(r.RemoteAddr)
				if err != nil {
					ip = r.RemoteAddr
				}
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

// Clear rate limit clients every 5 minutes if they haven't been seen for 3 minutes
func StartRateLimitClientsCleanupDaemon() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			_rateLimitMutex.Lock()
			for ip, c := range _clients {
				// If the client hasn't been seen for 3 minutes, delete them
				if time.Since(c.lastReq) > 3*time.Minute {
					delete(_clients, ip)
				}
			}
			_rateLimitMutex.Unlock()
		}
	}()
}

// Auth

type contextKey string

const (
	UserIDKey      contextKey = "userID"
	LogMetadataKey contextKey = "logMetadata"
)

func GetLogMetadataForOp(ctx context.Context, op domain.Operation) *LogMetadata {
	if meta, ok := ctx.Value(LogMetadataKey).(*LogMetadata); ok {
		meta.Op = op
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
