package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/app"
	"github.com/ziad-eliwa/task-manager-api/internal/route"
)

func main(){
	var port int
	flag.IntVar(&port, "port", 8080, "GO Backend Server Port")
	flag.Parse()

	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}	
	
	r := route.SetupRoutes(app)

	server := http.Server{
		Addr: fmt.Sprintf(":%v",port),
		Handler: r,
		ReadTimeout: time.Second*30,
		IdleTimeout: time.Second*30,
		WriteTimeout: time.Minute,
	}
	defer app.DB.Client().Disconnect(context.TODO())
	
	app.Logger.Printf("RUNNING: Server is running on port %v",port)
	err = server.ListenAndServe()
	if err != nil {
		app.Logger.Fatalf("ERROR: Listen and Serve: %v", err)
	}
}
