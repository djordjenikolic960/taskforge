package httpx

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/djordjenikolic960/taskforge/internal/service"
)

type AuthService interface {
	Signup(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (string, error)
	GetMe(ctx context.Context, userID string) (email string, createdAt time.Time, err error)
}

type AuthHandlers struct {
	auth AuthService
}

func NewAuthHandlers(auth AuthService) *AuthHandlers {
	return &AuthHandlers{auth: auth}
}

type signupReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandlers) Signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req signupReq
	if err := ReadJSON(r, &req); err != nil || req.Email == "" || req.Password == "" {
		WriteJSON(w, 400, map[string]string{"error": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.auth.Signup(ctx, req.Email, req.Password); err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			WriteJSON(w, http.StatusConflict, map[string]string{"error": "email already taken"})
			return
		}
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	WriteJSON(w, 201, map[string]string{"status": "created"})
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req loginReq
	if err := ReadJSON(r, &req); err != nil || req.Email == "" || req.Password == "" {
		WriteJSON(w, 400, map[string]string{"error": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	token, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
			return
		}
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	WriteJSON(w, 200, map[string]string{"token": token})
}

func (h *AuthHandlers) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	email, createdAt, err := h.auth.GetMe(r.Context(), userID)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"id":        userID,
		"email":     email,
		"createdAt": createdAt.UTC().Format(time.RFC3339),
	})
}
