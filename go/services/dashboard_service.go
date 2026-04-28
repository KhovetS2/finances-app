package services

import (
	"finances/models"
	"time"

	"gorm.io/gorm"
)

type DashboardData struct {
	TotalIncome     float64
	TotalExpense    float64
	Balance         float64
	CreditUsed      float64
	CreditAvailable float64
	MonthLabel      string
	RecentTxns      []RecentTransaction
}

type RecentTransaction struct {
	ID              uint
	Description     string
	TransactionType string
	Amount          float64
	TransactionDate string
	CategoryName    string
	AccountName     string
}

type DashboardService struct {
	DB *gorm.DB
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{DB: db}
}

func (s *DashboardService) GetDashboardData(personID *uint) (*DashboardData, error) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	months := []string{
		"", "Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
		"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro",
	}

	data := &DashboardData{
		MonthLabel: months[month] + " " + time.Now().Format("2006"),
	}

	// Income this month
	incomeQuery := s.DB.Table("financial_transaction").
		Where("transaction_type = ?", "income").
		Where("status != ?", "canceled").
		Where("competence_year = ? AND competence_month = ?", year, month).
		Where("deleted_at IS NULL")
	if personID != nil {
		incomeQuery = incomeQuery.Where("managed_person_id = ?", *personID)
	}
	incomeQuery.Select("COALESCE(SUM(amount), 0)").Scan(&data.TotalIncome)

	// Expense this month
	expenseQuery := s.DB.Table("financial_transaction").
		Where("transaction_type = ?", "expense").
		Where("status != ?", "canceled").
		Where("competence_year = ? AND competence_month = ?", year, month).
		Where("deleted_at IS NULL")
	if personID != nil {
		expenseQuery = expenseQuery.Where("managed_person_id = ?", *personID)
	}
	expenseQuery.Select("COALESCE(SUM(amount), 0)").Scan(&data.TotalExpense)

	// Calculate Balances directly from Accounts
	var accs []models.Account
	accQuery := s.DB
	if personID != nil {
		accQuery = accQuery.Where("managed_person_id = ?", *personID)
	}
	accQuery.Find(&accs)

	for _, a := range accs {
		data.Balance += a.CurrentBalance
	}

	// Calculate Credit directly from CreditCard
	var cards []models.CreditCard
	cardQuery := s.DB
	if personID != nil {
		cardQuery = cardQuery.Where("managed_person_id = ?", *personID)
	}
	cardQuery.Find(&cards)

	for _, c := range cards {
		data.CreditUsed += c.LimitUsed
		avail := c.LimitTotal - c.LimitUsed
		if avail < 0 { avail = 0 }
		data.CreditAvailable += avail
	}

	// Recent transactions (last 5)
	recentQuery := s.DB.Table("financial_transaction AS ft").
		Select(`ft.id, ft.description, ft.transaction_type, ft.amount, ft.transaction_date,
				COALESCE(c.name, '') AS category_name,
				COALESCE(a.name, '') AS account_name`).
		Joins("LEFT JOIN category c ON ft.category_id = c.id").
		Joins("LEFT JOIN account a ON ft.account_id = a.id").
		Where("ft.deleted_at IS NULL").
		Order("ft.transaction_date DESC, ft.id DESC").
		Limit(5)
	if personID != nil {
		recentQuery = recentQuery.Where("ft.managed_person_id = ?", *personID)
	}

	rows, err := recentQuery.Rows()
	if err != nil {
		return data, err
	}
	defer rows.Close()

	for rows.Next() {
		var t RecentTransaction
		rows.Scan(&t.ID, &t.Description, &t.TransactionType, &t.Amount, &t.TransactionDate, &t.CategoryName, &t.AccountName)
		data.RecentTxns = append(data.RecentTxns, t)
	}

	return data, nil
}
