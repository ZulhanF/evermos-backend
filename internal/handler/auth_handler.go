package handler

import (
	"encoding/json"
	"evermos-backend/internal/models"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	message, err := h.authService.Register(&user)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, message)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		NoTelp    string `json:"no_telp"`
		KataSandi string `json:"kata_sandi"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	data, err := h.authService.Login(credentials.NoTelp, credentials.KataSandi)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, data)
}
