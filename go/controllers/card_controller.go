package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/card"

	"github.com/a-h/templ"
)

type CardController struct {
	Service       *services.CreditCardService
	PersonService *services.ManagedPersonService
	AccountService *services.AccountService
}

func NewCardController(s *services.CreditCardService, ps *services.ManagedPersonService, as *services.AccountService) *CardController {
	return &CardController{Service: s, PersonService: ps, AccountService: as}
}

func (c *CardController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /cards", c.List)
	mux.HandleFunc("GET /cards/new", c.New)
	mux.HandleFunc("GET /cards/{id}/edit", c.Edit)
	mux.HandleFunc("POST /cards", c.Create)
	mux.HandleFunc("PUT /cards/{id}", c.Update)
	mux.HandleFunc("DELETE /cards/{id}", c.Delete)
}

func (c *CardController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.ListCards()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *CardController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	item := &models.CreditCard{IsActive: true, ClosingDay: 20, DueDay: 25}
	templ.Handler(viewsPkg.Form(item, persons, accounts, false, "")).ServeHTTP(w, r)
}

func (c *CardController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetCardByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/cards", http.StatusSeeOther)
		return
	}
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	templ.Handler(viewsPkg.Form(item, persons, accounts, true, "")).ServeHTTP(w, r)
}

func (c *CardController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	
	item := &models.CreditCard{
		ManagedPersonID: uint(personID),
		Name:            r.FormValue("name"),
		IsActive:        r.FormValue("is_active") == "true",
	}

	if limit, err := strconv.ParseFloat(r.FormValue("limit_total"), 64); err == nil {
		item.LimitTotal = limit
	}
	if closing, err := strconv.Atoi(r.FormValue("closing_day")); err == nil {
		item.ClosingDay = closing
	}
	if due, err := strconv.Atoi(r.FormValue("due_day")); err == nil {
		item.DueDay = due
	}
	if accID, err := strconv.ParseUint(r.FormValue("account_id"), 10, 64); err == nil && accID > 0 {
		uAccID := uint(accID)
		item.AccountID = &uAccID
	}

	if err := c.Service.CreateCard(item); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		templ.Handler(viewsPkg.Form(item, persons, accounts, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/cards", http.StatusSeeOther)
}

func (c *CardController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetCardByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/cards", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	
	item.ManagedPersonID = uint(personID)
	item.Name = r.FormValue("name")
	item.IsActive = r.FormValue("is_active") == "true"

	if limit, err := strconv.ParseFloat(r.FormValue("limit_total"), 64); err == nil {
		item.LimitTotal = limit
	}
	if closing, err := strconv.Atoi(r.FormValue("closing_day")); err == nil {
		item.ClosingDay = closing
	}
	if due, err := strconv.Atoi(r.FormValue("due_day")); err == nil {
		item.DueDay = due
	}

	if r.FormValue("account_id") == "" {
		item.AccountID = nil
	} else if accID, err := strconv.ParseUint(r.FormValue("account_id"), 10, 64); err == nil {
		uAccID := uint(accID)
		item.AccountID = &uAccID
	}

	if err := c.Service.UpdateCard(item); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		templ.Handler(viewsPkg.Form(item, persons, accounts, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/cards", http.StatusSeeOther)
}

func (c *CardController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.DeleteCard(uint(id))
	w.WriteHeader(http.StatusOK)
}
