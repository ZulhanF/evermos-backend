package repository

import (
	"evermos-backend/internal/models"

	"gorm.io/gorm"
)

type TrxRepository interface {
	Create(trx *models.Trx) error
	CreateDetail(detail *models.DetailTrx) error
	CreateLogProduct(log *models.LogProduct) error
	GetByID(id uint, userID uint) (*models.Trx, error)
	GetByUserID(userID uint, limit, offset int) ([]models.Trx, error)
	Update(trx *models.Trx) error
}

type trxRepository struct {
	db *gorm.DB
}

func NewTrxRepository(db *gorm.DB) TrxRepository {
	return &trxRepository{db: db}
}

func (r *trxRepository) Create(trx *models.Trx) error {
	return r.db.Create(trx).Error
}

func (r *trxRepository) CreateDetail(detail *models.DetailTrx) error {
	return r.db.Create(detail).Error
}

func (r *trxRepository) CreateLogProduct(log *models.LogProduct) error {
	return r.db.Create(log).Error
}

func (r *trxRepository) GetByID(id uint, userID uint) (*models.Trx, error) {
	var trx models.Trx
	err := r.db.Preload("AlamatKirimData").
		Preload("DetailTrx").
		Preload("DetailTrx.Product").
		Preload("DetailTrx.Product.Photos").
		Preload("DetailTrx.Product.Category").
		Preload("DetailTrx.Toko").
		Where("id = ? AND user_id = ?", id, userID).
		First(&trx).Error
	return &trx, err
}

func (r *trxRepository) GetByUserID(userID uint, limit, offset int) ([]models.Trx, error) {
	var trxs []models.Trx
	err := r.db.Preload("AlamatKirimData").
		Preload("DetailTrx").
		Preload("DetailTrx.Product").
		Preload("DetailTrx.Product.Photos").
		Preload("DetailTrx.Product.Category").
		Preload("DetailTrx.Toko").
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&trxs).Error
	return trxs, err
}

func (r *trxRepository) Update(trx *models.Trx) error {
	return r.db.Save(trx).Error
}
