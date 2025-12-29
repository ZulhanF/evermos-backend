package repository

import (
	"evermos-backend/internal/models"

	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *models.Product) error
	GetByID(id uint) (*models.Product, error)
	GetAll(limit, offset int, filters map[string]interface{}) ([]models.Product, error)
	Update(product *models.Product) error
	Delete(id uint) error
	CreatePhoto(photo *models.FotoProduct) error
	GetPhotosByProductID(productID uint) ([]models.FotoProduct, error)
	DeletePhoto(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) GetByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Toko").Preload("Category").Preload("Photos").First(&product, id).Error
	return &product, err
}

func (r *productRepository) GetAll(limit, offset int, filters map[string]interface{}) ([]models.Product, error) {
	var products []models.Product
	query := r.db.Preload("Toko").Preload("Category").Preload("Photos")

	// Apply filters
	if namaProduk, ok := filters["nama_produk"].(string); ok && namaProduk != "" {
		query = query.Where("nama_produk LIKE ?", "%"+namaProduk+"%")
	}

	if categoryID, ok := filters["category_id"].(uint); ok && categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}

	if tokoID, ok := filters["toko_id"].(uint); ok && tokoID > 0 {
		query = query.Where("toko_id = ?", tokoID)
	}

	if minHarga, ok := filters["min_harga"].(int); ok && minHarga > 0 {
		query = query.Where("harga_konsumen >= ?", minHarga)
	}

	if maxHarga, ok := filters["max_harga"].(int); ok && maxHarga > 0 {
		query = query.Where("harga_konsumen <= ?", maxHarga)
	}

	err := query.Limit(limit).Offset(offset).Find(&products).Error
	return products, err
}

func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *productRepository) CreatePhoto(photo *models.FotoProduct) error {
	return r.db.Create(photo).Error
}

func (r *productRepository) GetPhotosByProductID(productID uint) ([]models.FotoProduct, error) {
	var photos []models.FotoProduct
	err := r.db.Where("product_id = ?", productID).Find(&photos).Error
	return photos, err
}

func (r *productRepository) DeletePhoto(id uint) error {
	return r.db.Delete(&models.FotoProduct{}, id).Error
}
