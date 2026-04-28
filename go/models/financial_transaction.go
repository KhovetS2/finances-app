package models

import (
	"time"

	"gorm.io/gorm"
)

type FinancialTransaction struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID        uint           `gorm:"not null;index" json:"managed_person_id"`
	AccountID              uint           `gorm:"not null;index" json:"account_id"`
	CategoryID             *uint          `gorm:"index" json:"category_id"`
	TransactionType        string         `gorm:"type:varchar(30);not null" json:"transaction_type"`
	OriginType             string         `gorm:"type:varchar(30);not null" json:"origin_type"`
	Description            string         `gorm:"type:varchar(255);not null" json:"description"`
	Notes                  *string        `gorm:"type:text" json:"notes"`
	Amount                 float64        `gorm:"type:decimal(14,2);not null" json:"amount"`
	TransactionDate        string         `gorm:"type:date;not null" json:"transaction_date"`
	PostedDate             *string        `gorm:"type:date" json:"posted_date"`
	CompetenceYear         int            `gorm:"not null" json:"competence_year"`
	CompetenceMonth        int            `gorm:"not null" json:"competence_month"`
	Status                 string         `gorm:"type:varchar(20);not null" json:"status"`
	CurrencyCode           string         `gorm:"type:char(3);not null;default:'BRL'" json:"currency_code"`
	IsRecurringGenerated   bool           `gorm:"not null;default:false" json:"is_recurring_generated"`
	RecurringRuleID        *uint          `gorm:"index" json:"recurring_rule_id"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index" json:"-"`

	ManagedPerson ManagedPerson  `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	Account       Account        `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	Category      *Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	RecurringRule *RecurringRule  `gorm:"foreignKey:RecurringRuleID" json:"recurring_rule,omitempty"`
	Tags          []TransactionTag `gorm:"foreignKey:FinancialTransactionID" json:"tags,omitempty"`
}

func (FinancialTransaction) TableName() string {
	return "financial_transaction"
}

var TransactionTypes = []string{"income", "expense", "transfer", "invoice_payment", "adjustment"}
var OriginTypes = []string{"manual", "purchase_cash", "invoice_payment", "recurring", "adjustment", "import", "installment"}
var TransactionStatuses = []string{"pending", "confirmed", "canceled"}
