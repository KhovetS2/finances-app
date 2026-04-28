package models

import "time"

type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(50);not null;uniqueIndex" json:"name"`
	Color     *string   `gorm:"type:varchar(20)" json:"color"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Tag) TableName() string {
	return "tag"
}

type TransactionTag struct {
	FinancialTransactionID uint      `gorm:"primaryKey" json:"financial_transaction_id"`
	TagID                  uint      `gorm:"primaryKey" json:"tag_id"`
	CreatedAt              time.Time `json:"created_at"`

	Tag Tag `gorm:"foreignKey:TagID" json:"tag,omitempty"`
}

func (TransactionTag) TableName() string {
	return "transaction_tag"
}
