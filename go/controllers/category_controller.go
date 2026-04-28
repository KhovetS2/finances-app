package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/category"

	"github.com/a-h/templ"
)

type CategoryController struct {
	Service *services.CategoryService
}

func NewCategoryController(s *services.CategoryService) *CategoryController {
	return &CategoryController{Service: s}
}

func (c *CategoryController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /categories", c.List)
	mux.HandleFunc("GET /categories/new", c.New)
	mux.HandleFunc("GET /categories/{id}/edit", c.Edit)
	mux.HandleFunc("POST /categories", c.Create)
	mux.HandleFunc("PUT /categories/{id}", c.Update)
	mux.HandleFunc("DELETE /categories/{id}", c.Delete)
}

func (c *CategoryController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *CategoryController) New(w http.ResponseWriter, r *http.Request) {
	cats, _ := c.Service.List()
	item := &models.Category{IsActive: true}
	templ.Handler(viewsPkg.Form(item, cats, false, "")).ServeHTTP(w, r)
}

func (c *CategoryController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/categories", http.StatusSeeOther); return }
	cats, _ := c.Service.List()
	templ.Handler(viewsPkg.Form(item, cats, true, "")).ServeHTTP(w, r)
}

func (c *CategoryController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.Category{
		Name:     r.FormValue("name"),
		Kind:     r.FormValue("kind"),
		IsActive: r.FormValue("is_active") == "true",
	}
	if v := r.FormValue("parent_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ParentID = &p }
	if v := r.FormValue("color"); v != "" { item.Color = &v }
	if v := r.FormValue("icon"); v != "" { item.Icon = &v }
	if err := c.Service.Create(item); err != nil {
		cats, _ := c.Service.List()
		templ.Handler(viewsPkg.Form(item, cats, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/categories", http.StatusSeeOther)
}

func (c *CategoryController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/categories", http.StatusSeeOther); return }
	r.ParseForm()
	item.Name = r.FormValue("name")
	item.Kind = r.FormValue("kind")
	item.IsActive = r.FormValue("is_active") == "true"
	if v := r.FormValue("parent_id"); v != "" { pid, _ := strconv.ParseUint(v, 10, 64); p := uint(pid); item.ParentID = &p } else { item.ParentID = nil }
	if v := r.FormValue("color"); v != "" { item.Color = &v } else { item.Color = nil }
	if v := r.FormValue("icon"); v != "" { item.Icon = &v } else { item.Icon = nil }
	if err := c.Service.Update(item); err != nil {
		cats, _ := c.Service.List()
		templ.Handler(viewsPkg.Form(item, cats, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/categories", http.StatusSeeOther)
}

func (c *CategoryController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
