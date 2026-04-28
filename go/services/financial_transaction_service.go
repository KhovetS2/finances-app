package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type FinancialTransactionService struct {
	DB *gorm.DB
}

func NewFinancialTransactionService(db *gorm.DB) *FinancialTransactionService {
	return &FinancialTransactionService{DB: db}
}

func (s *FinancialTransactionService) List() ([]models.FinancialTransaction, error) {
	var items []models.FinancialTransaction
	err := s.DB.Preload("ManagedPerson").Preload("Account").Preload("Category").
		Order("transaction_date DESC").Find(&items).Error
	return items, err
}

func (s *FinancialTransactionService) ListByPerson(personID uint) ([]models.FinancialTransaction, error) {
	var items []models.FinancialTransaction
	err := s.DB.Where("managed_person_id = ?", personID).
		Preload("Account").Preload("Category").
		Order("transaction_date DESC").Find(&items).Error
	return items, err
}

func (s *FinancialTransactionService) GetByID(id uint) (*models.FinancialTransaction, error) {
	var item models.FinancialTransaction
	err := s.DB.Preload("ManagedPerson").Preload("Account").Preload("Category").
		Preload("Tags").Preload("Tags.Tag").First(&item, id).Error
	return &item, err
}

func (s *FinancialTransactionService) Create(item *models.FinancialTransaction) error {
	return s.DB.Create(item).Error
}

func (s *FinancialTransactionService) Update(item *models.FinancialTransaction) error {
	return s.DB.Save(item).Error
}

func (s *FinancialTransactionService) Delete(id uint) error {
	return s.DB.Delete(&models.FinancialTransaction{}, id).Error
}
