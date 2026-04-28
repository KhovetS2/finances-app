package models

import (
	"time"

	"gorm.io/gorm"
)

type PurchasePayment struct {
	ID                  uint           `gorm:"primaryKey" json:"id"`
	PurchaseID          uint           `gorm:"not null;uniqueIndex" json:"purchase_id"`
	PaymentMethodType   string         `gorm:"type:varchar(30);not null" json:"payment_method_type"`
	FinancialAccountID  *uint          `gorm:"index" json:"financial_account_id"`
	CreditCardID        *uint          `gorm:"index" json:"credit_card_id"`
	Amount              float64        `gorm:"type:decimal(14,2);not null" json:"amount"`
	InstallmentCount    int            `gorm:"not null;default:1" json:"installment_count"`
	IsInstallment       bool           `gorm:"not null;default:false" json:"is_installment"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`

	Purchase          Purchase    `gorm:"foreignKey:PurchaseID" json:"purchase,omitempty"`
	FinancialAccount  *Account    `gorm:"foreignKey:FinancialAccountID" json:"financial_account,omitempty"`
	CreditCard        *CreditCard `gorm:"foreignKey:CreditCardID" json:"credit_card,omitempty"`
}

func (PurchasePayment) TableName() string {
	return "purchase_payment"
}
