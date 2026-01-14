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

type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Mobile    string `json:"mobile"`
	DOB       string `json:"dob"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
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

// GetProfile handles the request to get the user's profile.
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "GetProfile"
		meta.UserID = userID
	}

	user, err := h.Service.GetProfile(userID)
	if err != nil {
		http.Error(w, "Failed to get profile", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateProfile handles the request to update the user's profile.
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "UpdateProfile"
		meta.UserID = userID
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	updates := make(map[string]interface{})
	if req.FirstName != "" {
		updates["first_name"] = req.FirstName
	}
	if req.LastName != "" {
		updates["last_name"] = req.LastName
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Mobile != "" {
		updates["mobile"] = req.Mobile
	}
	if req.DOB != "" {
		updates["dob"] = req.DOB
	}

	if err := h.Service.UpdateProfile(userID, updates); err != nil {
		http.Error(w, "Failed to update profile: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// UpdatePassword handles the request to update the user's password.
func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	if meta, ok := r.Context().Value(middleware.LogMetadataKey).(*middleware.LogMetadata); ok {
		meta.Op = "UpdatePassword"
		meta.UserID = userID
	}

	var req UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	if err := h.Service.UpdatePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		http.Error(w, "Failed to update password: "+err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "password updated"})
}
