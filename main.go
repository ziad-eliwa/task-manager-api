package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/app"
	"github.com/ziad-eliwa/task-manager-api/internal/route"
)

func main(){
	var port int
	flag.IntVar(&port, "port", 8080, "GO Backend Server Port")
	flag.Parse()


	infoLogger := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errLogger := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Llongfile)
	
	app, err := app.NewApplication(infoLogger,errLogger)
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
	
	app.InfoLogger.Printf("Server is running on port %v",port)
	err = server.ListenAndServe()
	app.ErrLogger.Fatalf("Listen and Serve: %v", err)
}
