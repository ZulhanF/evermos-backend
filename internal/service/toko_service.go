package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"

	"gorm.io/gorm"
)

type TokoService interface {
	GetMyToko(userID uint) (*models.Toko, error)
	GetTokoByID(tokoID uint) (*models.Toko, error)
	GetAllToko(limit, offset int, namaFilter string) ([]models.Toko, error)
	UpdateToko(tokoID, userID uint, namaToko, urlFoto string) error
}

type tokoService struct {
	tokoRepo repository.TokoRepository
}

func NewTokoService(tokoRepo repository.TokoRepository) TokoService {
	return &tokoService{tokoRepo: tokoRepo}
}

func (s *tokoService) GetMyToko(userID uint) (*models.Toko, error) {
	toko, err := s.tokoRepo.GetByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Toko tidak ditemukan")
		}
		return nil, err
	}
	return toko, nil
}

func (s *tokoService) GetTokoByID(tokoID uint) (*models.Toko, error) {
	toko, err := s.tokoRepo.GetByID(tokoID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Toko tidak ditemukan")
		}
		return nil, err
	}
	return toko, nil
}

func (s *tokoService) GetAllToko(limit, offset int, namaFilter string) ([]models.Toko, error) {
	return s.tokoRepo.GetAll(limit, offset, namaFilter)
}

func (s *tokoService) UpdateToko(tokoID, userID uint, namaToko, urlFoto string) error {
	toko, err := s.tokoRepo.GetByID(tokoID)
	if err != nil {
		return errors.New("record not found")
	}

	// Check if user owns this toko
	if toko.UserID != userID {
		return errors.New("Unauthorized")
	}

	if namaToko != "" {
		toko.NamaToko = namaToko
	}

	if urlFoto != "" {
		toko.UrlFoto = urlFoto
	}

	return s.tokoRepo.Update(toko)
}
