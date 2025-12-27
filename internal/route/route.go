package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/ziad-eliwa/task-manager-api/internal/app"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/checkhealth", app.CheckHealth)

	r.Route("/users", func(r chi.Router) {
		r.Post("/", app.UserHandler.HandleCreateUser)
		r.Route("/{user}", func(r chi.Router) {
			r.Get("/", app.UserHandler.HandleGetUserByUsername)
			r.Delete("/", app.UserHandler.HandleDeleteUserbyUsername)
			r.Put("/", app.UserHandler.HandleUpdateUser)

			r.Route("/tasks", func(r chi.Router) {
				r.Get("/", app.UserHandler.HandleGetAllTasksByUsername)
				r.Route("/{id}", func(r chi.Router) {
					r.Delete("/", app.UserHandler.HandleDeleteTaskByID)
					r.Post("/", app.UserHandler.HandleCreateTask)
					r.Put("/", app.UserHandler.HandleUpdateTasks)
				})
			})

			r.Route("/habit", func(r chi.Router) {

			})
		})
	})
	return r
}
