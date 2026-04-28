package models

type UnitGroup struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Code       string `gorm:"type:varchar(30);not null;uniqueIndex" json:"code"`
	Name       string `gorm:"type:varchar(50);not null" json:"name"`
	BaseSymbol string `gorm:"type:varchar(20);not null" json:"base_symbol"`

	Units []Unit `gorm:"foreignKey:UnitGroupID" json:"units,omitempty"`
}

func (UnitGroup) TableName() string {
	return "unit_group"
}

type Unit struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	UnitGroupID  uint    `gorm:"not null;index" json:"unit_group_id"`
	Code         string  `gorm:"type:varchar(30);not null;uniqueIndex" json:"code"`
	Name         string  `gorm:"type:varchar(50);not null" json:"name"`
	Symbol       string  `gorm:"type:varchar(20);not null" json:"symbol"`
	ToBaseFactor float64 `gorm:"type:decimal(20,8);not null" json:"to_base_factor"`
	IsBaseUnit   bool    `gorm:"not null;default:false" json:"is_base_unit"`
	DecimalScale int     `gorm:"type:smallint;not null;default:2" json:"decimal_scale"`

	UnitGroup UnitGroup `gorm:"foreignKey:UnitGroupID" json:"unit_group,omitempty"`
}

func (Unit) TableName() string {
	return "unit"
}
