package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type ProductCategoryService struct {
	DB *gorm.DB
}

func NewProductCategoryService(db *gorm.DB) *ProductCategoryService {
	return &ProductCategoryService{DB: db}
}

func (s *ProductCategoryService) List() ([]models.ProductCategory, error) {
	var items []models.ProductCategory
	err := s.DB.Preload("Parent").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *ProductCategoryService) GetByID(id uint) (*models.ProductCategory, error) {
	var item models.ProductCategory
	err := s.DB.Preload("Parent").Preload("Children").First(&item, id).Error
	return &item, err
}

func (s *ProductCategoryService) Create(item *models.ProductCategory) error {
	return s.DB.Create(item).Error
}

func (s *ProductCategoryService) Update(item *models.ProductCategory) error {
	return s.DB.Save(item).Error
}

func (s *ProductCategoryService) Delete(id uint) error {
	return s.DB.Delete(&models.ProductCategory{}, id).Error
}
