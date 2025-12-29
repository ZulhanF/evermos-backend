package handler

import (
	"evermos-backend/internal/middleware"
	"evermos-backend/internal/models"
	"evermos-backend/internal/service"
	"evermos-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ProductHandler struct {
	productService service.ProductService
	tokoService    service.TokoService
	uploadPath     string
}

func NewProductHandler(productService service.ProductService, tokoService service.TokoService, uploadPath string) *ProductHandler {
	return &ProductHandler{
		productService: productService,
		tokoService:    tokoService,
		uploadPath:     uploadPath,
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	// Get user's toko
	toko, err := h.tokoService.GetMyToko(userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"User does not have a toko"})
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Failed to parse form"})
		return
	}

	// Parse product data
	namaProduk := r.FormValue("nama_produk")
	categoryIDStr := r.FormValue("category_id")
	hargaResellerStr := r.FormValue("harga_reseller")
	hargaKonsumenStr := r.FormValue("harga_konsumen")
	stokStr := r.FormValue("stok")
	deskripsi := r.FormValue("deskripsi")

	categoryID, _ := strconv.ParseUint(categoryIDStr, 10, 32)
	hargaReseller, _ := strconv.Atoi(hargaResellerStr)
	hargaKonsumen, _ := strconv.Atoi(hargaKonsumenStr)
	stok, _ := strconv.Atoi(stokStr)

	product := &models.Product{
		NamaProduk:    namaProduk,
		CategoryID:    uint(categoryID),
		HargaReseller: hargaReseller,
		HargaKonsumen: hargaKonsumen,
		Stok:          stok,
		Deskripsi:     deskripsi,
		TokoID:        toko.ID,
	}

	// Handle file uploads (multiple photos)
	var photoURLs []string
	files := r.MultipartForm.File["photos"]
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			continue
		}
		defer file.Close()

		filename, err := utils.UploadFile(file, fileHeader, h.uploadPath)
		if err != nil {
			continue
		}
		photoURLs = append(photoURLs, filename)
	}

	if err := h.productService.CreateProduct(product, photoURLs); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, product.ID)
}

func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	productID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid product ID"})
		return
	}

	product, err := h.productService.GetProductByID(uint(productID))
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, product)
}

func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	// Get pagination params
	pagination := utils.GetPaginationParams(
		r.URL.Query().Get("page"),
		r.URL.Query().Get("limit"),
	)

	// Get filters
	filters := map[string]string{
		"nama_produk": r.URL.Query().Get("nama_produk"),
		"category_id": r.URL.Query().Get("category_id"),
		"toko_id":     r.URL.Query().Get("toko_id"),
		"min_harga":   r.URL.Query().Get("min_harga"),
		"max_harga":   r.URL.Query().Get("max_harga"),
	}

	products, err := h.productService.GetAllProducts(pagination.Limit, pagination.GetOffset(), filters)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	response := map[string]interface{}{
		"data":  products,
		"page":  pagination.Page,
		"limit": pagination.Limit,
	}

	utils.SuccessResponse(w, response)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	productID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid product ID"})
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Failed to parse form"})
		return
	}

	// Parse updates
	updates := make(map[string]interface{})

	if namaProduk := r.FormValue("nama_produk"); namaProduk != "" {
		updates["nama_produk"] = namaProduk
	}

	if categoryIDStr := r.FormValue("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			updates["category_id"] = uint(categoryID)
		}
	}

	if hargaResellerStr := r.FormValue("harga_reseller"); hargaResellerStr != "" {
		if hargaReseller, err := strconv.Atoi(hargaResellerStr); err == nil {
			updates["harga_reseller"] = hargaReseller
		}
	}

	if hargaKonsumenStr := r.FormValue("harga_konsumen"); hargaKonsumenStr != "" {
		if hargaKonsumen, err := strconv.Atoi(hargaKonsumenStr); err == nil {
			updates["harga_konsumen"] = hargaKonsumen
		}
	}

	if stokStr := r.FormValue("stok"); stokStr != "" {
		if stok, err := strconv.Atoi(stokStr); err == nil {
			updates["stok"] = stok
		}
	}

	if deskripsi := r.FormValue("deskripsi"); deskripsi != "" {
		updates["deskripsi"] = deskripsi
	}

	// Handle file uploads
	var photoURLs []string
	files := r.MultipartForm.File["photos"]
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			continue
		}
		defer file.Close()

		filename, err := utils.UploadFile(file, fileHeader, h.uploadPath)
		if err != nil {
			continue
		}
		photoURLs = append(photoURLs, filename)
	}

	if err := h.productService.UpdateProduct(uint(productID), userID, updates, photoURLs); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
		return
	}

	vars := mux.Vars(r)
	productID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{"Invalid product ID"})
		return
	}

	if err := h.productService.DeleteProduct(uint(productID), userID); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	utils.SuccessResponse(w, "")
}
