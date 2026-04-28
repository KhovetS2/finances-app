package services

import (
	"errors"
	"finances/models"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type UnifiedService struct {
	DB *gorm.DB
}

func NewUnifiedService(db *gorm.DB) *UnifiedService {
	return &UnifiedService{DB: db}
}

type PurchaseItemPayload struct {
	ProductID uint    `json:"product_id"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type UnifiedRequest struct {
	ManagedPersonID     uint
	AccountID           *uint // for non-creditcard
	CreditCardAccountID *uint // for credit card
	TransactionType     string
	OriginType          string // "manual", "purchase_cash", etc
	Description         string
	Amount              float64
	Date                string
	CompetenceYear      int
	CompetenceMonth     int
	Status              string
	CategoryID          *uint
	Notes               *string
	MerchantID          *uint
	PayMethod           string // "pix", "credit_card", etc
	InstallmentCount    int
	FirstInvoiceYear    int
	FirstInvoiceMonth   int
	PurchaseItems       []PurchaseItemPayload
}

func (s *UnifiedService) Create(req *UnifiedRequest) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		isPurchase := req.TransactionType == "purchase"
		isCreditCard := req.PayMethod == "credit_card"

		txnType := req.TransactionType
		if isPurchase && isCreditCard {
			txnType = "purchase_credit"
		}

		txn := &models.FinancialTransaction{
			ManagedPersonID: req.ManagedPersonID,
			TransactionType: txnType,
			OriginType:      req.OriginType,
			Description:     req.Description,
			Amount:          req.Amount,
			TransactionDate: req.Date,
			CompetenceYear:  req.CompetenceYear,
			CompetenceMonth: req.CompetenceMonth,
			Status:          req.Status,
			CurrencyCode:    "BRL",
			CategoryID:      req.CategoryID,
			Notes:           req.Notes,
		}

		if req.AccountID != nil && !isCreditCard {
			txn.AccountID = *req.AccountID
		} else if req.CreditCardAccountID != nil {
			txn.AccountID = *req.CreditCardAccountID
		} else {
			return errors.New("must specify account or credit card container")
		}

		if err := tx.Create(txn).Error; err != nil {
			return err
		}

		if !isCreditCard && (txnType == "expense" || txnType == "income" || txnType == "transfer" || txnType == "purchase") && req.Status == "confirmed" {
			var acc models.Account
			if err := tx.First(&acc, txn.AccountID).Error; err != nil { return err }
			if txnType == "income" { acc.CurrentBalance += txn.Amount } else { acc.CurrentBalance -= txn.Amount }
			if err := tx.Save(&acc).Error; err != nil { return err }
		}

		if isPurchase {
			purchase := &models.Purchase{
				ManagedPersonID:        req.ManagedPersonID,
				FinancialTransactionID: txn.ID,
				MerchantID:             req.MerchantID,
				PurchaseDate:           req.Date,
				TotalAmount:            req.Amount,
			}
			if err := tx.Create(purchase).Error; err != nil { return err }

			payment := &models.PurchasePayment{
				PurchaseID:        purchase.ID,
				PaymentMethodType: req.PayMethod,
				Amount:            req.Amount,
				InstallmentCount:  req.InstallmentCount,
				IsInstallment:     req.InstallmentCount > 1,
			}
			if isCreditCard {
				payment.CreditCardID = req.CreditCardAccountID
			} else {
				payment.FinancialAccountID = req.AccountID
			}
			if err := tx.Create(payment).Error; err != nil { return err }

			// Insert Purchase Items if present
			if len(req.PurchaseItems) > 0 {
				for _, pItemReq := range req.PurchaseItems {
					var prod models.Product
					if err := tx.First(&prod, pItemReq.ProductID).Error; err != nil { return err }
					
					pUnitID := uint(0)
					if prod.DefaultUnitID != nil { pUnitID = *prod.DefaultUnitID }
					rUnitID := uint(0)
					if prod.ReferenceUnitID != nil { rUnitID = *prod.ReferenceUnitID } else { rUnitID = pUnitID }

					qtyRef := pItemReq.Quantity
					if prod.PackageSizeInReferenceUnit != nil {
						qtyRef = pItemReq.Quantity * (*prod.PackageSizeInReferenceUnit)
					}

					priceRef := float64(0)
					if qtyRef > 0 {
						priceRef = (pItemReq.UnitPrice * pItemReq.Quantity) / qtyRef
					}

					pItem := models.PurchaseItem{
						PurchaseID:              purchase.ID,
						ProductID:               pItemReq.ProductID,
						PurchasedUnitID:         pUnitID,
						ReferenceUnitID:         rUnitID,
						DescriptionSnapshot:     prod.Name,
						BrandSnapshot:           prod.Brand,
						Quantity:                pItemReq.Quantity,
						QuantityInReferenceUnit: qtyRef,
						UnitPrice:               pItemReq.UnitPrice,
						TotalPrice:              pItemReq.UnitPrice * pItemReq.Quantity,
						PricePerReferenceUnit:   priceRef,
					}
					if err := tx.Create(&pItem).Error; err != nil { return err }
				}
			}


			if isCreditCard {
				var cc models.CreditCard
				if err := tx.First(&cc, *req.CreditCardAccountID).Error; err != nil { return err }
				cc.LimitUsed += req.Amount
				if err := tx.Save(&cc).Error; err != nil { return err }

				if err := s.distributeCreditPurchase(tx, req, txn.ID, purchase.ID, cc); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *UnifiedService) UpdateTransaction(txID uint, req *UnifiedRequest) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var txn models.FinancialTransaction
		if err := tx.First(&txn, txID).Error; err != nil { return err }

		// Revert Phase
		if err := s.RevertCreditCardTransactionEffects(txID, tx); err != nil { return err }
		if err := s.RevertAccountTransactionEffects(&txn, tx); err != nil { return err }

		isPurchase := req.TransactionType == "purchase"
		isCreditCard := req.PayMethod == "credit_card"

		txnType := req.TransactionType
		if isPurchase && isCreditCard { txnType = "purchase_credit" }

		// Update base txn
		txn.ManagedPersonID = req.ManagedPersonID
		txn.TransactionType = txnType
		txn.OriginType = req.OriginType
		txn.Description = req.Description
		txn.Amount = req.Amount
		txn.TransactionDate = req.Date
		txn.CompetenceYear = req.CompetenceYear
		txn.CompetenceMonth = req.CompetenceMonth
		txn.Status = req.Status
		txn.CategoryID = req.CategoryID
		txn.Notes = req.Notes

		if req.AccountID != nil && !isCreditCard { txn.AccountID = *req.AccountID } else if req.CreditCardAccountID != nil { txn.AccountID = *req.CreditCardAccountID }

		if err := tx.Save(&txn).Error; err != nil { return err }

		if !isCreditCard && (txnType == "expense" || txnType == "income" || txnType == "transfer" || txnType == "purchase") && req.Status == "confirmed" {
			var acc models.Account
			if err := tx.First(&acc, txn.AccountID).Error; err != nil { return err }
			if txnType == "income" { acc.CurrentBalance += txn.Amount } else { acc.CurrentBalance -= txn.Amount }
			if err := tx.Save(&acc).Error; err != nil { return err }
		}

		if isPurchase {
			var purchase models.Purchase
			if err := tx.Where("financial_transaction_id = ?", txID).First(&purchase).Error; err != nil { return err }
			
			purchase.ManagedPersonID = req.ManagedPersonID
			purchase.MerchantID = req.MerchantID
			purchase.PurchaseDate = req.Date
			purchase.TotalAmount = req.Amount
			if err := tx.Save(&purchase).Error; err != nil { return err }

			var payment models.PurchasePayment
			if err := tx.Where("purchase_id = ?", purchase.ID).First(&payment).Error; err != nil { return err }
			
			payment.PaymentMethodType = req.PayMethod
			payment.Amount = req.Amount
			payment.InstallmentCount = req.InstallmentCount
			payment.IsInstallment = req.InstallmentCount > 1
			if isCreditCard { payment.CreditCardID = req.CreditCardAccountID; payment.FinancialAccountID = nil } else { payment.FinancialAccountID = req.AccountID; payment.CreditCardID = nil }
			if err := tx.Save(&payment).Error; err != nil { return err }

			// Delete old items and insert new ones
			if err := tx.Where("purchase_id = ?", purchase.ID).Delete(&models.PurchaseItem{}).Error; err != nil { return err }
			if len(req.PurchaseItems) > 0 {
				for _, pItemReq := range req.PurchaseItems {
					var prod models.Product
					if err := tx.First(&prod, pItemReq.ProductID).Error; err != nil { return err }
					
					pUnitID := uint(0)
					if prod.DefaultUnitID != nil { pUnitID = *prod.DefaultUnitID }
					rUnitID := uint(0)
					if prod.ReferenceUnitID != nil { rUnitID = *prod.ReferenceUnitID } else { rUnitID = pUnitID }

					qtyRef := pItemReq.Quantity
					if prod.PackageSizeInReferenceUnit != nil {
						qtyRef = pItemReq.Quantity * (*prod.PackageSizeInReferenceUnit)
					}

					priceRef := float64(0)
					if qtyRef > 0 {
						priceRef = (pItemReq.UnitPrice * pItemReq.Quantity) / qtyRef
					}

					pItem := models.PurchaseItem{
						PurchaseID:              purchase.ID,
						ProductID:               pItemReq.ProductID,
						PurchasedUnitID:         pUnitID,
						ReferenceUnitID:         rUnitID,
						DescriptionSnapshot:     prod.Name,
						BrandSnapshot:           prod.Brand,
						Quantity:                pItemReq.Quantity,
						QuantityInReferenceUnit: qtyRef,
						UnitPrice:               pItemReq.UnitPrice,
						TotalPrice:              pItemReq.UnitPrice * pItemReq.Quantity,
						PricePerReferenceUnit:   priceRef,
					}
					if err := tx.Create(&pItem).Error; err != nil { return err }
				}
			}

			if isCreditCard {
				var cc models.CreditCard
				if err := tx.First(&cc, *req.CreditCardAccountID).Error; err != nil { return err }
				cc.LimitUsed += req.Amount
				if err := tx.Save(&cc).Error; err != nil { return err }

				if err := s.distributeCreditPurchase(tx, req, txn.ID, purchase.ID, cc); err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (s *UnifiedService) RevertCreditCardTransactionEffects(txID uint, tx *gorm.DB) error {
	var purchase models.Purchase
	if err := tx.Where("financial_transaction_id = ?", txID).First(&purchase).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) { return nil }
		return err
	}
	var payment models.PurchasePayment
	if err := tx.Where("purchase_id = ?", purchase.ID).First(&payment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) { return nil }
		return err
	}
	
	if payment.PaymentMethodType != "credit_card" { return nil }

	var cc models.CreditCard
	if err := tx.First(&cc, payment.CreditCardID).Error; err == nil {
		cc.LimitUsed -= payment.Amount
		if cc.LimitUsed < 0 { cc.LimitUsed = 0 }
		tx.Save(&cc)
	}

	var items []models.CreditCardInvoiceItem
	tx.Where("purchase_id = ?", purchase.ID).Find(&items)
	for _, it := range items {
		var inv models.CreditCardInvoice
		if err := tx.First(&inv, it.InvoiceID).Error; err == nil {
			inv.TotalAmount -= it.Amount
			inv.RemainingAmount -= it.Amount
			if inv.RemainingAmount < 0 { inv.RemainingAmount = 0 }
			if inv.TotalAmount < 0 { inv.TotalAmount = 0 }
			tx.Save(&inv)
		}
		tx.Delete(&it)
	}

	var plan models.CreditCardInstallmentPlan
	if err := tx.Where("purchase_financial_transaction_id = ?", txID).First(&plan).Error; err == nil {
		tx.Where("installment_plan_id = ?", plan.ID).Delete(&models.CreditCardInstallment{})
		tx.Delete(&plan)
	}

	return nil
}

func (s *UnifiedService) RevertAccountTransactionEffects(txn *models.FinancialTransaction, tx *gorm.DB) error {
	if txn.Status == "confirmed" && (txn.TransactionType == "expense" || txn.TransactionType == "income" || txn.TransactionType == "transfer" || txn.TransactionType == "purchase") {
		var acc models.Account
		if err := tx.First(&acc, txn.AccountID).Error; err == nil {
			if txn.TransactionType == "income" {
				acc.CurrentBalance -= txn.Amount
			} else {
				acc.CurrentBalance += txn.Amount
			}
			tx.Save(&acc)
		}
	}
	return nil
}

func (s *UnifiedService) DeleteTransaction(txID uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var txn models.FinancialTransaction
		if err := tx.First(&txn, txID).Error; err != nil { return err }

		// Revert side-effects
		if err := s.RevertCreditCardTransactionEffects(txID, tx); err != nil { return err }
		if err := s.RevertAccountTransactionEffects(&txn, tx); err != nil { return err }

		// Search for a connected purchase and purge it
		var purchase models.Purchase
		if err := tx.Where("financial_transaction_id = ?", txID).First(&purchase).Error; err == nil {
			tx.Where("purchase_id = ?", purchase.ID).Delete(&models.PurchasePayment{})
			tx.Delete(&purchase)
		}

		// Delete base transaction
		return tx.Delete(&txn).Error
	})
}

func (s *UnifiedService) distributeCreditPurchase(tx *gorm.DB, req *UnifiedRequest, txnID uint, purchaseID uint, cc models.CreditCard) error {
	now := time.Now()
	if req.InstallmentCount > 1 {
		plan := &models.CreditCardInstallmentPlan{
			ManagedPersonID:                req.ManagedPersonID,
			CreditCardID:                   *req.CreditCardAccountID,
			PurchaseFinancialTransactionID: txnID,
			TotalAmount:                    req.Amount,
			InstallmentCount:               req.InstallmentCount,
			FirstInvoiceYear:               req.FirstInvoiceYear,
			FirstInvoiceMonth:              req.FirstInvoiceMonth,
		}
		if err := tx.Create(plan).Error; err != nil { return err }

		installmentAmt := req.Amount / float64(req.InstallmentCount)
		currYear := req.FirstInvoiceYear
		currMonth := req.FirstInvoiceMonth

		for i := 1; i <= req.InstallmentCount; i++ {
			var inv models.CreditCardInvoice
			err := tx.Where("credit_card_id = ? AND competence_year = ? AND competence_month = ?", *req.CreditCardAccountID, currYear, currMonth).First(&inv).Error
			if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
				closeDate := fmt.Sprintf("%04d-%02d-%02d", currYear, currMonth, cc.ClosingDay)
				dueDate := fmt.Sprintf("%04d-%02d-%02d", currYear, currMonth, cc.DueDay)
				inv = models.CreditCardInvoice{
					CreditCardID:        *req.CreditCardAccountID,
					CompetenceYear:      currYear,
					CompetenceMonth:     currMonth,
					Status:              "open",
					ClosingDate:         closeDate,
					DueDate:             dueDate,
				}
				if err := tx.Create(&inv).Error; err != nil { return err }
			} else if err != nil {
				return err
			}

			inv.TotalAmount += installmentAmt
			inv.RemainingAmount += installmentAmt
			if err := tx.Save(&inv).Error; err != nil { return err }

			inst := &models.CreditCardInstallment{
				InstallmentPlanID: plan.ID,
				InstallmentNumber: i,
				Amount:            installmentAmt,
				InvoiceID:         &inv.ID,
				CompetenceYear:    currYear,
				CompetenceMonth:   currMonth,
				Status:            "pending",
			}
			if err := tx.Create(inst).Error; err != nil { return err }

			iNum := i
			invItem := &models.CreditCardInvoiceItem{
				InvoiceID:         inv.ID,
				PurchaseID:        &purchaseID,
				InstallmentPlanID: &plan.ID,
				InstallmentNumber: &iNum,
				Description:       fmt.Sprintf("%s (Parcela %d/%d)", req.Description, i, req.InstallmentCount),
				Amount:            installmentAmt,
				EntryType:         "installment",
				PurchaseDate:      req.Date,
			}
			if err := tx.Create(invItem).Error; err != nil { return err }

			currMonth++
			if currMonth > 12 { currMonth = 1; currYear++ }
		}
	} else {
		var inv models.CreditCardInvoice
		currYear := req.FirstInvoiceYear
		currMonth := req.FirstInvoiceMonth
		if currYear == 0 { currYear = now.Year() }
		if currMonth == 0 { currMonth = int(now.Month()) }

		err := tx.Where("credit_card_id = ? AND competence_year = ? AND competence_month = ?", *req.CreditCardAccountID, currYear, currMonth).First(&inv).Error
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			closeDate := fmt.Sprintf("%04d-%02d-%02d", currYear, currMonth, cc.ClosingDay)
			dueDate := fmt.Sprintf("%04d-%02d-%02d", currYear, currMonth, cc.DueDay)
			inv = models.CreditCardInvoice{
				CreditCardID:        *req.CreditCardAccountID,
				CompetenceYear:      currYear,
				CompetenceMonth:     currMonth,
				Status:              "open",
				ClosingDate:         closeDate,
				DueDate:             dueDate,
			}
			if err := tx.Create(&inv).Error; err != nil { return err }
		} else if err != nil {
			return err
		}

		inv.TotalAmount += req.Amount
		inv.RemainingAmount += req.Amount
		if err := tx.Save(&inv).Error; err != nil { return err }

		invItem := &models.CreditCardInvoiceItem{
			InvoiceID:    inv.ID,
			PurchaseID:   &purchaseID,
			Description:  req.Description,
			Amount:       req.Amount,
			EntryType:    "single_purchase",
			PurchaseDate: req.Date,
		}
		if err := tx.Create(invItem).Error; err != nil { return err }
	}
	return nil
}

func (s *UnifiedService) GetPurchaseByTransactionID(txID uint) (*models.Purchase, error) {
	var purchase models.Purchase
	if err := s.DB.Where("financial_transaction_id = ?", txID).First(&purchase).Error; err != nil {
		return nil, err
	}
	return &purchase, nil
}

func (s *UnifiedService) GetPurchaseItems(purchaseID uint) ([]models.PurchaseItem, error) {
	var items []models.PurchaseItem
	if err := s.DB.Where("purchase_id = ?", purchaseID).Preload("Product").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
