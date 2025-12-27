package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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
	DeleteUserByUsername(username string) (*User, error)
	UpdateUserInfo(user *User) (*User, error)
	GetAllTaskByUsername(username string) (*User, error)
	DeleteTaskbyID(taskID int, username string) (*User, error)
	GetTaskByID(taskID int, username string) (*User, error)
	UpdateTask(taskID int, username string) (*User, error)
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
	js, err := json.Marshal(user)

	if err != nil {
		return nil, err
	}

	createdUser, err := mgDB.MgDB.Collection(utils.Usercollection).InsertOne(context.TODO(), js)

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
	updatedUser := &User{}
	err = mgDB.MgDB.Collection(utils.Usercollection).FindOneAndReplace(context.TODO(), filter, replacement).Decode(&updatedUser)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No user was found with matching credentials: %v", err)
		}
		return nil, err
	}

	return updatedUser, nil
}

func (mgDB *MongoDBUserStore) GetAllTaskByUsername(username string) (*User, error) {
	filter := bson.D{
		{Key: "username", Value: username},
	}
	projections := bson.D{
		{Key: "tasks", Value: 1},
	}
	opts := options.FindOne().SetProjection(projections)
	result := &User{}
	err := mgDB.MgDB.Collection(utils.Usercollection).FindOne(context.TODO(), filter, opts).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No user found matching these credentials, %v", err)
		}
		return nil, err
	}
	return result, nil
}

func (mgDB *MongoDBUserStore) DeleteTaskbyID(taskID int, username string) (*User, error) {
	return nil, nil
}

func (mgDB *MongoDBUserStore) UpdateTask(taskID int, username string) (*User, error) {
	return nil, nil
}

func (mgDB *MongoDBUserStore) GetTaskByID(taskID int, username string) (*User, error) {
	return nil, nil
}
