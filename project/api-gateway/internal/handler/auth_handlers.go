package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"api-gateway/internal/identity"
	"api-gateway/internal/service"
)

type AuthHandler struct {
	client service.Auth
}

func NewAuthHandler(client service.Auth) *AuthHandler {
	return &AuthHandler{
		client: client,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON",
		})
		return
	}

	req.Login = strings.TrimSpace(req.Login)

	if req.Login == "" || req.Password == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "login and password are required",
		})
		return
	}

	userID, err := h.client.Register(r.Context(), req.Login, req.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]int64{
		"user_id": userID,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON",
		})
		return
	}

	req.Login = strings.TrimSpace(req.Login)

	if req.Login == "" || req.Password == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "login and password are required",
		})
		return
	}

	token, err := h.client.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"access_token": token,
	})
}

func AuthMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	userID, ok := identity.UserIDFromContext(r.Context())
	if !ok {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]int64{
		"user_id": userID,
	})
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrLoginAlreadyExists):
		WriteJSON(w, http.StatusConflict, map[string]string{
			"error": "login already exists",
		})

	case errors.Is(err, service.ErrInvalidArgument):
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid argument",
		})

	case errors.Is(err, service.ErrInvalidCredentials):
		WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid login or password",
		})

	case errors.Is(err, service.ErrTimeout):
		WriteJSON(w, http.StatusGatewayTimeout, map[string]string{
			"error": "auth service timeout",
		})

	case errors.Is(err, service.ErrAuthUnavailable):
		WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "auth service unavailable",
		})

	default:
		WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}
}
