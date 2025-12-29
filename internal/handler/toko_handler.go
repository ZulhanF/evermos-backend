package handler

import (
	"evermos-backend/internal/middleware"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type TokoHandler struct {
	tokoService service.TokoService
	uploadPath  string
}

func NewTokoHandler(tokoService service.TokoService, uploadPath string) *TokoHandler {
	return &TokoHandler{
		tokoService: tokoService,
		uploadPath:  uploadPath,
	}
}

func (h *TokoHandler) GetMyToko(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	toko, err := h.tokoService.GetMyToko(userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, toko)
}

func (h *TokoHandler) GetTokoByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tokoID, err := strconv.ParseUint(vars["id_toko"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid toko ID"})
		return
	}

	toko, err := h.tokoService.GetTokoByID(uint(tokoID))
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, toko)
}

func (h *TokoHandler) GetAllToko(w http.ResponseWriter, r *http.Request) {
	// Get pagination params
	pagination := utils.GetPaginationParams(
		r.URL.Query().Get("page"),
		r.URL.Query().Get("limit"),
	)

	namaFilter := r.URL.Query().Get("nama")

	tokos, err := h.tokoService.GetAllToko(pagination.Limit, pagination.GetOffset(), namaFilter)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	response := map[string]interface{}{
		"page":  pagination.Page,
		"limit": pagination.Limit,
		"data":  tokos,
	}

	utils.SuccessResponse(w, response)
}

func (h *TokoHandler) UpdateToko(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	tokoID, err := strconv.ParseUint(vars["id_toko"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid toko ID"})
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Failed to parse form"})
		return
	}

	namaToko := r.FormValue("nama_toko")
	var urlFoto string

	// Handle file upload
	file, fileHeader, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()
		filename, err := utils.UploadFile(file, fileHeader, h.uploadPath)
		if err != nil {
			utils.ErrorResponse(w, http.StatusInternalServerError, []string{"Failed to upload file"})
			return
		}
		urlFoto = filename
	}

	if err := h.tokoService.UpdateToko(uint(tokoID), userID, namaToko, urlFoto); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "Update toko succeed")
}
