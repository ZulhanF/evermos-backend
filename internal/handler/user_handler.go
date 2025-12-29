package handler

import (
	"encoding/json"
	"evermos-backend/internal/middleware"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	profile, err := h.userService.GetProfile(userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, profile)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	if err := h.userService.UpdateProfile(userID, updates); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}
