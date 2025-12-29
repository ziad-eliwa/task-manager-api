package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ziad-eliwa/task-manager-api/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Task struct {
	TaskID      int       `bson:"task_id" json:"task_id"`
	TaskName    string    `bson:"task_name" json:"task_name"`
	Due_date    time.Time `bson:"due_date" json:"due_date"`
	Description string    `bson:"description" json:"description,omitempty"`
}


type TaskStore interface {
	// Task Handlers
	GetAllTaskByUsername(username string) ([]Task, error)
	DeleteTaskbyID(taskID int, username string) (*Task, error)
	GetTaskByID(taskID int, username string) (*Task, error)
	UpdateTask(task *Task, username string) (*Task, error)
	CreateTask(task *Task, username string) (*Task, error)
}

type MongoDBTaskStore struct {
	MgDB *mongo.Database
}


func (mgDB *MongoDBTaskStore) GetAllTaskByUsername(username string) ([]Task, error) { // Needs Editing
	filter := bson.D{
		{Key: "username", Value: username},
	}

	result := &User{}
	err := mgDB.MgDB.Collection(utils.Usercollection).FindOne(context.TODO(), filter).Decode(&result)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No user found matching these credentials, %v", err)
		}
		return nil, err
	}

	return result.Tasks, nil
}

func (mgDB *MongoDBTaskStore) DeleteTaskbyID(taskID int, username string) (*Task, error) {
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
	for _, task := range updatedUser.Tasks {
		if task.TaskID == taskID {
			return &task, nil
		}
	}
	return nil, errors.New("Task Not Found")
}

func (mgDB *MongoDBTaskStore) UpdateTask(task *Task, username string) (*Task, error) {
	taskjs, err := json.Marshal(task)

	if err != nil {
		return nil, err
	}

	filters := bson.D{
		{Key: "username", Value: username},
	}
	update := bson.D{
		{Key: "$pull", Value: bson.D{
			{Key: "tasks", Value: bson.D{
				{Key: "task_id", Value: task.TaskID}},
			},
		},
		},
		{
			Key: "$push", Value: bson.D{
				{Key: "tasks", Value: taskjs},
			},
		},
	}

	updatedUser := &User{}
	err = mgDB.MgDB.Collection(utils.Usercollection).FindOneAndUpdate(context.TODO(), filters, update).Decode(&updatedUser)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("No Document matching was found")
		}
		return nil, err
	}

	for _, t := range updatedUser.Tasks {
		if task.TaskID == t.TaskID {
			return &t, nil
		}
	}
	return nil, errors.New("Task Not Found")
}

func (mgDB *MongoDBTaskStore) GetTaskByID(taskID int, username string) (*Task, error) {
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

	res := &Task{}
	for cursor.Next(context.TODO()) {
		err := cursor.Decode(&res)
		if err != nil {
			return nil, err
		}
	}

	if res.TaskName != "" {
		res.TaskID = taskID
		return res, nil
	} else {
		return nil, fmt.Errorf("No Task was found with id %v", taskID)
	}
}

func (mgDB *MongoDBTaskStore) CreateTask(task *Task, username string) (*Task, error) {
	taskjs, err := json.Marshal(task)

	if err != nil {
		return nil, err
	}

	filters := bson.D{
		{Key: username, Value: username},
	}

	updates := bson.D{
		{Key: "$push", Value: bson.D{
			{Key: "tasks", Value: taskjs},
		}},
	}

	result, err := mgDB.MgDB.Collection(utils.Usercollection).UpdateOne(context.TODO(), filters, updates)
	if err != nil {
		if result.MatchedCount == 0 || result.Acknowledged == false {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return task, nil
}