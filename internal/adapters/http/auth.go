// Package http implements the HTTP driving adapters for the application.
package http

import (
	"encoding/json"
	"net/http"

	"tnchi.com/goweb/internal/core/domain"
	"tnchi.com/goweb/internal/core/ports"
	"tnchi.com/goweb/internal/middleware"
)

// AuthHandler handles HTTP requests for user authentication.
type AuthHandler struct {
	Service ports.AuthService
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Mobile    string `json:"mobile"`
	DOB       string `json:"dob"`
}

type Verify2FARequest struct {
	UserID string `json:"user_id"`
	OTP    string `json:"otp"`
}

// Login handles the user login request and returns a JWT token or 2FA requirement.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "Login"
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	result, needs2FA, err := h.Service.Login(req.Username, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if needs2FA {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"needs_2fa": true,
			"user_id":   result,
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":    result,
		"username": req.Username,
	})
}

// Verify2FA handles the 2FA verification request.
func (h *AuthHandler) Verify2FA(w http.ResponseWriter, r *http.Request) {
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "Verify2FA"
	}
	var req Verify2FARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	token, err := h.Service.Verify2FA(req.UserID, req.OTP)
	if err != nil {
		http.Error(w, "Invalid or expired OTP", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
}

// Register handles the user registration request.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "Register"
	}
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	user, err := h.Service.Register(&domain.User{
		Username:  req.Username,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Mobile:    req.Mobile,
		DOB:       req.DOB,
	}, req.Password)
	if err != nil {
		http.Error(w, "Registration Failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": user.ID, "status": "created"})
}
