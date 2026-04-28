package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type ProductService struct {
	DB *gorm.DB
}

func NewProductService(db *gorm.DB) *ProductService {
	return &ProductService{DB: db}
}

func (s *ProductService) List() ([]models.Product, error) {
	var items []models.Product
	err := s.DB.Preload("ProductCategory").Preload("DefaultUnit").Preload("ReferenceUnit").Order("name ASC").Find(&items).Error
	return items, err
}

func (s *ProductService) GetByID(id uint) (*models.Product, error) {
	var item models.Product
	err := s.DB.Preload("ProductCategory").Preload("DefaultUnit").Preload("ReferenceUnit").First(&item, id).Error
	return &item, err
}

func (s *ProductService) Create(item *models.Product) error {
	return s.DB.Create(item).Error
}

func (s *ProductService) Update(item *models.Product) error {
	return s.DB.Save(item).Error
}

func (s *ProductService) Delete(id uint) error {
	return s.DB.Delete(&models.Product{}, id).Error
}
