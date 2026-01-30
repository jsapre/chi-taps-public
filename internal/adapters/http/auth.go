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
	Username   string `json:"username"`
	Password   string `json:"password"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Mobile     string `json:"mobile"`
	DOB        string `json:"dob"`
	HumanToken string `json:"human_token"`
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

type VerifyEmailRequest struct {
	Username string `json:"username"`
	OTP      string `json:"otp"`
}

// Login handles the user login request and returns a JWT token or 2FA requirement.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	_ = middleware.GetLogMetadataForOp(r.Context(), domain.LoginOp)

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	result, needs2FA, err := h.Service.Login(req.Username, req.Password)
	if err != nil {
		JSONError(w, err.Error(), http.StatusUnauthorized)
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
	_ = middleware.GetLogMetadataForOp(r.Context(), domain.Verify2FAOp)
	var req Verify2FARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	token, err := h.Service.Verify2FA(req.UserID, req.OTP)
	if err != nil {
		JSONError(w, "Invalid or expired OTP", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
}

// Register handles the user registration request.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	_ = middleware.GetLogMetadataForOp(r.Context(), domain.RegisterOp)
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	user, err := h.Service.Register(&domain.User{
		Username:  req.Username,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Mobile:    req.Mobile,
		DOB:       req.DOB,
	}, req.Password, req.HumanToken)
	if err != nil {
		if err == domain.ErrEmailTaken {
			JSONError(w, err.Error(), http.StatusConflict)
			return
		}
		JSONError(w, "Registration Failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": user.ID, "status": "created"})
}

// GetProfile handles the request to get the user's profile.
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.GetProfileOp)

	user, err := h.Service.GetProfile(meta.UserID)
	if err != nil {
		JSONError(w, "Failed to get profile", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// GetQuota handles the request to get the user's storage quota usage.
func (h *AuthHandler) GetQuota(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.GetProfileOp)

	user, err := h.Service.GetProfile(meta.UserID)
	if err != nil {
		JSONError(w, "Failed to get quota", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{
		"used_bytes":  user.UsedBytes,
		"quota_bytes": user.QuotaBytes,
	})
}

// UpdateProfile handles the request to update the user's profile.
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.UpdateProfileOp)

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	updates := make(map[string]interface{})
	updates["first_name"] = req.FirstName
	updates["last_name"] = req.LastName
	updates["email"] = req.Email

	if req.Mobile != "" {
		updates["mobile"] = req.Mobile
	}
	if req.DOB != "" {
		updates["dob"] = req.DOB
	}

	if err := h.Service.UpdateProfile(meta.UserID, updates); err != nil {
		if err == domain.ErrEmailTaken {
			JSONError(w, err.Error(), http.StatusConflict)
			return
		}
		JSONError(w, "Failed to update profile: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// UpdatePassword handles the request to update the user's password.
func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	meta := middleware.GetLogMetadataForOp(ctx, domain.UpdatePasswordOp)

	var req UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	if err := h.Service.UpdatePassword(meta.UserID, req.OldPassword, req.NewPassword); err != nil {
		JSONError(w, "Failed to update password: "+err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "password updated"})
}

// VerifyEmail handles the email verification request.
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	_ = middleware.GetLogMetadataForOp(r.Context(), domain.VerifyEmailOp)

	var req VerifyEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	if err := h.Service.VerifyEmail(req.Username, req.OTP); err != nil {
		JSONError(w, "Verification Failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "email verified"})
}
