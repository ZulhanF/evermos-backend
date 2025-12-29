package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type TrxService interface {
	CreateTransaction(userID, alamatKirim uint, methodBayar string, details []map[string]interface{}) (uint, error)
	GetTransactionByID(trxID, userID uint) (*models.Trx, error)
	GetMyTransactions(userID uint, limit, offset int) ([]models.Trx, error)
}

type trxService struct {
	trxRepo     repository.TrxRepository
	productRepo repository.ProductRepository
	alamatRepo  repository.AlamatRepository
}

func NewTrxService(trxRepo repository.TrxRepository, productRepo repository.ProductRepository, alamatRepo repository.AlamatRepository) TrxService {
	return &trxService{
		trxRepo:     trxRepo,
		productRepo: productRepo,
		alamatRepo:  alamatRepo,
	}
}

func (s *trxService) CreateTransaction(userID, alamatKirim uint, methodBayar string, details []map[string]interface{}) (uint, error) {
	// Validate alamat belongs to user
	alamat, err := s.alamatRepo.GetByID(alamatKirim)
	if err != nil || alamat.UserID != userID {
		return 0, errors.New("Invalid alamat kirim")
	}

	// Calculate total and validate products
	var totalHarga int
	for _, detail := range details {
		productID := uint(detail["product_id"].(float64))
		kuantitas := int(detail["kuantitas"].(float64))

		product, err := s.productRepo.GetByID(productID)
		if err != nil {
			return 0, errors.New("Product not found")
		}

		// Check stock
		if product.Stok < kuantitas {
			return 0, errors.New("Insufficient stock for product: " + product.NamaProduk)
		}

		totalHarga += product.HargaKonsumen * kuantitas
	}

	// Generate invoice code
	kodeInvoice := fmt.Sprintf("INV-%d", time.Now().Unix())

	// Create transaction
	trx := &models.Trx{
		UserID:      userID,
		AlamatKirim: alamatKirim,
		HargaTotal:  totalHarga,
		KodeInvoice: kodeInvoice,
		MethodBayar: methodBayar,
	}

	if err := s.trxRepo.Create(trx); err != nil {
		return 0, err
	}

	// Create transaction details and log products
	for _, detail := range details {
		productID := uint(detail["product_id"].(float64))
		kuantitas := int(detail["kuantitas"].(float64))

		product, _ := s.productRepo.GetByID(productID)

		// Create detail transaction
		detailTrx := &models.DetailTrx{
			TrxID:      trx.ID,
			ProductID:  productID,
			TokoID:     product.TokoID,
			Kuantitas:  kuantitas,
			HargaTotal: product.HargaKonsumen * kuantitas,
		}

		if err := s.trxRepo.CreateDetail(detailTrx); err != nil {
			return 0, err
		}

		// Create log product
		logProduct := &models.LogProduct{
			ProductID:     product.ID,
			NamaProduk:    product.NamaProduk,
			Slug:          product.Slug,
			HargaReseller: product.HargaReseller,
			HargaKonsumen: product.HargaKonsumen,
			Deskripsi:     product.Deskripsi,
			TokoID:        product.TokoID,
			CategoryID:    product.CategoryID,
		}

		if err := s.trxRepo.CreateLogProduct(logProduct); err != nil {
			return 0, err
		}

		// Update product stock
		product.Stok -= kuantitas
		if err := s.productRepo.Update(product); err != nil {
			return 0, err
		}
	}

	return trx.ID, nil
}

func (s *trxService) GetTransactionByID(trxID, userID uint) (*models.Trx, error) {
	trx, err := s.trxRepo.GetByID(trxID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("No Data Trx")
		}
		return nil, err
	}
	return trx, nil
}

func (s *trxService) GetMyTransactions(userID uint, limit, offset int) ([]models.Trx, error) {
	return s.trxRepo.GetByUserID(userID, limit, offset)
}
