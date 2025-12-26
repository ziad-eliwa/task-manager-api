package main

import (
	"net/http"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/app"
	"github.com/ziad-eliwa/task-manager-api/internal/route"
)

func main(){
	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}	
	
	r := route.SetupRoutes(app)

	server := http.Server{
		Addr: ":8080",
		Handler: r,
		ReadTimeout: time.Second*30,
		IdleTimeout: time.Second*30,
		WriteTimeout: time.Minute,
	}

	err = server.ListenAndServe()
	if err != nil {
		app.Logger.Printf("ERROR: Listen and Serve: %v", err)
	}
}
