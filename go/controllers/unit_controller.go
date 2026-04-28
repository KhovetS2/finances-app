package controllers

import (
	"net/http"

	"finances/services"
	viewsPkg "finances/views/unit"

	"github.com/a-h/templ"
)

type UnitController struct {
	Service *services.UnitService
}

func NewUnitController(s *services.UnitService) *UnitController {
	return &UnitController{Service: s}
}

func (c *UnitController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /units", c.List)
}

func (c *UnitController) List(w http.ResponseWriter, r *http.Request) {
	groups, _ := c.Service.ListGroups()
	templ.Handler(viewsPkg.List(groups)).ServeHTTP(w, r)
}
