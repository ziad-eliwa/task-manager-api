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
	GetAllTaskByUsername(username string) (any, error)
	DeleteTaskbyID(taskID int, username string) (*User, error)
	GetTaskByID(taskID int, username string) (any, error)
	UpdateTask(user *User) (*User, error)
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

	return updatedUser, nil
}

func (mgDB *MongoDBUserStore) GetAllTaskByUsername(username string) (any, error) {
	filter := bson.D{
		{Key: "username", Value: username},
	}
	projections := bson.D{
		{Key: "_id", Value: 0},
		{Key: "tasks", Value: 1},
	}
	opts := options.FindOne().SetProjection(projections)
	var result any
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
	filters := bson.D{
		{Key: "username", Value: username},
	}
	update := bson.D{
		{Key: "$pull", Value: bson.D{
			{Key: "tasks", Value: bson.D{
				{Key: "task_id", Value: taskID}},
			},
		},
		}}

	updatedUser := &User{}

	err := mgDB.MgDB.Collection(utils.Usercollection).FindOneAndUpdate(context.TODO(), filters, update).Decode(&updatedUser)

	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}

func (mgDB *MongoDBUserStore) UpdateTask(user *User) (*User, error) {
	filters := bson.D{
		{Key: "username", Value: user.Username},
	}
	
	replacement, err := json.Marshal(user)
	
	if err != nil {
		return nil, err
	}

	options := options.FindOneAndReplace().SetReturnDocument(options.After)

	updatedUser := &User{}

	err = mgDB.MgDB.Collection(utils.Usercollection).FindOneAndReplace(context.TODO(), filters, replacement, options).Decode(&updatedUser)

	if err != nil {
		return nil, err
	}

	return updatedUser, err
}

func (mgDB *MongoDBUserStore) GetTaskByID(taskID int, username string) (any, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"username": username}}},
		{{Key: "$unwind", Value: "$tasks"}},
		{{Key: "$match", Value: bson.M{"tasks.task_id": taskID}}},
		{{
			Key: "$project", Value: bson.D{
				{Key: "_id", Value: 0},
				{Key: "task_name", Value: "$tasks.task_name"},
				{Key: "due_date", Value: "$tasks.due_date"},
				{Key: "description", Value: "$tasks.description"},
			},
		}},
	}

	cursor, err := mgDB.MgDB.Collection(utils.Usercollection).Aggregate(context.TODO(), pipeline)

	if err != nil {
		return nil, err
	}

	var res any

	for cursor.Next(context.TODO()) {
		err := cursor.Decode(&res)
		if err != nil {
			return nil, err
		}
	}
	if res == "" {
		return nil, fmt.Errorf("No Tasks in here")
	}
	return res, nil
}
