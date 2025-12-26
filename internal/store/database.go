package store

import (
	"context"
	"fmt"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func OpenMongoDB() (*mongo.Database, error) {
	URI := utils.GetConnectionString()
	clientOption := options.Client().ApplyURI(URI)

	clientOption.SetConnectTimeout(30*time.Second)
	clientOption.SetMaxConnIdleTime(30*time.Second)
	clientOption.SetMaxConnecting(5)

	client, err := mongo.Connect(clientOption)

	if err != nil {
		return nil, err
	}
	fmt.Println("Connected to Database...")

	err = client.Ping(context.TODO(), nil)

	if err != nil {
		return nil, err
	}
	return nil, nil
}
