package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type ManagedPersonService struct {
	DB *gorm.DB
}

func NewManagedPersonService(db *gorm.DB) *ManagedPersonService {
	return &ManagedPersonService{DB: db}
}

func (s *ManagedPersonService) List() ([]models.ManagedPerson, error) {
	var items []models.ManagedPerson
	err := s.DB.Order("name ASC").Find(&items).Error
	return items, err
}

func (s *ManagedPersonService) GetByID(id uint) (*models.ManagedPerson, error) {
	var item models.ManagedPerson
	err := s.DB.Preload("Accounts").First(&item, id).Error
	return &item, err
}

func (s *ManagedPersonService) Create(item *models.ManagedPerson) error {
	return s.DB.Create(item).Error
}

func (s *ManagedPersonService) Update(item *models.ManagedPerson) error {
	return s.DB.Save(item).Error
}

func (s *ManagedPersonService) Delete(id uint) error {
	return s.DB.Delete(&models.ManagedPerson{}, id).Error
}
