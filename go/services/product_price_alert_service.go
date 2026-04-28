package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type ProductPriceAlertService struct {
	DB *gorm.DB
}

func NewProductPriceAlertService(db *gorm.DB) *ProductPriceAlertService {
	return &ProductPriceAlertService{DB: db}
}

func (s *ProductPriceAlertService) List() ([]models.ProductPriceAlertConfig, error) {
	var items []models.ProductPriceAlertConfig
	err := s.DB.Preload("ManagedPerson").Preload("Product").
		Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *ProductPriceAlertService) GetByID(id uint) (*models.ProductPriceAlertConfig, error) {
	var item models.ProductPriceAlertConfig
	err := s.DB.Preload("ManagedPerson").Preload("Product").First(&item, id).Error
	return &item, err
}

func (s *ProductPriceAlertService) Create(item *models.ProductPriceAlertConfig) error {
	return s.DB.Create(item).Error
}

func (s *ProductPriceAlertService) Update(item *models.ProductPriceAlertConfig) error {
	return s.DB.Save(item).Error
}

func (s *ProductPriceAlertService) Delete(id uint) error {
	return s.DB.Delete(&models.ProductPriceAlertConfig{}, id).Error
}
