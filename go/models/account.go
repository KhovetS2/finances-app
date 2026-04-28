package models

import (
	"time"

	"gorm.io/gorm"
)

type Account struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID      uint           `gorm:"not null;index" json:"managed_person_id"`
	Name                 string         `gorm:"type:varchar(150);not null" json:"name"`
	AccountType          string         `gorm:"type:varchar(30);not null" json:"account_type"`
	InstitutionName      *string        `gorm:"type:varchar(150)" json:"institution_name"`
	CurrentBalance       float64        `gorm:"type:decimal(14,2);not null;default:0" json:"current_balance"`
	CurrencyCode         string         `gorm:"type:char(3);not null;default:'BRL'" json:"currency_code"`
	IsActive             bool           `gorm:"not null;default:true" json:"is_active"`
	Notes                *string        `gorm:"type:text" json:"notes"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	ArchivedAt           *time.Time     `json:"archived_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson ManagedPerson `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
}

func (Account) TableName() string {
	return "account"
}

var AccountTypes = []string{"checking", "savings", "cash", "investment", "wallet", "other"}
