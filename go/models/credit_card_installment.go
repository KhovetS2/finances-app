package models

import (
	"time"

	"gorm.io/gorm"
)

type CreditCardInstallmentPlan struct {
	ID                            uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID               uint           `gorm:"not null;index" json:"managed_person_id"`
	CreditCardID                  uint           `gorm:"not null" json:"credit_card_id"`
	PurchaseFinancialTransactionID uint          `gorm:"not null;uniqueIndex" json:"purchase_financial_transaction_id"`
	TotalAmount                   float64        `gorm:"type:decimal(14,2);not null" json:"total_amount"`
	InstallmentCount              int            `gorm:"not null" json:"installment_count"`
	FirstInvoiceYear              int            `gorm:"not null;default:2025" json:"first_invoice_year"`
	FirstInvoiceMonth             int            `gorm:"not null;default:1" json:"first_invoice_month"`
	CreatedAt                     time.Time      `json:"created_at"`
	UpdatedAt                     time.Time      `json:"updated_at"`
	ArchivedAt                    *time.Time     `json:"archived_at"`
	DeletedAt                     gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson               ManagedPerson        `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	CreditCard                  CreditCard           `gorm:"foreignKey:CreditCardID" json:"credit_card,omitempty"`
	PurchaseFinancialTransaction FinancialTransaction `gorm:"foreignKey:PurchaseFinancialTransactionID" json:"purchase_financial_transaction,omitempty"`
	Installments                []CreditCardInstallment `gorm:"foreignKey:InstallmentPlanID" json:"installments,omitempty"`
}

func (CreditCardInstallmentPlan) TableName() string {
	return "credit_card_installment_plan"
}

type CreditCardInstallment struct {
	ID                     uint      `gorm:"primaryKey" json:"id"`
	InstallmentPlanID      uint      `gorm:"not null;index" json:"installment_plan_id"`
	FinancialTransactionID *uint     `gorm:"uniqueIndex" json:"financial_transaction_id"`
	InstallmentNumber      int       `gorm:"not null" json:"installment_number"`
	Amount                 float64   `gorm:"type:decimal(14,2);not null" json:"amount"`
	InvoiceID              *uint     `gorm:"index" json:"invoice_id"`
	CompetenceYear         int       `gorm:"not null" json:"competence_year"`
	CompetenceMonth        int       `gorm:"not null" json:"competence_month"`
	Status                 string    `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`

	InstallmentPlan      CreditCardInstallmentPlan `gorm:"foreignKey:InstallmentPlanID" json:"installment_plan,omitempty"`
	FinancialTransaction *FinancialTransaction      `gorm:"foreignKey:FinancialTransactionID" json:"financial_transaction,omitempty"`
}

func (CreditCardInstallment) TableName() string {
	return "credit_card_installment"
}

var InstallmentStatuses = []string{"pending", "invoiced", "paid", "canceled"}
