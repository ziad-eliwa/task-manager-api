package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ziad-eliwa/task-manager-api/internal/middleware"
	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)


type UserHandler struct {
	InfoLogger    *log.Logger
	ErrorLogger    *log.Logger
	UserStore store.UserStore
}

func (uh * UserHandler)  HandleGetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username, err := middleware.GetUser(r)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.ErrorLogger.Printf("Get User from Context: %v", err)
		return	
	}

	retrievedUser, err := uh.UserStore.GetUserByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("Store GetUserByUserName: %v", err)
		return
	}

	uh.InfoLogger.Printf("The following user was retrieved %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": retrievedUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("WriteJSON: %v", err)
		return
	}
}

func (uh * UserHandler) HandleDeleteUserbyUsername(w http.ResponseWriter, r *http.Request) {
	username, err := middleware.GetUser(r)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.ErrorLogger.Printf("Get User from Context: %v", err)
		return	
	}

	deletedUser, err := uh.UserStore.DeleteUserByUsername(username)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("Store DeleteUserByUsername: %v", err)
		return
	}

	uh.InfoLogger.Printf("The following user was deleted %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": deletedUser})

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("WriteJSON: %v", err)
		return
	}
}

func (uh * UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
	username, err := middleware.GetUser(r)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
		uh.ErrorLogger.Printf("Get User from Context: %v", err)
		return	
	}

	user := &store.User{}
	err = json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Bad Request"})
		uh.ErrorLogger.Printf("Read User Struct from request: %v", err)
		return
	}

	if user.Username != username {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Username does not Match"})
		uh.ErrorLogger.Printf("Username Mismatch in the request")
		return
	}
	updatedUser, err := uh.UserStore.UpdateUserInfo(user)

	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("Store DeleteUserByUsername: %v", err)
		return
	}

	uh.InfoLogger.Printf("The following user was updated. %v", username)
	err = utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"user": updatedUser})
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
		uh.ErrorLogger.Printf("WriteJSON: %v", err)
		return
	}
}
