package models

import (
	"time"

	"gorm.io/gorm"
)

type Purchase struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID        uint           `gorm:"not null;index" json:"managed_person_id"`
	FinancialTransactionID uint           `gorm:"not null;uniqueIndex" json:"financial_transaction_id"`
	MerchantID             *uint          `gorm:"index" json:"merchant_id"`
	PurchaseDate           string         `gorm:"type:date;not null" json:"purchase_date"`
	TotalAmount            float64        `gorm:"type:decimal(14,2);not null" json:"total_amount"`
	DiscountAmount         float64        `gorm:"type:decimal(14,2);not null;default:0" json:"discount_amount"`
	ShippingAmount         float64        `gorm:"type:decimal(14,2);not null;default:0" json:"shipping_amount"`
	TaxAmount              float64        `gorm:"type:decimal(14,2);not null;default:0" json:"tax_amount"`
	InvoiceNotes           *string        `gorm:"type:text" json:"invoice_notes"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	ArchivedAt             *time.Time     `json:"archived_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson        ManagedPerson        `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	FinancialTransaction FinancialTransaction `gorm:"foreignKey:FinancialTransactionID" json:"financial_transaction,omitempty"`
	Merchant             *Merchant            `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Items                []PurchaseItem       `gorm:"foreignKey:PurchaseID" json:"items,omitempty"`
}

func (Purchase) TableName() string {
	return "purchase"
}

var PaymentMethodTypes = []string{"cash", "debit_card", "credit_card", "pix", "bank_transfer", "boleto", "other"}
