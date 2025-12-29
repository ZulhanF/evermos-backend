package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"
	"evermos-backend/pkg/utils"
	"strconv"

	"gorm.io/gorm"
)

type ProductService interface {
	CreateProduct(product *models.Product, photoURLs []string) error
	GetProductByID(id uint) (*models.Product, error)
	GetAllProducts(limit, offset int, filters map[string]string) ([]models.Product, error)
	UpdateProduct(id, userID uint, updates map[string]interface{}, photoURLs []string) error
	DeleteProduct(id, userID uint) error
}

type productService struct {
	productRepo repository.ProductRepository
	tokoRepo    repository.TokoRepository
}

func NewProductService(productRepo repository.ProductRepository, tokoRepo repository.TokoRepository) ProductService {
	return &productService{
		productRepo: productRepo,
		tokoRepo:    tokoRepo,
	}
}

func (s *productService) CreateProduct(product *models.Product, photoURLs []string) error {
	// Generate slug
	product.Slug = utils.GenerateSlug(product.NamaProduk)

	// Create product
	if err := s.productRepo.Create(product); err != nil {
		return err
	}

	// Create photos
	for _, url := range photoURLs {
		photo := &models.FotoProduct{
			ProductID: product.ID,
			Url:       url,
		}
		if err := s.productRepo.CreatePhoto(photo); err != nil {
			return err
		}
	}

	return nil
}

func (s *productService) GetProductByID(id uint) (*models.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("No Data Product")
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) GetAllProducts(limit, offset int, filters map[string]string) ([]models.Product, error) {
	// Convert filters to appropriate types
	filterMap := make(map[string]interface{})

	if namaProduk, ok := filters["nama_produk"]; ok {
		filterMap["nama_produk"] = namaProduk
	}

	if categoryIDStr, ok := filters["category_id"]; ok && categoryIDStr != "" {
		if categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			filterMap["category_id"] = uint(categoryID)
		}
	}

	if tokoIDStr, ok := filters["toko_id"]; ok && tokoIDStr != "" {
		if tokoID, err := strconv.ParseUint(tokoIDStr, 10, 32); err == nil {
			filterMap["toko_id"] = uint(tokoID)
		}
	}

	if minHargaStr, ok := filters["min_harga"]; ok && minHargaStr != "" {
		if minHarga, err := strconv.Atoi(minHargaStr); err == nil {
			filterMap["min_harga"] = minHarga
		}
	}

	if maxHargaStr, ok := filters["max_harga"]; ok && maxHargaStr != "" {
		if maxHarga, err := strconv.Atoi(maxHargaStr); err == nil {
			filterMap["max_harga"] = maxHarga
		}
	}

	return s.productRepo.GetAll(limit, offset, filterMap)
}

func (s *productService) UpdateProduct(id, userID uint, updates map[string]interface{}, photoURLs []string) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return errors.New("record not found")
	}

	// Check if user owns this product (through toko)
	toko, err := s.tokoRepo.GetByID(product.TokoID)
	if err != nil || toko.UserID != userID {
		return errors.New("Unauthorized")
	}

	// Update fields
	if namaProduk, ok := updates["nama_produk"].(string); ok && namaProduk != "" {
		product.NamaProduk = namaProduk
		product.Slug = utils.GenerateSlug(namaProduk)
	}

	if categoryID, ok := updates["category_id"].(uint); ok && categoryID > 0 {
		product.CategoryID = categoryID
	}

	if hargaReseller, ok := updates["harga_reseller"].(int); ok && hargaReseller > 0 {
		product.HargaReseller = hargaReseller
	}

	if hargaKonsumen, ok := updates["harga_konsumen"].(int); ok && hargaKonsumen > 0 {
		product.HargaKonsumen = hargaKonsumen
	}

	if stok, ok := updates["stok"].(int); ok {
		product.Stok = stok
	}

	if deskripsi, ok := updates["deskripsi"].(string); ok {
		product.Deskripsi = deskripsi
	}

	// Update product
	if err := s.productRepo.Update(product); err != nil {
		return err
	}

	// Add new photos if provided
	for _, url := range photoURLs {
		photo := &models.FotoProduct{
			ProductID: product.ID,
			Url:       url,
		}
		if err := s.productRepo.CreatePhoto(photo); err != nil {
			return err
		}
	}

	return nil
}

func (s *productService) DeleteProduct(id, userID uint) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return errors.New("record not found")
	}

	// Check if user owns this product
	toko, err := s.tokoRepo.GetByID(product.TokoID)
	if err != nil || toko.UserID != userID {
		return errors.New("Unauthorized")
	}

	return s.productRepo.Delete(id)
}
