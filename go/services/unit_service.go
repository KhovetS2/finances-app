package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type UnitService struct {
	DB *gorm.DB
}

func NewUnitService(db *gorm.DB) *UnitService {
	return &UnitService{DB: db}
}

func (s *UnitService) ListGroups() ([]models.UnitGroup, error) {
	var items []models.UnitGroup
	err := s.DB.Preload("Units").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *UnitService) ListUnits() ([]models.Unit, error) {
	var items []models.Unit
	err := s.DB.Preload("UnitGroup").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *UnitService) GetUnitByID(id uint) (*models.Unit, error) {
	var item models.Unit
	err := s.DB.Preload("UnitGroup").First(&item, id).Error
	return &item, err
}
