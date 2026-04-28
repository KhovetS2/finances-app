package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"encoding/json"
	
	"finances/models"
	"finances/services"
	viewsPkg "finances/views/financial_transaction"

	"github.com/a-h/templ"
)

type FinancialTransactionController struct {
	Service        *services.FinancialTransactionService
	PersonService  *services.ManagedPersonService
	AccountService *services.AccountService
	CatService      *services.CategoryService
	MerchantService *services.MerchantService
	UnifiedService  *services.UnifiedService
	CardService     *services.CreditCardService
	ProductService  *services.ProductService
}

func NewFinancialTransactionController(s *services.FinancialTransactionService, ps *services.ManagedPersonService, as *services.AccountService, cs *services.CategoryService, ms *services.MerchantService, us *services.UnifiedService, ccs *services.CreditCardService, prods *services.ProductService) *FinancialTransactionController {
	return &FinancialTransactionController{Service: s, PersonService: ps, AccountService: as, CatService: cs, MerchantService: ms, UnifiedService: us, CardService: ccs, ProductService: prods}
}

func (c *FinancialTransactionController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /transactions", c.List)
	mux.HandleFunc("GET /transactions/new", c.New)
	mux.HandleFunc("GET /transactions/{id}", c.Show)
	mux.HandleFunc("GET /transactions/{id}/edit", c.Edit)
	mux.HandleFunc("POST /transactions", c.Create)
	mux.HandleFunc("PUT /transactions/{id}", c.Update)
	mux.HandleFunc("DELETE /transactions/{id}", c.Delete)
}

func (c *FinancialTransactionController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *FinancialTransactionController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	cats, _ := c.CatService.List()
	now := time.Now()
	item := &models.FinancialTransaction{
		TransactionDate: now.Format("2006-01-02"),
		Status:          "pending",
		OriginType:      "manual",
		CurrencyCode:    "BRL",
		CompetenceYear:  now.Year(),
		CompetenceMonth: int(now.Month()),
	}
	merchants, _ := c.MerchantService.List()
	cards, _ := c.CardService.ListCards()
	products, _ := c.ProductService.List()
	
	var emptyItems []models.PurchaseItem
	templ.Handler(viewsPkg.Form(item, persons, accounts, cards, cats, merchants, products, emptyItems, false, "")).ServeHTTP(w, r)
}

func (c *FinancialTransactionController) Show(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/transactions", http.StatusSeeOther); return }

	var purchase *models.Purchase
	var items []models.PurchaseItem
	var payment *models.PurchasePayment

	if item.TransactionType == "purchase" || item.TransactionType == "purchase_credit" {
		if p, err := c.UnifiedService.GetPurchaseByTransactionID(item.ID); err == nil && p != nil {
			purchase = p
			var mer models.Merchant
			if purchase.MerchantID != nil {
				c.Service.DB.First(&mer, "id = ?", *purchase.MerchantID)
				purchase.Merchant = &mer
			}
			items, _ = c.UnifiedService.GetPurchaseItems(purchase.ID)
			var pymt models.PurchasePayment
			if err := c.Service.DB.Where("purchase_id = ?", purchase.ID).First(&pymt).Error; err == nil {
				payment = &pymt
			}
		}
	}

	templ.Handler(viewsPkg.Show(item, purchase, items, payment)).ServeHTTP(w, r)
}

func (c *FinancialTransactionController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/transactions", http.StatusSeeOther); return }
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	cats, _ := c.CatService.List()
	merchants, _ := c.MerchantService.List()
	cards, _ := c.CardService.ListCards()
	products, _ := c.ProductService.List()
	
	var purchaseItems []models.PurchaseItem
	if item.TransactionType == "purchase" || item.TransactionType == "purchase_credit" {
		if purchase, _ := c.UnifiedService.GetPurchaseByTransactionID(item.ID); purchase != nil {
			purchaseItems, _ = c.UnifiedService.GetPurchaseItems(purchase.ID)
		}
	}

	templ.Handler(viewsPkg.Form(item, persons, accounts, cards, cats, merchants, products, purchaseItems, true, "")).ServeHTTP(w, r)
}

