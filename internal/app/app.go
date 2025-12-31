package app

import (
	"log"
	"net/http"

	"github.com/ziad-eliwa/task-manager-api/internal/api"
	"github.com/ziad-eliwa/task-manager-api/internal/middleware"
	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Application struct {
	InfoLogger *log.Logger
	ErrLogger *log.Logger
	DB *mongo.Database
	UserHandler *api.UserHandler
	TaskHandler *api.TaskHandler
	AuthHandler *api.AuthHandler
	Middleware 	*middleware.UserMiddleware
}

func NewApplication(infoLogger, errLogger*log.Logger) (*Application, error) {
	mgDB ,err := store.OpenMongoDB()

	if err != nil {
		return nil, err
	}
	
	secretKey,expiry := utils.GetJWTInfo()
	// Object Stores will be here
	userStore := &store.MongoDBUserStore{
		MgDB: mgDB,
	}
	taskStore := &store.MongoDBTaskStore{
		MgDB: mgDB,
	}
	authService := &store.AuthService {
		UserStore: userStore,
		AccessTokenTTL: expiry,
		JwtSecret: secretKey,
	}

	// Handlers will be here
	userHandler := &api.UserHandler{
		InfoLogger: infoLogger,
		ErrorLogger: errLogger,
		UserStore: userStore,
	}
	taskHandler := &api.TaskHandler{
		InfoLogger: infoLogger,
		ErrorLogger: errLogger,
		TaskStore: taskStore,
	}
	authHandler := &api.AuthHandler{
		InfoLogger: infoLogger,
		ErrorLogger: errLogger,
		AuthService: *authService,
	}

	// Middleware will be here

	Middleware := &middleware.UserMiddleware{
		UserStore: userStore,
		AuthService: authService,
		ErrLogger: errLogger,
	}

	app := &Application{
		InfoLogger: infoLogger,
		ErrLogger: errLogger,
		DB: mgDB,
		UserHandler: userHandler,
		TaskHandler: taskHandler,
		AuthHandler: authHandler,
		Middleware: Middleware,
	}

	return app, nil
}

func (app *Application) CheckHealth(w http.ResponseWriter, r *http.Request) {
	app.InfoLogger.Println("CHECK HEALTH: status is available.")
}

func (app *Application) HandleUnknownURL(w http.ResponseWriter, r *http.Request) {
	app.ErrLogger.Println("PAGE NOT FOUND: 404")
	utils.WriteJSON(w,http.StatusNotFound,utils.Envelope{"Error":"Page Not Found 404"})
}