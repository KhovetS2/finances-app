package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/product_price_alert"

	"github.com/a-h/templ"
)

type ProductPriceAlertController struct {
	Service        *services.ProductPriceAlertService
	PersonService  *services.ManagedPersonService
	ProductService *services.ProductService
}

func NewProductPriceAlertController(s *services.ProductPriceAlertService, ps *services.ManagedPersonService, prs *services.ProductService) *ProductPriceAlertController {
	return &ProductPriceAlertController{Service: s, PersonService: ps, ProductService: prs}
}

func (c *ProductPriceAlertController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /price-alerts", c.List)
	mux.HandleFunc("GET /price-alerts/new", c.New)
	mux.HandleFunc("GET /price-alerts/{id}/edit", c.Edit)
	mux.HandleFunc("POST /price-alerts", c.Create)
	mux.HandleFunc("PUT /price-alerts/{id}", c.Update)
	mux.HandleFunc("DELETE /price-alerts/{id}", c.Delete)
}

func (c *ProductPriceAlertController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *ProductPriceAlertController) New(w http.ResponseWriter, r *http.Request) {
	persons, _ := c.PersonService.List()
	products, _ := c.ProductService.List()
	item := &models.ProductPriceAlertConfig{IsActive: true}
	templ.Handler(viewsPkg.Form(item, persons, products, false, "")).ServeHTTP(w, r)
}

func (c *ProductPriceAlertController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/price-alerts", http.StatusSeeOther)
		return
	}
	persons, _ := c.PersonService.List()
	products, _ := c.ProductService.List()
	templ.Handler(viewsPkg.Form(item, persons, products, true, "")).ServeHTTP(w, r)
}

func (c *ProductPriceAlertController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	productID, _ := strconv.ParseUint(r.FormValue("product_id"), 10, 64)
	price, _ := strconv.ParseFloat(r.FormValue("target_price_per_reference_unit"), 64)
	item := &models.ProductPriceAlertConfig{
		ManagedPersonID:             uint(personID),
		ProductID:                   uint(productID),
		TargetPricePerReferenceUnit: price,
		ComparisonMode:              r.FormValue("comparison_mode"),
		IsActive:                    r.FormValue("is_active") == "true",
	}
	if v := r.FormValue("notes"); v != "" {
		item.Notes = &v
	}
	if err := c.Service.Create(item); err != nil {
		persons, _ := c.PersonService.List()
		products, _ := c.ProductService.List()
		templ.Handler(viewsPkg.Form(item, persons, products, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/price-alerts", http.StatusSeeOther)
}

func (c *ProductPriceAlertController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/price-alerts", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	personID, _ := strconv.ParseUint(r.FormValue("managed_person_id"), 10, 64)
	productID, _ := strconv.ParseUint(r.FormValue("product_id"), 10, 64)
	price, _ := strconv.ParseFloat(r.FormValue("target_price_per_reference_unit"), 64)
	item.ManagedPersonID = uint(personID)
	item.ProductID = uint(productID)
	item.TargetPricePerReferenceUnit = price
	item.ComparisonMode = r.FormValue("comparison_mode")
	item.IsActive = r.FormValue("is_active") == "true"
	if v := r.FormValue("notes"); v != "" {
		item.Notes = &v
	} else {
		item.Notes = nil
	}
	if err := c.Service.Update(item); err != nil {
		persons, _ := c.PersonService.List()
		products, _ := c.ProductService.List()
		templ.Handler(viewsPkg.Form(item, persons, products, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/price-alerts", http.StatusSeeOther)
}

func (c *ProductPriceAlertController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
