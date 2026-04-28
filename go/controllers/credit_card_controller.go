package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/credit_card"

	"github.com/a-h/templ"
)

type CreditCardController struct {
	Service        *services.CreditCardService
	PersonService  *services.ManagedPersonService
	AccountService *services.AccountService
	TxnService     *services.FinancialTransactionService
}

func NewCreditCardController(s *services.CreditCardService, ps *services.ManagedPersonService, as *services.AccountService, ts *services.FinancialTransactionService) *CreditCardController {
	return &CreditCardController{Service: s, PersonService: ps, AccountService: as, TxnService: ts}
}

func (c *CreditCardController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /credit-card-plans", c.List)
	mux.HandleFunc("GET /credit-card-plans/new", c.New)
	mux.HandleFunc("GET /credit-card-plans/{id}/edit", c.Edit)
	mux.HandleFunc("POST /credit-card-plans", c.Create)
	mux.HandleFunc("PUT /credit-card-plans/{id}", c.Update)
	mux.HandleFunc("DELETE /credit-card-plans/{id}", c.Delete)
}

func (c *CreditCardController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.ListPlans()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *CreditCardController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	cards, _ := c.Service.ListCards()
	txns, _ := c.TxnService.List()
	templ.Handler(viewsPkg.Form(&models.CreditCardInstallmentPlan{InstallmentCount: 1}, persons, cards, txns, false, "")).ServeHTTP(w, r)
}

func (c *CreditCardController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetPlanByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/credit-card-plans", http.StatusSeeOther)
		return
	}
	persons, _ := c.PersonService.List()
	cards, _ := c.Service.ListCards()
	txns, _ := c.TxnService.List()
	templ.Handler(viewsPkg.Form(item, persons, cards, txns, true, "")).ServeHTTP(w, r)
}

func (c *CreditCardController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	cardID, _ := strconv.ParseUint(r.FormValue("credit_card_id"), 10, 64)
	txnID, _ := strconv.ParseUint(r.FormValue("purchase_financial_transaction_id"), 10, 64)
	total, _ := strconv.ParseFloat(r.FormValue("total_amount"), 64)
	count, _ := strconv.Atoi(r.FormValue("installment_count"))
	item := &models.CreditCardInstallmentPlan{
		ManagedPersonID:                uint(personID),
		CreditCardID:                   uint(cardID),
		PurchaseFinancialTransactionID: uint(txnID),
		TotalAmount:                   total,
		InstallmentCount:              count,
	}
	if y := r.FormValue("first_invoice_year"); y != "" {
		item.FirstInvoiceYear, _ = strconv.Atoi(y)
	}
	if m := r.FormValue("first_invoice_month"); m != "" {
		item.FirstInvoiceMonth, _ = strconv.Atoi(m)
	}
	if err := c.Service.CreatePlan(item); err != nil {
		persons, _ := c.PersonService.List()
		cards, _ := c.Service.ListCards()
		txns, _ := c.TxnService.List()
		templ.Handler(viewsPkg.Form(item, persons, cards, txns, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/credit-card-plans", http.StatusSeeOther)
}

func (c *CreditCardController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetPlanByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/credit-card-plans", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	cardID, _ := strconv.ParseUint(r.FormValue("credit_card_id"), 10, 64)
	txnID, _ := strconv.ParseUint(r.FormValue("purchase_financial_transaction_id"), 10, 64)
	total, _ := strconv.ParseFloat(r.FormValue("total_amount"), 64)
	count, _ := strconv.Atoi(r.FormValue("installment_count"))
	item.ManagedPersonID = uint(personID)
	item.CreditCardID = uint(cardID)
	item.PurchaseFinancialTransactionID = uint(txnID)
	item.TotalAmount = total
	item.InstallmentCount = count
	if y := r.FormValue("first_invoice_year"); y != "" {
		item.FirstInvoiceYear, _ = strconv.Atoi(y)
	}
	if m := r.FormValue("first_invoice_month"); m != "" {
		item.FirstInvoiceMonth, _ = strconv.Atoi(m)
	}
	if err := c.Service.UpdatePlan(item); err != nil {
		persons, _ := c.PersonService.List()
		cards, _ := c.Service.ListCards()
		txns, _ := c.TxnService.List()
		templ.Handler(viewsPkg.Form(item, persons, cards, txns, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/credit-card-plans", http.StatusSeeOther)
}

func (c *CreditCardController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.DeletePlan(uint(id))
	w.WriteHeader(http.StatusOK)
}
