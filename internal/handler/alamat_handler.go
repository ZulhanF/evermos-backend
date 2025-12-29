package handler

import (
	"encoding/json"
	"evermos-backend/internal/middleware"
	"evermos-backend/internal/models"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type AlamatHandler struct {
	alamatService service.AlamatService
}

func NewAlamatHandler(alamatService service.AlamatService) *AlamatHandler {
	return &AlamatHandler{alamatService: alamatService}
}

func (h *AlamatHandler) CreateAlamat(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	var alamat models.Alamat
	if err := json.NewDecoder(r.Body).Decode(&alamat); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	alamat.UserID = userID

	if err := h.alamatService.CreateAlamat(&alamat); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, alamat.ID)
}

func (h *AlamatHandler) GetAlamatByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	alamatID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid alamat ID"})
		return
	}

	alamat, err := h.alamatService.GetAlamatByID(uint(alamatID), userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, alamat)
}

func (h *AlamatHandler) GetMyAlamats(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	judulFilter := r.URL.Query().Get("judul_alamat")

	alamats, err := h.alamatService.GetMyAlamats(userID, judulFilter)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, alamats)
}

func (h *AlamatHandler) UpdateAlamat(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	alamatID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid alamat ID"})
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	if err := h.alamatService.UpdateAlamat(uint(alamatID), userID, updates); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}

func (h *AlamatHandler) DeleteAlamat(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	alamatID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid alamat ID"})
		return
	}

	if err := h.alamatService.DeleteAlamat(uint(alamatID), userID); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}
