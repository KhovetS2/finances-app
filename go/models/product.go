package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID                         uint           `gorm:"primaryKey" json:"id"`
	ProductCategoryID          *uint          `gorm:"index" json:"product_category_id"`
	DefaultUnitID              *uint          `json:"default_unit_id"`
	ReferenceUnitID            *uint          `json:"reference_unit_id"`
	Name                       string         `gorm:"type:varchar(150);not null" json:"name"`
	Brand                      *string        `gorm:"type:varchar(100)" json:"brand"`
	ProductType                *string        `gorm:"type:varchar(50)" json:"product_type"`
	Barcode                    *string        `gorm:"type:varchar(100)" json:"barcode"`
	PackageSizeInReferenceUnit *float64       `gorm:"type:decimal(20,8)" json:"package_size_in_reference_unit"`
	Notes                      *string        `gorm:"type:text" json:"notes"`
	IsActive                   bool           `gorm:"not null;default:true" json:"is_active"`
	CreatedAt                  time.Time      `json:"created_at"`
	UpdatedAt                  time.Time      `json:"updated_at"`
	ArchivedAt                 *time.Time     `json:"archived_at"`
	DeletedAt                  gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ProductCategory *ProductCategory `gorm:"foreignKey:ProductCategoryID" json:"product_category,omitempty"`
	DefaultUnit     *Unit            `gorm:"foreignKey:DefaultUnitID" json:"default_unit,omitempty"`
	ReferenceUnit   *Unit            `gorm:"foreignKey:ReferenceUnitID" json:"reference_unit,omitempty"`
}

func (Product) TableName() string {
	return "product"
}
