package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)

type TaskHandler struct {
	Logger    *log.Logger
	TaskStore store.TaskStore
}

func (th *TaskHandler) HandleGetAllTasksByUsername(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	Tasks, err := th.TaskStore.GetAllTaskByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: TaskStore GetAllTaskByUsername: %v", err)
		return
	}

	th.Logger.Printf("Tasks were shown for user %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"tasks": Tasks})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (th *TaskHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	taskID, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid TaskID"})
		th.Logger.Printf("ERROR: ReadIDParam: %v", err)
		return
	}

	deletedTask, err := th.TaskStore.DeleteTaskbyID(int(taskID),username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: Store DeleteTaskByID: %v", err)
		return
	}

	th.Logger.Printf("SUCCESS: The following task was deleted %v for user %v",taskID, username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": deletedTask})

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (th *TaskHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	newTask := &store.Task{}
	err = json.NewDecoder(r.Body).Decode(&newTask)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		th.Logger.Printf("ERROR: Read Task Struct from request: %v", err)
		return
	}

	createdTask, err := th.TaskStore.CreateTask(newTask,username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: Create Task in TaskStore: %v", err)
		return
	}

	th.Logger.Printf("SUCCESS: Added Task Successfully %v for User %v", createdTask.TaskID, username)
	err = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Created Task": createdTask})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: Write JSON of new User: %v", err)
		return
	}
}

func (th *TaskHandler) HandleUpdateTask(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	newTask := &store.Task{}
	err = json.NewDecoder(r.Body).Decode(&newTask)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		th.Logger.Printf("ERROR: Read Task Struct from request: %v", err)
		return
	}

	updatedTask, err := th.TaskStore.UpdateTask(newTask,username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: Update Task in TaskStore: %v", err)
		return
	}

	th.Logger.Printf("SUCCESS: Updated Task Successfully %v for User %v", updatedTask.TaskID, username)
	err = utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Created Task": updatedTask})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: Write JSON of new User: %v", err)
		return
	}
}
// Tasks 
func (th *TaskHandler) HandleGetTaskByID(w http.ResponseWriter, r *http.Request) {
	taskID, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}
	username, err := utils.ReadParamString(r, utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		th.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}

	Task, err := th.TaskStore.GetTaskByID(int(taskID), username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: TaskStore GetAllTaskByUsername: %v", err)
		return
	}

	th.Logger.Printf("SUCCESS: Task %v were shown for user %v", taskID, username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"task": Task})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		th.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}
