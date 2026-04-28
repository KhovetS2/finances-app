package models

import (
	"time"

	"gorm.io/gorm"
)

type CreditCard struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ManagedPersonID uint           `gorm:"not null;index" json:"managed_person_id"`
	AccountID       *uint          `gorm:"index" json:"account_id"` // Optional link to base checking account
	Name            string         `gorm:"type:varchar(150);not null" json:"name"`
	LimitTotal      float64        `gorm:"type:decimal(14,2);not null;default:0" json:"limit_total"`
	LimitUsed       float64        `gorm:"type:decimal(14,2);not null;default:0" json:"limit_used"`
	ClosingDay      int            `gorm:"type:smallint;not null;default:20" json:"closing_day"`
	DueDay          int            `gorm:"type:smallint;not null;default:25" json:"due_day"`
	IsActive        bool           `gorm:"not null;default:true" json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	ArchivedAt      *time.Time     `json:"archived_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	ManagedPerson ManagedPerson `gorm:"foreignKey:ManagedPersonID" json:"managed_person,omitempty"`
	Account       *Account      `gorm:"foreignKey:AccountID" json:"account,omitempty"`
}

func (CreditCard) TableName() string {
	return "credit_card"
}
