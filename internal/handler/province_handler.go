package handler

import (
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"

	"github.com/gorilla/mux"
)

type ProvinceHandler struct {
	provinceService service.ProvinceService
}

func NewProvinceHandler(provinceService service.ProvinceService) *ProvinceHandler {
	return &ProvinceHandler{provinceService: provinceService}
}

func (h *ProvinceHandler) GetAllProvinces(w http.ResponseWriter, r *http.Request) {
	provinces, err := h.provinceService.GetAllProvinces()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, provinces)
}

func (h *ProvinceHandler) GetProvinceByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provID := vars["prov_id"]

	province, err := h.provinceService.GetProvinceByID(provID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, province)
}

func (h *ProvinceHandler) GetCitiesByProvinceID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provID := vars["prov_id"]

	cities, err := h.provinceService.GetCitiesByProvinceID(provID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, cities)
}

func (h *ProvinceHandler) GetCityByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cityID := vars["city_id"]

	city, err := h.provinceService.GetCityByID(cityID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, city)
}
