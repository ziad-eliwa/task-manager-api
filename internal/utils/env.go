package utils

import (
	"fmt"
	"os"
)

func GetConnectionString() string{
	var host,port,dbName string
	host = os.Getenv("HOST")
	dbName = os.Getenv("DBNAME")
	port = os.Getenv("PORT")
	connectionString := fmt.Sprintf("mongodb://%v:%v/%v?sslmode=disable",host,port,dbName)
	
	return connectionString
}