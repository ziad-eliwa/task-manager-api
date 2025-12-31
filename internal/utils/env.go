package utils

import (
	"fmt"
	"os"
	"time"
)

func GetConnectionString() string {
	var host, port, dbName string
	host = os.Getenv("HOST")
	dbName = os.Getenv("DBNAME")
	port = os.Getenv("DBPORT")
	connectionString := fmt.Sprintf("mongodb://%v:%v/%v?sslmode=disable", host, port, dbName)

	return connectionString
}

func GetJWTInfo() (string, time.Duration) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	// AccessTokenExpiry := os.Getenv("ACCESS_TOKEN_EXPIRY")
	ExpiryTime := 15*time.Minute
	return secretKey, ExpiryTime
}
