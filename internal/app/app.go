package app

import (
	"log"
	"net/http"
	"os"

	"github.com/ziad-eliwa/task-manager-api/internal/api"
	"github.com/ziad-eliwa/task-manager-api/internal/middleware"
	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Application struct {
	Logger *log.Logger
	DB *mongo.Database
	UserHandler *api.UserHandler
	TaskHandler *api.TaskHandler
	AuthHandler *api.AuthHandler
	Middleware 	*middleware.UserMiddleware
}

func NewApplication() (*Application, error) {

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	
	mgDB ,err := store.OpenMongoDB()

	if err != nil {
		return nil, err
	}

	// Object Stores will be here
	userStore := &store.MongoDBUserStore{
		MgDB: mgDB,
	}
	taskStore := &store.MongoDBTaskStore{
		MgDB: mgDB,
	}


	// Handlers will be here
	userHandler := &api.UserHandler{
		Logger: logger,
		UserStore: userStore,
	}
	taskHandler := &api.TaskHandler{
		Logger: logger,
		TaskStore: taskStore,
	}
	authHandler := &api.AuthHandler{}

	// Middleware will be here

	app := &Application{
		Logger: logger,
		DB: mgDB,
		UserHandler: userHandler,
		TaskHandler: taskHandler,
		AuthHandler: authHandler,
	}

	return app, nil
}

func (app *Application) CheckHealth(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("CHECK HEALTH: status is available.")
}

func (app *Application) HandleUnknownURL(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("PAGE NOT FOUND: 404")
	utils.WriteJSON(w,http.StatusNotFound,utils.Envelope{"Error":"Page Not Found 404"})
}