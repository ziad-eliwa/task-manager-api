package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/ziad-eliwa/task-manager-api/internal/app"
)
func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/checkhealth",app.CheckHealth)
	return r	
}
