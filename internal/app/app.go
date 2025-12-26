package app

import (
	"log"
	"net/http"
	"os"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Application struct {
	Logger *log.Logger
	DB *mongo.Database
}

func NewApplication() (*Application, error) {

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	
	mgDB ,err := store.OpenMongoDB()

	if err != nil {
		return nil, err
	}
	// Object Stores will be here

	// Handlers will be here

	// Middleware will be here

	app := &Application{
		Logger: logger,
		DB: mgDB,
	}

	return app, nil
}

func (app *Application) CheckHealth(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("CHECK HEALTH: status is available.")
}
