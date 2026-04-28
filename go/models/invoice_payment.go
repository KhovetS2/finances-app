package models

import (
	"time"
)

type InvoicePayment struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	InvoiceID              uint           `gorm:"not null;index" json:"invoice_id"`
	FinancialTransactionID uint           `gorm:"not null;uniqueIndex" json:"financial_transaction_id"`
	FinancialAccountID     uint           `gorm:"not null;index" json:"financial_account_id"`
	PaidAmount             float64        `gorm:"type:decimal(14,2);not null" json:"paid_amount"`
	PaymentDate            string         `gorm:"type:date;not null" json:"payment_date"`
	Notes                  *string        `gorm:"type:text" json:"notes"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`

	Invoice              CreditCardInvoice    `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	FinancialTransaction FinancialTransaction `gorm:"foreignKey:FinancialTransactionID" json:"financial_transaction,omitempty"`
	FinancialAccount     Account              `gorm:"foreignKey:FinancialAccountID" json:"financial_account,omitempty"`
}

func (InvoicePayment) TableName() string {
	return "invoice_payment"
}