func (c *FinancialTransactionController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	accountID, _ := strconv.ParseUint(r.FormValue("account_id"), 10, 64)
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	cy, _ := strconv.Atoi(r.FormValue("competence_year"))
	cm, _ := strconv.Atoi(r.FormValue("competence_month"))
	item := &models.FinancialTransaction{
		ManagedPersonID: uint(personID),
		AccountID:       uint(accountID),
		TransactionType: r.FormValue("transaction_type"),
		OriginType:      r.FormValue("origin_type"),
		Description:     r.FormValue("description"),
		Amount:          amount,
		TransactionDate: r.FormValue("transaction_date"),
		CompetenceYear:  cy,
		CompetenceMonth: cm,
		Status:          r.FormValue("status"),
		CurrencyCode:    "BRL",
	}

	txnDate := r.FormValue("transaction_date")

	if r.FormValue("transaction_type") == "purchase" && len(txnDate) >= 7 {
		if parsedYear, err := strconv.Atoi(txnDate[0:4]); err == nil { cy = parsedYear }
		if parsedMonth, err := strconv.Atoi(txnDate[5:7]); err == nil { cm = parsedMonth }
	}

	req := &services.UnifiedRequest{
		ManagedPersonID: uint(personID),
		TransactionType: r.FormValue("transaction_type"),
		OriginType:      r.FormValue("origin_type"),
		Description:     r.FormValue("description"),
		Amount:          amount,
		Date:            txnDate,
		CompetenceYear:  cy,
		CompetenceMonth: cm,
		Status:          r.FormValue("status"),
		PayMethod:       r.FormValue("payment_method_type"),
	}

	if v := r.FormValue("account_id"); v != "" { aid, _ := strconv.ParseUint(v, 10, 64); p := uint(aid); req.AccountID = &p }
	if v := r.FormValue("credit_card_id"); v != "" { aid, _ := strconv.ParseUint(v, 10, 64); p := uint(aid); req.CreditCardAccountID = &p }
	if v := r.FormValue("category_id"); v != "" { cid, _ := strconv.ParseUint(v, 10, 64); p := uint(cid); req.CategoryID = &p }
	if v := r.FormValue("merchant_id"); v != "" { mid, _ := strconv.ParseUint(v, 10, 64); p := uint(mid); req.MerchantID = &p }
	if v := r.FormValue("installment_count"); v != "" { count, _ := strconv.Atoi(v); req.InstallmentCount = count } else { req.InstallmentCount = 1 }
	req.FirstInvoiceYear = cy
	req.FirstInvoiceMonth = cm

	if v := r.FormValue("category_id"); v != "" { cid, _ := strconv.ParseUint(v, 10, 64); p := uint(cid); item.CategoryID = &p }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v; req.Notes = &v }
	var pItems []services.PurchaseItemPayload
	if itemsPayload := r.FormValue("purchase_items_payload"); itemsPayload != "" {
		if err := json.Unmarshal([]byte(itemsPayload), &pItems); err == nil {
			req.PurchaseItems = pItems
		} else {
			fmt.Println("Error unmarshaling purchase_items_payload:", err)
		}
	}

	if err := c.UnifiedService.Create(req); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		cats, _ := c.CatService.List()
		merchants, _ := c.MerchantService.List()
		cards, _ := c.CardService.ListCards()
		products, _ := c.ProductService.List()
		
		// Map back payload to PurchaseItem
		var pItemsView []models.PurchaseItem
		for _, pi := range pItems {
			pItemsView = append(pItemsView, models.PurchaseItem{
				ProductID: pi.ProductID,
				Quantity: pi.Quantity,
				UnitPrice: pi.UnitPrice,
			})
		}

		templ.Handler(viewsPkg.Form(item, persons, accounts, cards, cats, merchants, products, pItemsView, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/transactions", http.StatusSeeOther)
}

func (c *FinancialTransactionController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/transactions", http.StatusSeeOther); return }
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	cy, _ := strconv.Atoi(r.FormValue("competence_year"))
	cm, _ := strconv.Atoi(r.FormValue("competence_month"))

	txnDate := r.FormValue("transaction_date")
	
	// Derive first invoice year/month from transaction_date if it's a purchase since inputs are hidden
	if r.FormValue("transaction_type") == "purchase" && len(txnDate) >= 7 {
		if parsedYear, err := strconv.Atoi(txnDate[0:4]); err == nil {
			cy = parsedYear
		}
		if parsedMonth, err := strconv.Atoi(txnDate[5:7]); err == nil {
			cm = parsedMonth
		}
	}

	req := &services.UnifiedRequest{
		ManagedPersonID: uint(personID),
		TransactionType: r.FormValue("transaction_type"),
		OriginType:      r.FormValue("origin_type"),
		Description:     r.FormValue("description"),
		Amount:          amount,
		Date:            txnDate,
		CompetenceYear:  cy,
		CompetenceMonth: cm,
		Status:          r.FormValue("status"),
		PayMethod:       r.FormValue("payment_method_type"),
		FirstInvoiceYear:  cy,
		FirstInvoiceMonth: cm,
	}

	if v := r.FormValue("account_id"); v != "" { aid, _ := strconv.ParseUint(v, 10, 64); p := uint(aid); req.AccountID = &p }
	if v := r.FormValue("credit_card_id"); v != "" { aid, _ := strconv.ParseUint(v, 10, 64); p := uint(aid); req.CreditCardAccountID = &p }
	if v := r.FormValue("installment_count"); v != "" { count, _ := strconv.Atoi(v); req.InstallmentCount = count } else { req.InstallmentCount = 1 }
	if v := r.FormValue("category_id"); v != "" { cid, _ := strconv.ParseUint(v, 10, 64); p := uint(cid); req.CategoryID = &p }
	if v := r.FormValue("merchant_id"); v != "" { mid, _ := strconv.ParseUint(v, 10, 64); p := uint(mid); req.MerchantID = &p }
	if v := r.FormValue("notes"); v != "" { req.Notes = &v }

	var pItems []services.PurchaseItemPayload
	if itemsPayload := r.FormValue("purchase_items_payload"); itemsPayload != "" {
		if err := json.Unmarshal([]byte(itemsPayload), &pItems); err == nil {
			req.PurchaseItems = pItems
		} else {
			fmt.Println("Error unmarshaling purchase_items_payload:", err)
		}
	}

	if err := c.UnifiedService.UpdateTransaction(uint(id), req); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		cats, _ := c.CatService.List()
		merchants, _ := c.MerchantService.List()
		cards, _ := c.CardService.ListCards()
		products, _ := c.ProductService.List()
		
		var pItemsView []models.PurchaseItem
		for _, pi := range pItems {
			pItemsView = append(pItemsView, models.PurchaseItem{ ProductID: pi.ProductID, Quantity: pi.Quantity, UnitPrice: pi.UnitPrice })
		}

		templ.Handler(viewsPkg.Form(item, persons, accounts, cards, cats, merchants, products, pItemsView, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/transactions", http.StatusSeeOther)
}

func (c *FinancialTransactionController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.UnifiedService.DeleteTransaction(uint(id))
	w.WriteHeader(http.StatusOK)
}
