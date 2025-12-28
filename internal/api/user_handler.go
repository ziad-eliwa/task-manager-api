package api

import (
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

	uh.Logger.Printf("The following user was retrieved %v" ,username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": retrievedUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}

func (uh *UserHandler) HandleDeleteUserbyUsername(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleGetAllTasksByUsername(w http.ResponseWriter, r *http.Request) {
	username, err:= utils.ReadParamString(r,utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest,utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}
	
	Tasks ,err := uh.UserStore.GetAllTaskByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError,utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: UserStore GetAllTaskByUsername: %v", err)
		return
	}

	uh.Logger.Printf("Tasks were shown for user %v",username)
	err = utils.WriteJSON(w,http.StatusAccepted,utils.Envelope{"tasks":Tasks})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}
func (uh *UserHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleUpdateTask(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleGetTaskByID(w http.ResponseWriter, r *http.Request) {
	taskID, err:= utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest,utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}
	username, err:= utils.ReadParamString(r,utils.UsernameParam)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest,utils.Envelope{"error": "Invalid Username"})
		uh.Logger.Printf("ERROR: ReadParamString: %v", err)
		return
	}
	
	Task ,err := uh.UserStore.GetTaskByID(int(taskID), username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError,utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: UserStore GetAllTaskByUsername: %v", err)
		return
	}

	uh.Logger.Printf("Task %v were shown for user %v",taskID, username)
	err = utils.WriteJSON(w,http.StatusAccepted,utils.Envelope{"task":Task})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.Logger.Printf("ERROR: WriteJSON: %v", err)
		return
	}
}
