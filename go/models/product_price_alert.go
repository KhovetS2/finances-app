package models

import (
	"time"

	"gorm.io/gorm"
)

type ProductPriceAlertConfig struct {
	ID                          uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID             uint           `gorm:"not null;index" json:"managed_person_id"`
	ProductID                   uint           `gorm:"not null;index" json:"product_id"`
	TargetPricePerReferenceUnit float64        `gorm:"type:decimal(20,8);not null" json:"target_price_per_reference_unit"`
	ComparisonMode              string         `gorm:"type:varchar(30);not null" json:"comparison_mode"`
	IsActive                    bool           `gorm:"not null;default:true" json:"is_active"`
	Notes                       *string        `gorm:"type:text" json:"notes"`
	CreatedAt                   time.Time      `json:"created_at"`
	UpdatedAt                   time.Time      `json:"updated_at"`
	ArchivedAt                  *time.Time     `json:"archived_at"`
	DeletedAt                   gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson ManagedPerson `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	Product       Product       `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (ProductPriceAlertConfig) TableName() string {
	return "product_price_alert_config"
}

var ComparisonModes = []string{"below_target", "below_avg_last_3", "below_avg_last_6", "below_min_last_6"}
