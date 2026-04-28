package models

import (
	"time"

	"gorm.io/gorm"
)

type ProductCategory struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ParentID   *uint          `gorm:"index" json:"parent_id"`
	Name       string         `gorm:"type:varchar(100);not null" json:"name"`
	Notes      *string        `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	ArchivedAt *time.Time     `json:"archived_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	Parent   *ProductCategory  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []ProductCategory `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

func (ProductCategory) TableName() string {
	return "product_category"
}
