package services

import (
	"finances/models"

	"gorm.io/gorm"
)

type InvoiceService struct {
	DB *gorm.DB
}

func NewInvoiceService(db *gorm.DB) *InvoiceService {
	return &InvoiceService{DB: db}
}

func (s *InvoiceService) ListAll() ([]models.CreditCardInvoice, error) {
	var invoices []models.CreditCardInvoice
	err := s.DB.Preload("CreditCard").Order("competence_year DESC, competence_month DESC").Find(&invoices).Error
	return invoices, err
}

func (s *InvoiceService) GetByID(id uint) (*models.CreditCardInvoice, error) {
	var inv models.CreditCardInvoice
	err := s.DB.Preload("CreditCard").Preload("Items").First(&inv, id).Error
	return &inv, err
}

type PayInvoiceRequest struct {
	InvoiceID          uint
	FinancialAccountID uint
	Amount             float64
	PaymentDate        string
	ManagedPersonID    uint
}

func (s *InvoiceService) PayInvoice(req *PayInvoiceRequest) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var inv models.CreditCardInvoice
		if err := tx.Preload("CreditCard").First(&inv, req.InvoiceID).Error; err != nil {
			return err
		}

		if inv.RemainingAmount < req.Amount {
			// Actually paying more than remaining is sometimes allowed (credit), but let's just cap or error
			// Let's accept it but cap the status
		}

		var acc models.Account
		if err := tx.First(&acc, req.FinancialAccountID).Error; err != nil {
			return err
		}

		// 1. Create FinancialTransaction of type invoice_payment
		txn := &models.FinancialTransaction{
			ManagedPersonID: req.ManagedPersonID,
			AccountID:       req.FinancialAccountID,
			TransactionType: "invoice_payment",
			OriginType:      "invoice_payment",
			Description:     "Pagamento de Fatura do Cartão " + inv.CreditCard.Name,
			Amount:          req.Amount,
			TransactionDate: req.PaymentDate,
			CompetenceYear:  inv.CompetenceYear,
			CompetenceMonth: inv.CompetenceMonth,
			Status:          "confirmed",
			CurrencyCode:    "BRL",
		}

		if err := tx.Create(txn).Error; err != nil {
			return err
		}

		// 2. Reduce checking account balance
		acc.CurrentBalance -= req.Amount
		if err := tx.Save(&acc).Error; err != nil {
			return err
		}

		// 3. Liberate Credit limit
		var cc models.CreditCard
		if err := tx.First(&cc, inv.CreditCardID).Error; err != nil {
			return err
		}
		cc.LimitUsed -= req.Amount
		if cc.LimitUsed < 0 {
			cc.LimitUsed = 0 // prevent negative used credit just in case
		}
		if err := tx.Save(&cc).Error; err != nil {
			return err
		}

		// 4. Update Invoice
		inv.PaidAmount += req.Amount
		inv.RemainingAmount -= req.Amount
		if inv.RemainingAmount <= 0.01 { // float tolerance
			inv.RemainingAmount = 0
			inv.Status = "paid"
		} else {
			inv.Status = "partially_paid"
		}

		if err := tx.Save(&inv).Error; err != nil {
			return err
		}

		// 5. Build Invoice Payment history
		payment := &models.InvoicePayment{
			InvoiceID:              inv.ID,
			FinancialTransactionID: txn.ID,
			FinancialAccountID:     req.FinancialAccountID,
			PaidAmount:             req.Amount,
			PaymentDate:            req.PaymentDate,
		}

		if err := tx.Create(payment).Error; err != nil {
			return err
		}

		return nil
	})
}
