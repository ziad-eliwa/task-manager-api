package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/pkg/hashing"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
	Username       string           `bson:"username" json:"username,omitempty"`
	HashedPassword hashing.Password `bson:"password" json:"-"`
	FullName       string           `bson:"full_name" json:"full_name,omitempty"`
	CreatedAt      string   `bson:"created_at" json:"created_at"`
	UpdatedAt      string   `bson:"updated_at" json:"updated_at"`
	EmailAddress   string           `bson:"email_address" json:"email_address,omitempty"`
	Tasks          []Task           `bson:"tasks" json:"tasks"`
}

type UserStore interface {
	// User Handlers
	GetUserByUsername(username string) (*User, error)
	CreateUser(user *User) (*User, error)
	DeleteUserByUsername(username string) (*User, error)
	UpdateUserInfo(user *User) (*User, error)
}

var AnonymousUser = &User{}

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
	user.CreatedAt = time.Now().Format(time.DateTime)
	user.UpdatedAt = time.Now().Format(time.DateTime)

	createdUser, err := mgDB.MgDB.Collection(utils.Usercollection).InsertOne(context.TODO(), user)

	if err != nil || createdUser.Acknowledged == false {
		return nil, err
	}


	return user, nil
}

func (mgDB *MongoDBUserStore) DeleteUserByUsername(username string) (*User, error) {
	filter := bson.D{
		{Key: "username", Value: username},
	}
	deletedUser := &User{}
	err := mgDB.MgDB.Collection(utils.Usercollection).FindOneAndDelete(context.TODO(), filter).Decode(&deletedUser)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No user was found with matching credentials: %v", err)
		}
		return nil, err
	}
	return deletedUser, nil
}

func (mgDB *MongoDBUserStore) UpdateUserInfo(user *User) (*User, error) {
	filter := bson.D{
		{Key: "username", Value: user.Username},
	}
	replacement, err := json.Marshal(user)

	if err != nil {
		return nil, err
	}

	updatedUser := &User{}
	options := options.FindOneAndReplace().SetReturnDocument(options.After)
	err = mgDB.MgDB.Collection(utils.Usercollection).FindOneAndReplace(context.TODO(), filter, replacement, options).Decode(&updatedUser)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No user was found with matching credentials: %v", err)
		}
		return nil, err
	}
	updatedUser.UpdatedAt = time.Now().Format(time.DateTime)
	return updatedUser, nil
}
