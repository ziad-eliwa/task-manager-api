package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/ziad-eliwa/task-manager-api/internal/app"
)
func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/checkhealth",app.CheckHealth)

	// users
	r.Get("/users/{user}",app.UserHandler.HandleGetUserByUsername)
	r.Post("/users/",app.UserHandler.HandleCreateUser)
	r.Delete("/users/{user}",app.UserHandler.HandleDeleteUserbyUsername)
	r.Put("/users/{user}",app.UserHandler.HandleUpdateUser)
	return r	
}
