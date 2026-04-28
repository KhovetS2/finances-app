package models

import (
	"time"

	"gorm.io/gorm"
)

type CreditCardInvoice struct {
	ID                  uint           `gorm:"primaryKey" json:"id"`
	CreditCardID        uint           `gorm:"not null;index" json:"credit_card_id"`
	CompetenceYear      int            `gorm:"not null" json:"competence_year"`
	CompetenceMonth     int            `gorm:"not null" json:"competence_month"`
	ClosingDate         string         `gorm:"type:date;not null" json:"closing_date"`
	DueDate             string         `gorm:"type:date;not null" json:"due_date"`
	TotalAmount         float64        `gorm:"type:decimal(14,2);not null;default:0" json:"total_amount"`
	PaidAmount          float64        `gorm:"type:decimal(14,2);not null;default:0" json:"paid_amount"`
	RemainingAmount     float64        `gorm:"type:decimal(14,2);not null;default:0" json:"remaining_amount"`
	Status              string         `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`

	CreditCard CreditCard              `gorm:"foreignKey:CreditCardID" json:"credit_card,omitempty"`
	Items      []CreditCardInvoiceItem `gorm:"foreignKey:InvoiceID" json:"items,omitempty"`
}

func (CreditCardInvoice) TableName() string {
	return "credit_card_invoice"
}

type CreditCardInvoiceItem struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	InvoiceID         uint           `gorm:"not null;index" json:"invoice_id"`
	PurchaseID        *uint          `gorm:"index" json:"purchase_id"`
	InstallmentPlanID *uint          `gorm:"index" json:"installment_plan_id"`
	InstallmentNumber *int           `json:"installment_number"`
	Description       string         `gorm:"type:varchar(255);not null" json:"description"`
	Amount            float64        `gorm:"type:decimal(14,2);not null" json:"amount"`
	EntryType         string         `gorm:"type:varchar(30);not null" json:"entry_type"` // single_purchase, installment
	PurchaseDate      string         `gorm:"type:date;not null" json:"purchase_date"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`

	Invoice         CreditCardInvoice          `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	Purchase        *Purchase                  `gorm:"foreignKey:PurchaseID" json:"purchase,omitempty"`
	InstallmentPlan *CreditCardInstallmentPlan `gorm:"foreignKey:InstallmentPlanID" json:"installment_plan,omitempty"`
}

func (CreditCardInvoiceItem) TableName() string {
	return "credit_card_invoice_item"
}

var InvoiceStatuses = []string{"open", "closed", "paid", "partially_paid", "overdue"}
var InvoiceItemEntryTypes = []string{"single_purchase", "installment"}
