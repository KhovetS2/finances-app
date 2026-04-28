package models

import (
	"time"

	"gorm.io/gorm"
)

type ManagedPerson struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Name       string         `gorm:"type:varchar(150);not null" json:"name"`
	EntityType string         `gorm:"type:varchar(30);not null" json:"entity_type"`
	BirthDate  *string        `gorm:"type:date" json:"birth_date"`
	Notes      *string        `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	ArchivedAt *time.Time     `json:"archived_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;column:archived_at" json:"-"`

	Accounts []Account `gorm:"foreignKey:ManagedPersonID" json:"accounts,omitempty"`
}

func (ManagedPerson) TableName() string {
	return "managed_person"
}

var ManagedPersonEntityTypes = []string{"person", "household", "shared_account", "dependent", "other"}
