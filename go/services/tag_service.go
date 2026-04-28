package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type TagService struct {
	DB *gorm.DB
}

func NewTagService(db *gorm.DB) *TagService {
	return &TagService{DB: db}
}

func (s *TagService) List() ([]models.Tag, error) {
	var items []models.Tag
	err := s.DB.Order("name ASC").Find(&items).Error
	return items, err
}

func (s *TagService) GetByID(id uint) (*models.Tag, error) {
	var item models.Tag
	err := s.DB.First(&item, id).Error
	return &item, err
}

func (s *TagService) Create(item *models.Tag) error {
	return s.DB.Create(item).Error
}

func (s *TagService) Update(item *models.Tag) error {
	return s.DB.Save(item).Error
}

func (s *TagService) Delete(id uint) error {
	return s.DB.Delete(&models.Tag{}, id).Error
}
