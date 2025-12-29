package service

import (
	"errors"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"
	"evermos-backend/pkg/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Register(user *models.User) (string, error)
	Login(email, password string) (map[string]interface{}, error)
}

type authService struct {
	userRepo repository.UserRepository
	tokoRepo repository.TokoRepository
	jwtSecret string
}

func NewAuthService(userRepo repository.UserRepository, tokoRepo repository.TokoRepository, jwtSecret string) AuthService {
	return &authService{
		userRepo: userRepo,
		tokoRepo: tokoRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *authService) Register(user *models.User) (string, error) {
	// Check if email already exists
	existingUser, err := s.userRepo.GetByEmail(user.Email)
	if err == nil && existingUser.ID > 0 {
		return "", errors.New("Error 1062: Duplicate entry '" + user.Email + "' for key 'users.email'")
	}

	// Check if phone already exists
	existingUser, err = s.userRepo.GetByPhone(user.NoTelp)
	if err == nil && existingUser.ID > 0 {
		return "", errors.New("Error 1062: Duplicate entry '" + user.NoTelp + "' for key 'users.no_telp'")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user.KataSandi = string(hashedPassword)

	// Create user
	if err := s.userRepo.Create(user); err != nil {
		return "", err
	}

	// Auto-create toko for the user
	namaToko := strings.ReplaceAll(user.Nama, " ", "-")
	if len(namaToko) > 50 {
		namaToko = namaToko[:50]
	}

	toko := &models.Toko{
		NamaToko: namaToko,
		UserID:   user.ID,
		UrlFoto:  "",
	}

	if err := s.tokoRepo.Create(toko); err != nil {
		return "", err
	}

	return "Register Succeed", nil
}

func (s *authService) Login(noTelp, password string) (map[string]interface{}, error) {
	// Get user by phone
	user, err := s.userRepo.GetByPhone(noTelp)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("No Telp atau kata sandi salah")
		}
		return nil, err
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(password)); err != nil {
		return nil, errors.New("No Telp atau kata sandi salah")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID, user.Email, user.IsAdmin, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// Prepare response data
	responseData := map[string]interface{}{
		"nama":           user.Nama,
		"no_telp":        user.NoTelp,
		"tanggal_Lahir":  user.TanggalLahir,
		"tentang":        user.Tentang,
		"pekerjaan":      user.Pekerjaan,
		"email":          user.Email,
		"token":          token,
	}

	// Add province and city if available
	if user.IDProvinsi != "" {
		responseData["id_provinsi"] = map[string]string{
			"id":   user.IDProvinsi,
			"name": "", // Will be filled from province API
		}
	}

	if user.IDKota != "" {
		responseData["id_kota"] = map[string]string{
			"id":           user.IDKota,
			"province_id":  user.IDProvinsi,
			"name":         "", // Will be filled from city API
		}
	}

	return responseData, nil
}
