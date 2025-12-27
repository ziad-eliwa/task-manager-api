package store

import (
	"context"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type User struct {
	Username       string    `bson:"username" json:"username,omitempty"`
	HashedPassword string    `bson:"password" json:"-"`
	FullName       string    `bson:"full_name" json:"full_name,omitempty"`
	CreatedAt      time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time `bson:"updated_at" json:"updated_at"`
	EmailAddress   string    `bson:"email_address" json:"email_address,omitempty"`
	Tasks          []any     `bson:"tasks" json:"tasks,omitempty"`
}

type UserStore interface {
	GetUserByUsername(username string) (*User, error)
	CreateUser(user *User) (*User, error)
	DeleteUserByUsername(username string) error
	UpdateUserInfo(user *User) error
}

type MongoDBUserStore struct {
	MgDB *mongo.Database
}

func (mgDB *MongoDBUserStore) GetUserByUsername(username string) (*User, error) {
	filter := bson.D{
		{Key: "username", Value: username},
	}

	result := &User{}
	err := mgDB.MgDB.Collection(utils.Usercollection).FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		} else {
			return nil, err
		}
	}

	return result, nil
}

func (mgDB *MongoDBUserStore) CreateUser(user *User) (*User, error) {
	return nil, nil
}

func (mgDB *MongoDBUserStore) DeleteUserByUsername(username string) error {
	return nil
}

func (mgDB *MongoDBUserStore) UpdateUserInfo(user *User) error {
	return nil
}

// TO DO List
/*
	1- Implement These Store Functions
	2- Implement These User Handlers
*/
