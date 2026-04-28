package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type CreditCardService struct {
	DB *gorm.DB
}

func NewCreditCardService(db *gorm.DB) *CreditCardService {
	return &CreditCardService{DB: db}
}

func (s *CreditCardService) ListPlans() ([]models.CreditCardInstallmentPlan, error) {
	var items []models.CreditCardInstallmentPlan
	err := s.DB.Preload("ManagedPerson").Preload("CreditCard").
		Preload("Installments").Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *CreditCardService) GetPlanByID(id uint) (*models.CreditCardInstallmentPlan, error) {
	var item models.CreditCardInstallmentPlan
	err := s.DB.Preload("ManagedPerson").Preload("CreditCard").
		Preload("PurchaseFinancialTransaction").
		Preload("Installments").First(&item, id).Error
	return &item, err
}

func (s *CreditCardService) CreatePlan(item *models.CreditCardInstallmentPlan) error {
	return s.DB.Create(item).Error
}

func (s *CreditCardService) UpdatePlan(item *models.CreditCardInstallmentPlan) error {
	return s.DB.Save(item).Error
}

func (s *CreditCardService) DeletePlan(id uint) error {
	return s.DB.Delete(&models.CreditCardInstallmentPlan{}, id).Error
}

func (s *CreditCardService) UpdateInstallment(item *models.CreditCardInstallment) error {
	return s.DB.Save(item).Error
}

func (s *CreditCardService) ListCards() ([]models.CreditCard, error) {
	var items []models.CreditCard
	err := s.DB.Preload("ManagedPerson").Preload("Account").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *CreditCardService) GetCardByID(id uint) (*models.CreditCard, error) {
	var item models.CreditCard
	err := s.DB.Preload("ManagedPerson").Preload("Account").First(&item, id).Error
	return &item, err
}

func (s *CreditCardService) CreateCard(item *models.CreditCard) error {
	return s.DB.Create(item).Error
}

func (s *CreditCardService) UpdateCard(item *models.CreditCard) error {
	return s.DB.Save(item).Error
}

func (s *CreditCardService) DeleteCard(id uint) error {
	return s.DB.Delete(&models.CreditCard{}, id).Error
}
