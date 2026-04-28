package models

import (
	"time"

	"gorm.io/gorm"
)

type RecurringRule struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID uint           `gorm:"not null;index" json:"managed_person_id"`
	AccountID       uint           `gorm:"not null" json:"account_id"`
	CategoryID      *uint          `json:"category_id"`
	Description     string         `gorm:"type:varchar(255);not null" json:"description"`
	Amount          float64        `gorm:"type:decimal(14,2);not null" json:"amount"`
	TransactionType string         `gorm:"type:varchar(20);not null" json:"transaction_type"`
	FrequencyType   string         `gorm:"type:varchar(20);not null" json:"frequency_type"`
	IntervalValue   int            `gorm:"not null;default:1" json:"interval_value"`
	StartDate       string         `gorm:"type:date;not null" json:"start_date"`
	EndDate         *string        `gorm:"type:date" json:"end_date"`
	IsActive        bool           `gorm:"not null;default:true" json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	ArchivedAt      *time.Time     `json:"archived_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson ManagedPerson `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	Account       Account       `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	Category      *Category     `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (RecurringRule) TableName() string {
	return "recurring_rule"
}

var RecurringTransactionTypes = []string{"income", "expense"}
var FrequencyTypes = []string{"daily", "weekly", "monthly", "yearly"}
