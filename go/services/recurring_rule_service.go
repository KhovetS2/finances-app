package services

import (
	"fmt"
	"finances/models"

	"gorm.io/gorm"
)

type RecurringRuleService struct {
	DB *gorm.DB
}

func NewRecurringRuleService(db *gorm.DB) *RecurringRuleService {
	return &RecurringRuleService{DB: db}
}

func (s *RecurringRuleService) List() ([]models.RecurringRule, error) {
	var items []models.RecurringRule
	err := s.DB.Preload("ManagedPerson").Preload("Account").Preload("Category").
		Order("description ASC").Find(&items).Error
	return items, err
}

func (s *RecurringRuleService) GetByID(id uint) (*models.RecurringRule, error) {
	var item models.RecurringRule
	err := s.DB.Preload("ManagedPerson").Preload("Account").Preload("Category").
		First(&item, id).Error
	return &item, err
}

func (s *RecurringRuleService) Create(item *models.RecurringRule) error {
	return s.DB.Create(item).Error
}

func (s *RecurringRuleService) Update(item *models.RecurringRule) error {
	return s.DB.Save(item).Error
}

func (s *RecurringRuleService) Delete(id uint) error {
	return s.DB.Delete(&models.RecurringRule{}, id).Error
}

func (s *RecurringRuleService) Process(year, month int) error {
	var rules []models.RecurringRule
	if err := s.DB.Where("is_active = ?", true).Find(&rules).Error; err != nil {
		return err
	}

	for _, rule := range rules {
		// Idempotency check
		var existingCount int64
		s.DB.Model(&models.FinancialTransaction{}).
			Where("recurring_rule_id = ? AND competence_year = ? AND competence_month = ?", rule.ID, year, month).
			Count(&existingCount)

		if existingCount > 0 {
			continue // Already processed for this month
		}

		txnDate := fmt.Sprintf("%04d-%02d-01", year, month)

		txn := &models.FinancialTransaction{
			ManagedPersonID:      rule.ManagedPersonID,
			AccountID:            rule.AccountID,
			CategoryID:           rule.CategoryID,
			TransactionType:      rule.TransactionType,
			OriginType:           "recurring",
			Description:          rule.Description,
			Amount:               rule.Amount,
			TransactionDate:      txnDate,
			CompetenceYear:       year,
			CompetenceMonth:      month,
			Status:               "pending",
			CurrencyCode:         "BRL",
			IsRecurringGenerated: true,
			RecurringRuleID:      &rule.ID,
		}

		s.DB.Create(txn)
	}

	return nil
}
