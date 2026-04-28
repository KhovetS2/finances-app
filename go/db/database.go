package db

import (
	"log"

	"finances/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(dbPath string) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Enable WAL mode for better concurrent performance
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA foreign_keys=ON")

	err = db.AutoMigrate(
		&models.ManagedPerson{},
		&models.Account{},
		&models.CreditCard{},
		&models.Category{},
		&models.Merchant{},
		&models.Tag{},
		&models.TransactionTag{},
		&models.UnitGroup{},
		&models.Unit{},
		&models.ProductCategory{},
		&models.Product{},
		&models.RecurringRule{},
		&models.FinancialTransaction{},
		&models.Purchase{},
		&models.PurchaseItem{},
		&models.PurchasePayment{},
		&models.CreditCardInstallmentPlan{},
		&models.CreditCardInstallment{},
		&models.CreditCardInvoice{},
		&models.CreditCardInvoiceItem{},
		&models.InvoicePayment{},
		&models.ProductPriceAlertConfig{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	SeedUnits(db)

	return db
}

func SeedUnits(db *gorm.DB) {
	var count int64
	db.Model(&models.UnitGroup{}).Count(&count)
	if count > 0 {
		return
	}

	log.Println("Seeding unit groups and units...")

	groups := []models.UnitGroup{
		{Code: "count", Name: "Count", BaseSymbol: "unit"},
		{Code: "weight", Name: "Weight", BaseSymbol: "g"},
		{Code: "volume", Name: "Volume", BaseSymbol: "ml"},
	}
	for i := range groups {
		db.Create(&groups[i])
	}

	type unitSeed struct {
		GroupCode    string
		Code         string
		Name         string
		Symbol       string
		ToBaseFactor float64
		IsBaseUnit   bool
		DecimalScale int
	}

	seeds := []unitSeed{
		{"count", "unit", "Unit", "un", 1, true, 0},
		{"count", "box", "Box", "box", 1, false, 0},
		{"count", "tablet", "Tablet", "tab", 1, false, 0},
		{"weight", "g", "Gram", "g", 1, true, 3},
		{"weight", "kg", "Kilogram", "kg", 1000, false, 3},
		{"weight", "mg", "Milligram", "mg", 0.001, false, 3},
		{"volume", "ml", "Milliliter", "ml", 1, true, 3},
		{"volume", "l", "Liter", "L", 1000, false, 3},
	}

	for _, s := range seeds {
		var group models.UnitGroup
		db.Where("code = ?", s.GroupCode).First(&group)
		unit := models.Unit{
			UnitGroupID:  group.ID,
			Code:         s.Code,
			Name:         s.Name,
			Symbol:       s.Symbol,
			ToBaseFactor: s.ToBaseFactor,
			IsBaseUnit:   s.IsBaseUnit,
			DecimalScale: s.DecimalScale,
		}
		db.Create(&unit)
	}

	log.Println("Seed completed.")
}
