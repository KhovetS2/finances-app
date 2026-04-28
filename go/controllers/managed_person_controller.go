package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"finances/models"
	"finances/services"
	viewsPkg "finances/views/managed_person"

	"github.com/a-h/templ"
)

type ManagedPersonController struct {
	Service *services.ManagedPersonService
}

func NewManagedPersonController(s *services.ManagedPersonService) *ManagedPersonController {
	return &ManagedPersonController{Service: s}
}

func (c *ManagedPersonController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /managed-persons", c.List)
	mux.HandleFunc("GET /managed-persons/new", c.New)
	mux.HandleFunc("GET /managed-persons/{id}/edit", c.Edit)
	mux.HandleFunc("POST /managed-persons", c.Create)
	mux.HandleFunc("PUT /managed-persons/{id}", c.Update)
	mux.HandleFunc("DELETE /managed-persons/{id}", c.Delete)
}

func (c *ManagedPersonController) List(w http.ResponseWriter, r *http.Request) {
	items, _ := c.Service.List()
	templ.Handler(viewsPkg.List(items)).ServeHTTP(w, r)
}

func (c *ManagedPersonController) New(w http.ResponseWriter, r *http.Request) {
	item := &models.ManagedPerson{}
	templ.Handler(viewsPkg.Form(item, false, "")).ServeHTTP(w, r)
}

func (c *ManagedPersonController) Edit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/managed-persons", http.StatusSeeOther)
		return
	}
	templ.Handler(viewsPkg.Form(item, true, "")).ServeHTTP(w, r)
}

func (c *ManagedPersonController) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	item := &models.ManagedPerson{
		Name:       r.FormValue("name"),
		EntityType: r.FormValue("entity_type"),
	}
	if bd := r.FormValue("birth_date"); bd != "" {
		item.BirthDate = &bd
	}
	if n := r.FormValue("notes"); n != "" {
		item.Notes = &n
	}
	if err := c.Service.Create(item); err != nil {
		templ.Handler(viewsPkg.Form(item, false, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/managed-persons", http.StatusSeeOther)
}

func (c *ManagedPersonController) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	item, err := c.Service.GetByID(uint(id))
	if err != nil {
		http.Redirect(w, r, "/managed-persons", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	item.Name = r.FormValue("name")
	item.EntityType = r.FormValue("entity_type")
	if bd := r.FormValue("birth_date"); bd != "" {
		item.BirthDate = &bd
	} else {
		item.BirthDate = nil
	}
	if n := r.FormValue("notes"); n != "" {
		item.Notes = &n
	} else {
		item.Notes = nil
	}
	if err := c.Service.Update(item); err != nil {
		templ.Handler(viewsPkg.Form(item, true, fmt.Sprintf("Erro: %v", err))).ServeHTTP(w, r)
		return
	}
	http.Redirect(w, r, "/managed-persons", http.StatusSeeOther)
}

func (c *ManagedPersonController) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	c.Service.Delete(uint(id))
	w.WriteHeader(http.StatusOK)
}
