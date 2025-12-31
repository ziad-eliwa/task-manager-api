package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/ziad-eliwa/task-manager-api/internal/app"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()
	// r.Use(app.Middleware.SecureHeader)
	r.Get("/checkhealth", app.CheckHealth)
	r.Post("/register", app.AuthHandler.HandleRegisterUser)
	r.Post("/login", app.AuthHandler.HandleLoginUser)
	
	r.Group(func(r chi.Router) {
		r.Use(app.Middleware.Authenticate)

		r.Route("/{username}", func(r chi.Router) {
			r.Get("/", app.Middleware.RequireUser(app.UserHandler.HandleGetUserByUsername))
			r.Delete("/", app.Middleware.RequireUser(app.UserHandler.HandleDeleteUserbyUsername)) // Delete All tokens
			r.Put("/", app.Middleware.RequireUser(app.UserHandler.HandleUpdateUser))
		})

		r.Route("/tasks", func(r chi.Router) { // Protected
			r.Get("/", app.Middleware.RequireUser(app.TaskHandler.HandleGetAllTasksByUsername))
			r.Post("/", app.Middleware.RequireUser(app.TaskHandler.HandleCreateTask))
	
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", app.Middleware.RequireUser(app.TaskHandler.HandleGetTaskByID))
				r.Delete("/", app.Middleware.RequireUser(app.TaskHandler.HandleDeleteTaskByID))
				r.Put("/", app.Middleware.RequireUser(app.TaskHandler.HandleUpdateTask))
			})
		})
	
		r.Route("/habits", func(r chi.Router) { // Protected
			// To Be implemented
		})
	})

	r.NotFound(app.HandleUnknownURL)
	return r
}