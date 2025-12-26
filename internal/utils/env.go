package utils

import (
	"fmt"
	"os"
)

func GetConnectionString() string {
	var username, password, host, port, dbName string
	username = os.Getenv("MONGODB_USERNAME")
	password = os.Getenv("MONGODB_PASSWORD")
	host = os.Getenv("HOST")
	dbName = os.Getenv("DBNAME")
	port = os.Getenv("PORT")
	connectionString := fmt.Sprintf("mongodb://%v:%v@%v:%v/%v?sslmode=disable", username, password, host, port, dbName)
	fmt.Println(connectionString)
	return connectionString
}
