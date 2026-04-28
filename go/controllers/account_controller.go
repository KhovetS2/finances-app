package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/account"

	"github.com/a-h/templ"
)

type AccountController struct {
	Service       *services.AccountService
	PersonService *services.ManagedPersonService
}

func NewAccountController(s *services.AccountService, ps *services.ManagedPersonService) *AccountController {
	return &AccountController{Service: s, PersonService: ps}
}

func (c *AccountController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /accounts", c.List)
	mux.HandleFunc("GET /accounts/new", c.New)
	mux.HandleFunc("GET /accounts/{id}/edit", c.Edit)
	mux.HandleFunc("POST /accounts", c.Create)
	mux.HandleFunc("PUT /accounts/{id}", c.Update)
	mux.HandleFunc("DELETE /accounts/{id}", c.Delete)
}

func (c *AccountController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *AccountController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	item := &models.Account{IsActive: true, CurrencyCode: "BRL"}
	templ.Handler(viewsPkg.Form(item, persons, false, "")).ServeHTTP(w, r)
}

func (c *AccountController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/accounts", http.StatusSeeOther); return }
	persons, _ := c.PersonService.List()
	templ.Handler(viewsPkg.Form(item, persons, true, "")).ServeHTTP(w, r)
}

func (c *AccountController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	item := &models.Account{
		ManagedPersonID: uint(personID),
		Name:            r.FormValue("name"),
		AccountType:     r.FormValue("account_type"),
		CurrencyCode:    r.FormValue("currency_code"),
		IsActive:        r.FormValue("is_active") == "true",
	}
	if v := r.FormValue("institution_name"); v != "" { item.InstitutionName = &v }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v }

	if err := c.Service.Create(item); err != nil {
		persons, _ := c.PersonService.List()
		templ.Handler(viewsPkg.Form(item, persons, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (c *AccountController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/accounts", http.StatusSeeOther); return }
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	item.ManagedPersonID = uint(personID)
	item.Name = r.FormValue("name")
	item.AccountType = r.FormValue("account_type")
	item.CurrencyCode = r.FormValue("currency_code")
	item.IsActive = r.FormValue("is_active") == "true"
	if v := r.FormValue("institution_name"); v != "" { item.InstitutionName = &v } else { item.InstitutionName = nil }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v } else { item.Notes = nil }
	if err := c.Service.Update(item); err != nil {
		persons, _ := c.PersonService.List()
		templ.Handler(viewsPkg.Form(item, persons, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (c *AccountController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
