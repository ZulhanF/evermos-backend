package service

import (
	"errors"
	"evermos-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	GetProfile(userID uint) (map[string]interface{}, error)
	UpdateProfile(userID uint, updates map[string]interface{}) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetProfile(userID uint) (map[string]interface{}, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("User not found")
		}
		return nil, err
	}

	response := map[string]interface{}{
		"nama":          user.Nama,
		"no_telp":       user.NoTelp,
		"tanggal_Lahir": user.TanggalLahir,
		"tentang":       user.Tentang,
		"pekerjaan":     user.Pekerjaan,
		"email":         user.Email,
	}

	if user.IDProvinsi != "" {
		response["id_provinsi"] = map[string]string{
			"id":   user.IDProvinsi,
			"name": "",
		}
	}

	if user.IDKota != "" {
		response["id_kota"] = map[string]string{
			"id":          user.IDKota,
			"province_id": user.IDProvinsi,
			"name":        "",
		}
	}

	return response, nil
}

func (s *userService) UpdateProfile(userID uint, updates map[string]interface{}) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	// Update fields
	if nama, ok := updates["nama"].(string); ok {
		user.Nama = nama
	}

	if kataSandi, ok := updates["kata_sandi"].(string); ok && kataSandi != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(kataSandi), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.KataSandi = string(hashedPassword)
	}

	if noTelp, ok := updates["no_telp"].(string); ok {
		// Check if phone already exists for another user
		existingUser, err := s.userRepo.GetByPhone(noTelp)
		if err == nil && existingUser.ID != userID {
			return errors.New("Phone number already exists")
		}
		user.NoTelp = noTelp
	}

	if tanggalLahir, ok := updates["tanggal_Lahir"].(string); ok {
		user.TanggalLahir = tanggalLahir
	}

	if tentang, ok := updates["tentang"].(string); ok {
		user.Tentang = tentang
	}

	if pekerjaan, ok := updates["pekerjaan"].(string); ok {
		user.Pekerjaan = pekerjaan
	}

	if email, ok := updates["email"].(string); ok {
		// Check if email already exists for another user
		existingUser, err := s.userRepo.GetByEmail(email)
		if err == nil && existingUser.ID != userID {
			return errors.New("Email already exists")
		}
		user.Email = email
	}

	if idProvinsi, ok := updates["id_provinsi"].(string); ok {
		user.IDProvinsi = idProvinsi
	}

	if idKota, ok := updates["id_kota"].(string); ok {
		user.IDKota = idKota
	}

	return s.userRepo.Update(user)
}
