package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/services"
	viewsPkg "finances/views/invoice"

	"github.com/a-h/templ"
)

type InvoiceController struct {
	Service        *services.InvoiceService
	PersonService  *services.ManagedPersonService
	AccountService *services.AccountService
}

func NewInvoiceController(s *services.InvoiceService, ps *services.ManagedPersonService, as *services.AccountService) *InvoiceController {
	return &InvoiceController{Service: s, PersonService: ps, AccountService: as}
}

func (c *InvoiceController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /invoices", c.List)
	mux.HandleFunc("GET /invoices/{id}", c.Show)
	mux.HandleFunc("GET /invoices/{id}/pay", c.PayForm)
	mux.HandleFunc("POST /invoices/{id}/pay", c.Pay)
}

func (c *InvoiceController) List(w http.ResponseWriter, r *http.Request) {
	items, err := c.Service.ListAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *InvoiceController) Show(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	inv, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}
	templ.Handler(viewsPkg.Show(inv)).ServeHTTP(w, r)
}

func (c *InvoiceController) PayForm(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	inv, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}

	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()

	templ.Handler(viewsPkg.PayForm(inv, persons, accounts, "")).ServeHTTP(w, r)
}

func (c *InvoiceController) Pay(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	r.ParseForm()

	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	accountID, _ := strconv.ParseUint(r.FormValue("financial_account_id"), 10, 64)
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	paymentDate := r.FormValue("payment_date")

	req := &services.PayInvoiceRequest{
		InvoiceID:          uint(id),
		FinancialAccountID: uint(accountID),
		Amount:             amount,
		PaymentDate:        paymentDate,
		ManagedPersonID:    uint(personID),
	}

	if err := c.Service.PayInvoice(req); err != nil {
		inv, _ := c.Service.GetByID(uint(id))
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		templ.Handler(viewsPkg.PayForm(inv, persons, accounts, fmt.Sprintf("Erro ao pagar: %v", err))).ServeHTTP(w, r)
		return
	}

	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}
