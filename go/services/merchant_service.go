package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type MerchantService struct {
	DB *gorm.DB
}

func NewMerchantService(db *gorm.DB) *MerchantService {
	return &MerchantService{DB: db}
}

func (s *MerchantService) List() ([]models.Merchant, error) {
	var items []models.Merchant
	err := s.DB.Order("name ASC").Find(&items).Error
	return items, err
}

func (s *MerchantService) GetByID(id uint) (*models.Merchant, error) {
	var item models.Merchant
	err := s.DB.First(&item, id).Error
	return &item, err
}

func (s *MerchantService) Create(item *models.Merchant) error {
	return s.DB.Create(item).Error
}

func (s *MerchantService) Update(item *models.Merchant) error {
	return s.DB.Save(item).Error
}

func (s *MerchantService) Delete(id uint) error {
	return s.DB.Delete(&models.Merchant{}, id).Error
}
