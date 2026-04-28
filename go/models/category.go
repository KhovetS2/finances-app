package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ParentID   *uint          `gorm:"index" json:"parent_id"`
	Name       string         `gorm:"type:varchar(100);not null" json:"name"`
	Kind       string         `gorm:"type:varchar(20);not null" json:"kind"`
	Color      *string        `gorm:"type:varchar(20)" json:"color"`
	Icon       *string        `gorm:"type:varchar(50)" json:"icon"`
	IsActive   bool           `gorm:"not null;default:true" json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	ArchivedAt *time.Time     `json:"archived_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	Parent   *Category  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

func (Category) TableName() string {
	return "category"
}

var CategoryKinds = []string{"income", "expense", "transfer"}
