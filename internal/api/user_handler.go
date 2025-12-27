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
	username, err := utils.ReadParamString(r,utils.UsernameParam)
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

	utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": retrievedUser})
}

func (uh *UserHandler) HandleDeleteUserbyUsername(w http.ResponseWriter, r *http.Request) {

}
func (uh *UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {}
func (uh *UserHandler) HandleGetAllTasksByUsername(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w,http.StatusAccepted,utils.Envelope{"Result":"Hello"})
}
func (uh *UserHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request)        {}
func (uh *UserHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request)            {}
func (uh *UserHandler) HandleUpdateTask(w http.ResponseWriter, r *http.Request)           {}
func (uh *UserHandler) HandleGetTaskByID(w http.ResponseWriter, r *http.Request)           {}