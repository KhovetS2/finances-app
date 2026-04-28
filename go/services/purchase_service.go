package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type PurchaseService struct {
	DB *gorm.DB
}

func NewPurchaseService(db *gorm.DB) *PurchaseService {
	return &PurchaseService{DB: db}
}

func (s *PurchaseService) List() ([]models.Purchase, error) {
	var items []models.Purchase
	err := s.DB.Preload("ManagedPerson").Preload("Merchant").Preload("FinancialTransaction").
		Order("purchase_date DESC").Find(&items).Error
	return items, err
}

func (s *PurchaseService) GetByID(id uint) (*models.Purchase, error) {
	var item models.Purchase
	err := s.DB.Preload("ManagedPerson").Preload("Merchant").Preload("FinancialTransaction").
		Preload("Items").Preload("Items.Product").Preload("Items.PurchasedUnit").
		Preload("Items.ReferenceUnit").First(&item, id).Error
	return &item, err
}

func (s *PurchaseService) Create(item *models.Purchase) error {
	return s.DB.Create(item).Error
}

func (s *PurchaseService) Update(item *models.Purchase) error {
	return s.DB.Save(item).Error
}

func (s *PurchaseService) Delete(id uint) error {
	return s.DB.Delete(&models.Purchase{}, id).Error
}
