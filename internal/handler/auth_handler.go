package handler

import (
	"auth-service/internal/domain"
	"auth-service/internal/usecase"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type authHandler struct {
	authUsecase usecase.AuthUsecase
}

func NewAuthHandler(authUsecase usecase.AuthUsecase) AuthHandler {
	return &authHandler{authUsecase: authUsecase}
}

type SignUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *authHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var signUpRequest SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&signUpRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	signUpRequest.Username = strings.TrimSpace(signUpRequest.Username)
	signUpRequest.Email = strings.TrimSpace(strings.ToLower(signUpRequest.Email))
	signUpRequest.Password = strings.TrimSpace(signUpRequest.Password)
	if signUpRequest.Username == "" || signUpRequest.Email == "" || signUpRequest.Password == "" {
		http.Error(w, "username, email and password are required", http.StatusBadRequest)
		return
	}
	if !isValidEmail(signUpRequest.Email) {
		http.Error(w, "invalid email format", http.StatusBadRequest)
		return
	}
	if len(signUpRequest.Password) < 8 {
		http.Error(w, "password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	user := domain.User{
		Username:  signUpRequest.Username,
		Email:     signUpRequest.Email,
		Password:  signUpRequest.Password,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.authUsecase.CreateUser(r.Context(), user); err != nil {
		if err == usecase.ErrDuplicateEmailOrUsername {
			http.Error(w, "email or username already exists", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("User created successfully"))
}

func isValidEmail(s string) bool {
	at := strings.Index(s, "@")
	return at > 0 && at < len(s)-1 && strings.Contains(s[at+1:], ".")
}

func (h *authHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var loginRequest LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginRequest); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	loginRequest.Email = strings.TrimSpace(strings.ToLower(loginRequest.Email))
	if loginRequest.Email == "" || loginRequest.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	pair, err := h.authUsecase.Login(r.Context(), loginRequest.Email, loginRequest.Password)
	if err != nil {
		if err == usecase.ErrInvalidCredentials {
			http.Error(w, "invalid email or password", http.StatusUnauthorized)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(pair)
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *authHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.RefreshToken == "" {
		http.Error(w, "refresh_token is required", http.StatusBadRequest)
		return
	}

	pair, err := h.authUsecase.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if err == usecase.ErrInvalidToken || err == usecase.ErrExpiredToken {
			http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(pair)
}
