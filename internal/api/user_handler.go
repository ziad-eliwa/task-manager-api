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

func (uh * UserHandler)  HandleGetUserByUsername(w http.ResponseWriter, r *http.Request) {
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

func (uh * UserHandler) HandleDeleteUserbyUsername(w http.ResponseWriter, r *http.Request) {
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

func (uh * UserHandler) HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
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
