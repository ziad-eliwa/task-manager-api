package store

import (
	"context"
	"fmt"
	"os"

	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func OpenMongoDB() (*mongo.Database, error) {
	clientOptions := options.Client().ApplyURI(utils.GetConnectionString())
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil, err 
	}

	err = client.Ping(context.TODO(),nil)

	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to the database...")
	dbName := os.Getenv("DBNAME")
	return client.Database(dbName),nil
}	