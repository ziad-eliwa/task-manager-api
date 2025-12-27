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
		r.Route("/{username}", func(r chi.Router) {
			r.Get("/", app.UserHandler.HandleGetUserByUsername)
			r.Delete("/", app.UserHandler.HandleDeleteUserbyUsername)
			r.Put("/", app.UserHandler.HandleUpdateUser)

			r.Route("/tasks", func(r chi.Router) {
				r.Get("/", app.UserHandler.HandleGetAllTasksByUsername)
				r.Post("/", app.UserHandler.HandleCreateTask)

				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", app.UserHandler.HandleGetTaskByID)
					r.Delete("/", app.UserHandler.HandleDeleteTaskByID)
					r.Put("/", app.UserHandler.HandleUpdateTask)
				})
			})

			r.Route("/habits", func(r chi.Router) {
				// To Be implemented 
			})
		})
	})
	r.NotFound(app.HandleUnknownURL)
	return r
}


// TO DO List
/* 
	Implement Stores
	Implement Handlers
	Implement Middleware 
	Implement Authentication/Tokens and more
	Add Login/Register
	Implement Habit Tracker Store => Handlers => Routes
	Implement Docker Compose
	Implement Notifications Service
*/