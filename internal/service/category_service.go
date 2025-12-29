package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"

	"gorm.io/gorm"
)

type CategoryService interface {
	CreateCategory(category *models.Category) error
	GetCategoryByID(id uint) (*models.Category, error)
	GetAllCategories() ([]models.Category, error)
	UpdateCategory(id uint, namaCategory string) error
	DeleteCategory(id uint) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) CreateCategory(category *models.Category) error {
	return s.categoryRepo.Create(category)
}

func (s *categoryService) GetCategoryByID(id uint) (*models.Category, error) {
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("No Data Category")
		}
		return nil, err
	}
	return category, nil
}

func (s *categoryService) GetAllCategories() ([]models.Category, error) {
	return s.categoryRepo.GetAll()
}

func (s *categoryService) UpdateCategory(id uint, namaCategory string) error {
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return errors.New("record not found")
	}

	category.NamaCategory = namaCategory
	return s.categoryRepo.Update(category)
}

func (s *categoryService) DeleteCategory(id uint) error {
	_, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return errors.New("record not found")
	}

	return s.categoryRepo.Delete(id)
}
