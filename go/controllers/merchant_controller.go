package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/merchant"

	"github.com/a-h/templ"
)

type MerchantController struct {
	Service *services.MerchantService
}

func NewMerchantController(s *services.MerchantService) *MerchantController {
	return &MerchantController{Service: s}
}

func (c *MerchantController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /merchants", c.List)
	mux.HandleFunc("GET /merchants/new", c.New)
	mux.HandleFunc("GET /merchants/{id}/edit", c.Edit)
	mux.HandleFunc("POST /merchants", c.Create)
	mux.HandleFunc("PUT /merchants/{id}", c.Update)
	mux.HandleFunc("DELETE /merchants/{id}", c.Delete)
}

func (c *MerchantController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *MerchantController) New(w http.ResponseWriter, r *http.Request) {
	templ.Handler(viewsPkg.Form(&models.Merchant{}, false, "")).ServeHTTP(w, r)
}

func (c *MerchantController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/merchants", http.StatusSeeOther); return }
	templ.Handler(viewsPkg.Form(item, true, "")).ServeHTTP(w, r)
}

func (c *MerchantController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.Merchant{Name: r.FormValue("name"), MerchantType: r.FormValue("merchant_type")}
	if v := r.FormValue("notes"); v != "" { item.Notes = &v }
	if err := c.Service.Create(item); err != nil {
		templ.Handler(viewsPkg.Form(item, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/merchants", http.StatusSeeOther)
}

func (c *MerchantController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/merchants", http.StatusSeeOther); return }
	r.ParseForm()
	item.Name = r.FormValue("name")
	item.MerchantType = r.FormValue("merchant_type")
	if v := r.FormValue("notes"); v != "" { item.Notes = &v } else { item.Notes = nil }
	if err := c.Service.Update(item); err != nil {
		templ.Handler(viewsPkg.Form(item, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/merchants", http.StatusSeeOther)
}

func (c *MerchantController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
