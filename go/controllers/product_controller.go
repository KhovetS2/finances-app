package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/product"

	"github.com/a-h/templ"
)

type ProductController struct {
	Service         *services.ProductService
	CatService      *services.ProductCategoryService
	UnitService     *services.UnitService
}

func NewProductController(s *services.ProductService, cs *services.ProductCategoryService, us *services.UnitService) *ProductController {
	return &ProductController{Service: s, CatService: cs, UnitService: us}
}

func (c *ProductController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", c.List)
	mux.HandleFunc("GET /products/new", c.New)
	mux.HandleFunc("GET /products/{id}/edit", c.Edit)
	mux.HandleFunc("POST /products", c.Create)
	mux.HandleFunc("PUT /products/{id}", c.Update)
	mux.HandleFunc("DELETE /products/{id}", c.Delete)
}

func (c *ProductController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *ProductController) New(w http.ResponseWriter, r *http.Request) {
	cats, _ := c.CatService.List()
	units, _ := c.UnitService.ListUnits()
	item := &models.Product{IsActive: true}
	templ.Handler(viewsPkg.Form(item, cats, units, false, "")).ServeHTTP(w, r)
}

func (c *ProductController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/products", http.StatusSeeOther); return }
	cats, _ := c.CatService.List()
	units, _ := c.UnitService.ListUnits()
	templ.Handler(viewsPkg.Form(item, cats, units, true, "")).ServeHTTP(w, r)
}

func (c *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.Product{
		Name:     r.FormValue("name"),
		IsActive: r.FormValue("is_active") == "true",
	}
	if v := r.FormValue("brand"); v != "" { item.Brand = &v }
	if v := r.FormValue("product_type"); v != "" { item.ProductType = &v }
	if v := r.FormValue("barcode"); v != "" { item.Barcode = &v }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v }
	if v := r.FormValue("product_category_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ProductCategoryID = &p }
	if v := r.FormValue("default_unit_id"); v != "" { uid, _ := strconv.ParseUint(v, 10, 64); u := uint(uid); item.DefaultUnitID = &u }
	if v := r.FormValue("reference_unit_id"); v != "" { uid, _ := strconv.ParseUint(v, 10, 64); u := uint(uid); item.ReferenceUnitID = &u }
	if v := r.FormValue("package_size_in_reference_unit"); v != "" { f, _ := strconv.ParseFloat(v, 64); item.PackageSizeInReferenceUnit = &f }
	if err := c.Service.Create(item); err != nil {
		cats, _ := c.CatService.List()
		units, _ := c.UnitService.ListUnits()
		templ.Handler(viewsPkg.Form(item, cats, units, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/products", http.StatusSeeOther)
}

func (c *ProductController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/products", http.StatusSeeOther); return }
	r.ParseForm()
	item.Name = r.FormValue("name")
	item.IsActive = r.FormValue("is_active") == "true"
	if v := r.FormValue("brand"); v != "" { item.Brand = &v } else { item.Brand = nil }
	if v := r.FormValue("product_type"); v != "" { item.ProductType = &v } else { item.ProductType = nil }
	if v := r.FormValue("barcode"); v != "" { item.Barcode = &v } else { item.Barcode = nil }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v } else { item.Notes = nil }
	if v := r.FormValue("product_category_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ProductCategoryID = &p } else { item.ProductCategoryID = nil }
	if v := r.FormValue("default_unit_id"); v != "" { uid, _ := strconv.ParseUint(v, 10, 64); u := uint(uid); item.DefaultUnitID = &u } else { item.DefaultUnitID = nil }
	if v := r.FormValue("reference_unit_id"); v != "" { uid, _ := strconv.ParseUint(v, 10, 64); u := uint(uid); item.ReferenceUnitID = &u } else { item.ReferenceUnitID = nil }
	if v := r.FormValue("package_size_in_reference_unit"); v != "" { f, _ := strconv.ParseFloat(v, 64); item.PackageSizeInReferenceUnit = &f } else { item.PackageSizeInReferenceUnit = nil }
	if err := c.Service.Update(item); err != nil {
		cats, _ := c.CatService.List()
		units, _ := c.UnitService.ListUnits()
		templ.Handler(viewsPkg.Form(item, cats, units, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/products", http.StatusSeeOther)
}

func (c *ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
