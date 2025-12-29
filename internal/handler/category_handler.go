package handler

import (
	"encoding/json"
	"evermos-backend/internal/models"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CategoryHandler struct {
	categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	if err := h.categoryService.CreateCategory(&category); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, category.ID)
}

func (h *CategoryHandler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categoryID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid category ID"})
		return
	}

	category, err := h.categoryService.GetCategoryByID(uint(categoryID))
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, category)
}

func (h *CategoryHandler) GetAllCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.GetAllCategories()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, categories)
}

func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categoryID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid category ID"})
		return
	}

	var body struct {
		NamaCategory string `json:"nama_category"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	if err := h.categoryService.UpdateCategory(uint(categoryID), body.NamaCategory); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}

func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categoryID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid category ID"})
		return
	}

	if err := h.categoryService.DeleteCategory(uint(categoryID)); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}
