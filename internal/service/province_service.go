package service

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Province struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type City struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

type ProvinceService interface {
	GetAllProvinces() ([]Province, error)
	GetProvinceByID(id string) (*Province, error)
	GetCitiesByProvinceID(provinceID string) ([]City, error)
	GetCityByID(id string) (*City, error)
}

type provinceService struct {
	baseURL string
}

func NewProvinceService() ProvinceService {
	return &provinceService{
		baseURL: "https://www.emsifa.com/api-wilayah-indonesia/api",
	}
}

func (s *provinceService) GetAllProvinces() ([]Province, error) {
	url := fmt.Sprintf("%s/provinces.json", s.baseURL)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var provinces []Province
	if err := json.NewDecoder(resp.Body).Decode(&provinces); err != nil {
		return nil, err
	}

	return provinces, nil
}

func (s *provinceService) GetProvinceByID(id string) (*Province, error) {
	url := fmt.Sprintf("%s/province/%s.json", s.baseURL, id)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var province Province
	if err := json.NewDecoder(resp.Body).Decode(&province); err != nil {
		return nil, err
	}

	return &province, nil
}

func (s *provinceService) GetCitiesByProvinceID(provinceID string) ([]City, error) {
	url := fmt.Sprintf("%s/regencies/%s.json", s.baseURL, provinceID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var cities []City
	if err := json.NewDecoder(resp.Body).Decode(&cities); err != nil {
		return nil, err
	}

	return cities, nil
}

func (s *provinceService) GetCityByID(id string) (*City, error) {
	url := fmt.Sprintf("%s/regency/%s.json", s.baseURL, id)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var city City
	if err := json.NewDecoder(resp.Body).Decode(&city); err != nil {
		return nil, err
	}

	return &city, nil
}
