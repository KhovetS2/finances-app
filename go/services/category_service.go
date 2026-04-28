package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type CategoryService struct {
	DB *gorm.DB
}

func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{DB: db}
}

func (s *CategoryService) List() ([]models.Category, error) {
	var items []models.Category
	err := s.DB.Preload("Parent").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *CategoryService) ListRoots() ([]models.Category, error) {
	var items []models.Category
	err := s.DB.Where("parent_id IS NULL").Preload("Children").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *CategoryService) GetByID(id uint) (*models.Category, error) {
	var item models.Category
	err := s.DB.Preload("Parent").Preload("Children").First(&item, id).Error
	return &item, err
}

func (s *CategoryService) Create(item *models.Category) error {
	return s.DB.Create(item).Error
}

func (s *CategoryService) Update(item *models.Category) error {
	return s.DB.Save(item).Error
}

func (s *CategoryService) Delete(id uint) error {
	return s.DB.Delete(&models.Category{}, id).Error
}
