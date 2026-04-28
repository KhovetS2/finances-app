package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/tag"

	"github.com/a-h/templ"
)

type TagController struct {
	Service *services.TagService
}

func NewTagController(s *services.TagService) *TagController {
	return &TagController{Service: s}
}

func (c *TagController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /tags", c.List)
	mux.HandleFunc("GET /tags/new", c.New)
	mux.HandleFunc("GET /tags/{id}/edit", c.Edit)
	mux.HandleFunc("POST /tags", c.Create)
	mux.HandleFunc("PUT /tags/{id}", c.Update)
	mux.HandleFunc("DELETE /tags/{id}", c.Delete)
}

func (c *TagController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *TagController) New(w http.ResponseWriter, r *http.Request) {
	templ.Handler(viewsPkg.Form(&models.Tag{}, false, "")).ServeHTTP(w, r)
}

func (c *TagController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/tags", http.StatusSeeOther); return }
	templ.Handler(viewsPkg.Form(item, true, "")).ServeHTTP(w, r)
}

func (c *TagController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.Tag{Name: r.FormValue("name")}
	if v := r.FormValue("color"); v != "" { item.Color = &v }
	if err := c.Service.Create(item); err != nil {
		templ.Handler(viewsPkg.Form(item, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/tags", http.StatusSeeOther)
}

func (c *TagController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil { http.Redirect(w, r, "/tags", http.StatusSeeOther); return }
	r.ParseForm()
	item.Name = r.FormValue("name")
	if v := r.FormValue("color"); v != "" { item.Color = &v } else { item.Color = nil }
	if err := c.Service.Update(item); err != nil {
		templ.Handler(viewsPkg.Form(item, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/tags", http.StatusSeeOther)
}

func (c *TagController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
