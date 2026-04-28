package controllers

import (
	"net/http"
	"strconv"

	"finances/services"
	"finances/views"

	"github.com/a-h/templ"
)

type DashboardController struct {
	Service       *services.DashboardService
	PersonService *services.ManagedPersonService
}

func NewDashboardController(ds *services.DashboardService, ps *services.ManagedPersonService) *DashboardController {
	return &DashboardController{Service: ds, PersonService: ps}
}

func (c *DashboardController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", c.Dashboard)
}

func (c *DashboardController) Dashboard(w http.ResponseWriter, r *http.Request) {
	var personID *uint
	if pidStr := r.URL.Query().Get("person_id"); pidStr != "" {
		if pid, err := strconv.ParseUint(pidStr, 10, 64); err == nil {
			p := uint(pid)
			personID = &p
		}
	}

	persons, _ := c.PersonService.List()
	data, _ := c.Service.GetDashboardData(personID)

	var selectedPersonID uint
	if personID != nil {
		selectedPersonID = *personID
	}

	templ.Handler(views.Home(data, persons, selectedPersonID)).ServeHTTP(w, r)
}
