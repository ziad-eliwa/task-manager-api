package app

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Application struct {
	Logger *log.Logger
	DB     *mongo.Database
}

func NewApplication() (*Application, error) {
	mgDB, err := store.OpenMongoDB()
	if err != nil {
		return nil, err
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// Object Stores will be here

	// Handlers will be here

	// Middleware will be here

	app := &Application{
		Logger: logger,
		DB:     mgDB,
	}

	return app, err
}

func (app *Application) CheckHealth(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("CHECK HEALTH: status is available.")
}
