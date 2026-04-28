package models

import "time"

type PurchaseItem struct {
	ID                      uint    `gorm:"primaryKey" json:"id"`
	PurchaseID              uint    `gorm:"not null;index" json:"purchase_id"`
	ProductID               uint    `gorm:"not null;index" json:"product_id"`
	PurchasedUnitID         uint    `gorm:"not null" json:"purchased_unit_id"`
	ReferenceUnitID         uint    `gorm:"not null" json:"reference_unit_id"`
	DescriptionSnapshot     string  `gorm:"type:varchar(255);not null" json:"description_snapshot"`
	BrandSnapshot           *string `gorm:"type:varchar(100)" json:"brand_snapshot"`
	Quantity                float64 `gorm:"type:decimal(20,8);not null" json:"quantity"`
	QuantityInReferenceUnit float64 `gorm:"type:decimal(20,8);not null" json:"quantity_in_reference_unit"`
	UnitPrice               float64 `gorm:"type:decimal(14,4);not null" json:"unit_price"`
	TotalPrice              float64 `gorm:"type:decimal(14,2);not null" json:"total_price"`
	DiscountAmount          float64 `gorm:"type:decimal(14,2);not null;default:0" json:"discount_amount"`
	PricePerReferenceUnit   float64 `gorm:"type:decimal(20,8);not null" json:"price_per_reference_unit"`
	Notes                   *string `gorm:"type:text" json:"notes"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`

	Purchase      Purchase `gorm:"foreignKey:PurchaseID" json:"purchase,omitempty"`
	Product       Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	PurchasedUnit Unit     `gorm:"foreignKey:PurchasedUnitID" json:"purchased_unit,omitempty"`
	ReferenceUnit Unit     `gorm:"foreignKey:ReferenceUnitID" json:"reference_unit,omitempty"`
}

func (PurchaseItem) TableName() string {
	return "purchase_item"
}
