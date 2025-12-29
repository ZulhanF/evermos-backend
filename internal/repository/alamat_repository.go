package repository

import (
	"evermos-backend/internal/models"

	"gorm.io/gorm"
)

type AlamatRepository interface {
	Create(alamat *models.Alamat) error
	GetByID(id uint) (*models.Alamat, error)
	GetByUserID(userID uint, judulFilter string) ([]models.Alamat, error)
	Update(alamat *models.Alamat) error
	Delete(id uint) error
}

type alamatRepository struct {
	db *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) AlamatRepository {
	return &alamatRepository{db: db}
}

func (r *alamatRepository) Create(alamat *models.Alamat) error {
	return r.db.Create(alamat).Error
}

func (r *alamatRepository) GetByID(id uint) (*models.Alamat, error) {
	var alamat models.Alamat
	err := r.db.First(&alamat, id).Error
	return &alamat, err
}

func (r *alamatRepository) GetByUserID(userID uint, judulFilter string) ([]models.Alamat, error) {
	var alamats []models.Alamat
	query := r.db.Where("user_id = ?", userID)

	if judulFilter != "" {
		query = query.Where("judul_alamat LIKE ?", "%"+judulFilter+"%")
	}

	err := query.Find(&alamats).Error
	return alamats, err
}

func (r *alamatRepository) Update(alamat *models.Alamat) error {
	return r.db.Save(alamat).Error
}

func (r *alamatRepository) Delete(id uint) error {
	return r.db.Delete(&models.Alamat{}, id).Error
}
