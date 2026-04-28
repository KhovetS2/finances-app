package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/recurring_rule"

	"github.com/a-h/templ"
)

type RecurringRuleController struct {
	Service        *services.RecurringRuleService
	PersonService  *services.ManagedPersonService
	AccountService *services.AccountService
	CatService     *services.CategoryService
}

func NewRecurringRuleController(s *services.RecurringRuleService, ps *services.ManagedPersonService, as *services.AccountService, cs *services.CategoryService) *RecurringRuleController {
	return &RecurringRuleController{Service: s, PersonService: ps, AccountService: as, CatService: cs}
}

func (c *RecurringRuleController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /recurring-rules", c.List)
	mux.HandleFunc("GET /recurring-rules/new", c.New)
	mux.HandleFunc("GET /recurring-rules/{id}/edit", c.Edit)
	mux.HandleFunc("POST /recurring-rules", c.Create)
	mux.HandleFunc("PUT /recurring-rules/{id}", c.Update)
	mux.HandleFunc("DELETE /recurring-rules/{id}", c.Delete)
	mux.HandleFunc("POST /recurring-rules/process", c.Process)
}

func (c *RecurringRuleController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *RecurringRuleController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	cats, _ := c.CatService.List()
	item := &models.RecurringRule{IsActive: true, IntervalValue: 1}
	templ.Handler(viewsPkg.Form(item, persons, accounts, cats, false, "")).ServeHTTP(w, r)
}

func (c *RecurringRuleController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/recurring-rules", http.StatusSeeOther)
		return
	}
	persons, _ := c.PersonService.List()
	accounts, _ := c.AccountService.List()
	cats, _ := c.CatService.List()
	templ.Handler(viewsPkg.Form(item, persons, accounts, cats, true, "")).ServeHTTP(w, r)
}

func (c *RecurringRuleController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	accountID, _ := strconv.ParseUint(r.FormValue("account_id"), 10, 64)
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	interval, _ := strconv.Atoi(r.FormValue("interval_value"))
	item := &models.RecurringRule{
		ManagedPersonID: uint(personID),
		AccountID:       uint(accountID),
		Description:     r.FormValue("description"),
		Amount:          amount,
		TransactionType: r.FormValue("transaction_type"),
		FrequencyType:   r.FormValue("frequency_type"),
		IntervalValue:   interval,
		StartDate:       r.FormValue("start_date"),
		IsActive:        r.FormValue("is_active") == "true",
	}
	if v := r.FormValue("end_date"); v != "" { item.EndDate = &v }
	if v := r.FormValue("category_id"); v != "" {
		cid, _ := strconv.ParseUint(v, 10, 64)
		p := uint(cid)
		item.CategoryID = &p
	}
	if err := c.Service.Create(item); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		cats, _ := c.CatService.List()
		templ.Handler(viewsPkg.Form(item, persons, accounts, cats, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/recurring-rules", http.StatusSeeOther)
}

func (c *RecurringRuleController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/recurring-rules", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	accountID, _ := strconv.ParseUint(r.FormValue("account_id"), 10, 64)
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	interval, _ := strconv.Atoi(r.FormValue("interval_value"))
	item.ManagedPersonID = uint(personID)
	item.AccountID = uint(accountID)
	item.Description = r.FormValue("description")
	item.Amount = amount
	item.TransactionType = r.FormValue("transaction_type")
	item.FrequencyType = r.FormValue("frequency_type")
	item.IntervalValue = interval
	item.StartDate = r.FormValue("start_date")
	item.IsActive = r.FormValue("is_active") == "true"
	if v := r.FormValue("end_date"); v != "" { item.EndDate = &v } else { item.EndDate = nil }
	if v := r.FormValue("category_id"); v != "" {
		cid, _ := strconv.ParseUint(v, 10, 64)
		p := uint(cid)
		item.CategoryID = &p
	} else {
		item.CategoryID = nil
	}
	if err := c.Service.Update(item); err != nil {
		persons, _ := c.PersonService.List()
		accounts, _ := c.AccountService.List()
		cats, _ := c.CatService.List()
		templ.Handler(viewsPkg.Form(item, persons, accounts, cats, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/recurring-rules", http.StatusSeeOther)
}

func (c *RecurringRuleController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}

func (c *RecurringRuleController) Process(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	y, _ := strconv.Atoi(r.FormValue("year"))
	m, _ := strconv.Atoi(r.FormValue("month"))
	if y == 0 || m == 0 {
		http.Error(w, "Invalid year/month", http.StatusBadRequest)
		return
	}
	c.Service.Process(y, m)
	http.Redirect(w, r, "/recurring-rules", http.StatusSeeOther)
}
