package repository

import (
	"evermos-backend/internal/models"

	"gorm.io/gorm"
)

type TokoRepository interface {
	Create(toko *models.Toko) error
	GetByID(id uint) (*models.Toko, error)
	GetByUserID(userID uint) (*models.Toko, error)
	GetAll(limit, offset int, namaFilter string) ([]models.Toko, error)
	Update(toko *models.Toko) error
	Delete(id uint) error
}

type tokoRepository struct {
	db *gorm.DB
}

func NewTokoRepository(db *gorm.DB) TokoRepository {
	return &tokoRepository{db: db}
}

func (r *tokoRepository) Create(toko *models.Toko) error {
	return r.db.Create(toko).Error
}

func (r *tokoRepository) GetByID(id uint) (*models.Toko, error) {
	var toko models.Toko
	err := r.db.First(&toko, id).Error
	return &toko, err
}

func (r *tokoRepository) GetByUserID(userID uint) (*models.Toko, error) {
	var toko models.Toko
	err := r.db.Where("user_id = ?", userID).First(&toko).Error
	return &toko, err
}

func (r *tokoRepository) GetAll(limit, offset int, namaFilter string) ([]models.Toko, error) {
	var tokos []models.Toko
	query := r.db

	if namaFilter != "" {
		query = query.Where("nama_toko LIKE ?", "%"+namaFilter+"%")
	}

	err := query.Limit(limit).Offset(offset).Find(&tokos).Error
	return tokos, err
}

func (r *tokoRepository) Update(toko *models.Toko) error {
	return r.db.Save(toko).Error
}

func (r *tokoRepository) Delete(id uint) error {
	return r.db.Delete(&models.Toko{}, id).Error
}
