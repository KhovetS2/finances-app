package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type AccountService struct {
	DB *gorm.DB
}

func NewAccountService(db *gorm.DB) *AccountService {
	return &AccountService{DB: db}
}

func (s *AccountService) List() ([]models.Account, error) {
	var items []models.Account
	err := s.DB.Preload("ManagedPerson").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *AccountService) ListByPerson(personID uint) ([]models.Account, error) {
	var items []models.Account
	err := s.DB.Where("managed_person_id = ?", personID).Order("name ASC").Find(&items).Error
	return items, err
}

func (s *AccountService) GetByID(id uint) (*models.Account, error) {
	var item models.Account
	err := s.DB.Preload("ManagedPerson").First(&item, id).Error
	return &item, err
}

func (s *AccountService) Create(item *models.Account) error {
	return s.DB.Create(item).Error
}

func (s *AccountService) Update(item *models.Account) error {
	return s.DB.Save(item).Error
}

func (s *AccountService) Delete(id uint) error {
	return s.DB.Delete(&models.Account{}, id).Error
}
