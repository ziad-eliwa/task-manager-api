package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)

type UserHandler struct {
	Logger    *log.Logger
	UserStore store.UserStore
}

func (uh *UserHandler) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	createdUser := &store.User{}
	err := json.NewDecoder(r.Body).Decode(&createdUser)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.Logger.Printf("ERROR: Read User Struct from request: %v", err)
		return
	}

	createdUser, err = uh.UserStore.CreateUser(createdUser)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: CreateUser in UserStore: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: Added User Successfully %v", createdUser.Username)
	err = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Created User": createdUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Write JSON of new User: %v", err)
		return
	}
}

func (uh *UserHandler) HandleGetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.Logger.Printf("ERROR: ReadUserName from request: %v", err)
		return
	}

	retrievedUser, err := uh.UserStore.GetUserByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Store GetUserByUserName: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: The following user was retrieved %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": retrievedUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleDeleteUserbyUsername(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	deletedUser, err := uh.UserStore.DeleteUserByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Store DeleteUserByUsername: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: The following user was deleted %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": deletedUser})

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	user := &store.User{}
	err = json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.Logger.Printf("ERROR: Read User Struct from request: %v", err)
		return
	}

	if user.Username != username {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Username does not Match"})
		uh.Logger.Printf("ERROR: Username Mismatch in the request")
		return
	}
	updatedUser, err := uh.UserStore.UpdateUserInfo(user)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Store DeleteUserByUsername: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: The following user was updated. %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": updatedUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleGetAllTasksByUsername(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	Tasks, err := uh.UserStore.GetAllTaskByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: UserStore GetAllTaskByUsername: %v", err)
		return
	}

	uh.Logger.Printf("Tasks were shown for user %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"tasks": Tasks})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	taskID, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid TaskID"})
		uh.Logger.Printf("ERROR: ReadIDParam: %v", err)
		return
	}

	deletedTask, err := uh.UserStore.DeleteTaskbyID(int(taskID),username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Store DeleteTaskByID: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: The following task was deleted %v for user %v",taskID, username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": deletedTask})

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	newTask := &store.Task{}
	err = json.NewDecoder(r.Body).Decode(&newTask)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.Logger.Printf("ERROR: Read Task Struct from request: %v", err)
		return
	}

	createdTask, err := uh.UserStore.CreateTask(newTask,username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Create Task in UserStore: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: Added Task Successfully %v for User %v", createdTask.TaskID, username)
	err = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Created Task": createdTask})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Write JSON of new User: %v", err)
		return
	}
}

func (uh *UserHandler) HandleUpdateTask(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	newTask := &store.Task{}
	err = json.NewDecoder(r.Body).Decode(&newTask)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.Logger.Printf("ERROR: Read Task Struct from request: %v", err)
		return
	}

	updatedTask, err := uh.UserStore.UpdateTask(newTask,username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Update Task in UserStore: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: Updated Task Successfully %v for User %v", updatedTask.TaskID, username)
	err = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Update Task": updatedTask})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: Write JSON of new User: %v", err)
		return
	}
}

func (uh *UserHandler) HandleGetTaskByID(w http.ResponseWriter, r *http.Request) {
	taskID, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	Task, err := uh.UserStore.GetTaskByID(int(taskID), username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: UserStore GetAllTaskByUsername: %v", err)
		return
	}

	uh.Logger.Printf("SUCCESS: Task %v were shown for user %v", taskID, username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"task": Task})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}
