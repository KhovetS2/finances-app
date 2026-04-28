package models

import (
	"time"

	"gorm.io/gorm"
)

type Merchant struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"type:varchar(150);not null" json:"name"`
	MerchantType string         `gorm:"type:varchar(30);not null" json:"merchant_type"`
	Notes        *string        `gorm:"type:text" json:"notes"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	ArchivedAt   *time.Time     `json:"archived_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`
}

func (Merchant) TableName() string {
	return "merchant"
}

var MerchantTypes = []string{"pharmacy", "supermarket", "ecommerce", "restaurant", "transport", "utility", "healthcare", "other"}
