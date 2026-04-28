package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/product_category"

	"github.com/a-h/templ"
)

type ProductCategoryController struct {
	Service *services.ProductCategoryService
}

func NewProductCategoryController(s *services.ProductCategoryService) *ProductCategoryController {
	return &ProductCategoryController{Service: s}
}

func (c *ProductCategoryController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /product-categories", c.List)
	mux.HandleFunc("GET /product-categories/new", c.New)
	mux.HandleFunc("GET /product-categories/{id}/edit", c.Edit)
	mux.HandleFunc("POST /product-categories", c.Create)
	mux.HandleFunc("PUT /product-categories/{id}", c.Update)
	mux.HandleFunc("DELETE /product-categories/{id}", c.Delete)
}

func (c *ProductCategoryController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *ProductCategoryController) New(w http.ResponseWriter, r *http.Request) {
	cats, _ := c.Service.List()
	templ.Handler(viewsPkg.Form(&models.ProductCategory{}, cats, false, "")).ServeHTTP(w, r)
}

func (c *ProductCategoryController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/product-categories", http.StatusSeeOther); return }
	cats, _ := c.Service.List()
	templ.Handler(viewsPkg.Form(item, cats, true, "")).ServeHTTP(w, r)
}

func (c *ProductCategoryController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.ProductCategory{Name: r.FormValue("name")}
	if v := r.FormValue("parent_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ParentID = &p }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v }
	if err := c.Service.Create(item); err != nil {
		cats, _ := c.Service.List()
		templ.Handler(viewsPkg.Form(item, cats, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/product-categories", http.StatusSeeOther)
}

func (c *ProductCategoryController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/product-categories", http.StatusSeeOther); return }
	r.ParseForm()
	item.Name = r.FormValue("name")
	if v := r.FormValue("parent_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ParentID = &p } else { item.ParentID = nil }
	if v := r.FormValue("notes"); v != "" { item.Notes = &v } else { item.Notes = nil }
	if err := c.Service.Update(item); err != nil {
		cats, _ := c.Service.List()
		templ.Handler(viewsPkg.Form(item, cats, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/product-categories", http.StatusSeeOther)
}

func (c *ProductCategoryController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
