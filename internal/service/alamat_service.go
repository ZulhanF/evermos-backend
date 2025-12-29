package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"

	"gorm.io/gorm"
)

type AlamatService interface {
	CreateAlamat(alamat *models.Alamat) error
	GetAlamatByID(alamatID, userID uint) (*models.Alamat, error)
	GetMyAlamats(userID uint, judulFilter string) ([]models.Alamat, error)
	UpdateAlamat(alamatID, userID uint, updates map[string]interface{}) error
	DeleteAlamat(alamatID, userID uint) error
}

type alamatService struct {
	alamatRepo repository.AlamatRepository
}

func NewAlamatService(alamatRepo repository.AlamatRepository) AlamatService {
	return &alamatService{alamatRepo: alamatRepo}
}

func (s *alamatService) CreateAlamat(alamat *models.Alamat) error {
	return s.alamatRepo.Create(alamat)
}

func (s *alamatService) GetAlamatByID(alamatID, userID uint) (*models.Alamat, error) {
	alamat, err := s.alamatRepo.GetByID(alamatID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Alamat not found")
		}
		return nil, err
	}

	// Check if user owns this alamat
	if alamat.UserID != userID {
		return nil, errors.New("Unauthorized")
	}

	return alamat, nil
}

func (s *alamatService) GetMyAlamats(userID uint, judulFilter string) ([]models.Alamat, error) {
	return s.alamatRepo.GetByUserID(userID, judulFilter)
}

func (s *alamatService) UpdateAlamat(alamatID, userID uint, updates map[string]interface{}) error {
	alamat, err := s.alamatRepo.GetByID(alamatID)
	if err != nil {
		return errors.New("record not found")
	}

	// Check if user owns this alamat
	if alamat.UserID != userID {
		return errors.New("Unauthorized")
	}

	// Update fields
	if judulAlamat, ok := updates["judul_alamat"].(string); ok {
		alamat.JudulAlamat = judulAlamat
	}

	if namaPenerima, ok := updates["nama_penerima"].(string); ok {
		alamat.NamaPenerima = namaPenerima
	}

	if noTelp, ok := updates["no_telp"].(string); ok {
		alamat.NoTelp = noTelp
	}

	if detailAlamat, ok := updates["detail_alamat"].(string); ok {
		alamat.DetailAlamat = detailAlamat
	}

	return s.alamatRepo.Update(alamat)
}

func (s *alamatService) DeleteAlamat(alamatID, userID uint) error {
	alamat, err := s.alamatRepo.GetByID(alamatID)
	if err != nil {
		return errors.New("record not found")
	}

	// Check if user owns this alamat
	if alamat.UserID != userID {
		return errors.New("Unauthorized")
	}

	return s.alamatRepo.Delete(alamatID)
}
