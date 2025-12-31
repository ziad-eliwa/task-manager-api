package api

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)

type AuthHandler struct {
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
	AuthService store.AuthService
}

type RegisterRequest struct {
	Username     string `json:"username"`
	EmailAddress string `json:"email_address"`
	FullName     string `json:"full_name"`
	Password     string `json:"password"`
}

type RegisterResponse struct {
	Username string `json:"username"`
	Status   bool   `json:"status"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	TokenString string `json:"token"`
}

func (ah *AuthHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid request payload"})
		ah.ErrorLogger.Printf("Json Decoder %v", err)
		return
	}

	if req.EmailAddress == "" || req.Password == "" || req.Username == "" || req.FullName == "" {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "All fields are required"})
		ah.ErrorLogger.Printf("Incomplete credentials")
		return
	}

	EmailMatchRegEx, _ := regexp.Compile(`[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}`)

	if EmailMatchRegEx.MatchString(req.EmailAddress) {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Email"})
		ah.ErrorLogger.Printf("Invalid Email")
		return
	}

	// UsernameRegEx, _ := regexp.Compile(`[0-9A-Za-z]{8,16}`)

	// if UsernameRegEx.MatchString(req.Username) {
	// 	utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Username"})
	// 	ah.ErrorLogger.Printf("Invalid Username")
	// 	return
	// }

	// PasswordRegEx, _ := regexp.Compile(`(?=.*?[A-Z])(?=.*?[a-z])(?=.*?[0-9])(?=.*?[#?!@$%^&*-]).{8,}`)

	// if PasswordRegEx.MatchString(req.Password) {
	// 	utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Password must meet requirements"})
	// 	ah.ErrorLogger.Printf("Invalid Username")
	// 	return
	// }

	user, err := ah.AuthService.Register(req.Username, req.FullName, req.EmailAddress, req.Password)

	if err != nil {
		if err == store.ErrUsernameInUser {
			utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Username Already in Use"})
			ah.ErrorLogger.Printf("Username Already in Use")
		} else {
			utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
			ah.ErrorLogger.Printf("Internal Server Error %v", err)
		}
		return
	}

	res := &RegisterResponse{
		Username: user.Username,
		Status:   true,
	}
	ah.InfoLogger.Printf("User Successfuly registered with username %v", res.Username)
	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"Register Response": res})
}

func (ah *AuthHandler) HandleLoginUser(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid request payload"})
		ah.ErrorLogger.Printf("Json Decoder %v", err)
		return
	}

	token, err := ah.AuthService.Login(req.Username, req.Password)

	if err != nil {
		if err == store.ErrInvalidCredentials {
			utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid Credentials"})
			ah.ErrorLogger.Printf("Invalid Credentials")
		} else {
			utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Internal Server Error"})
			ah.ErrorLogger.Printf("Internal Server Error %v", err)
		}
		return
	}
	utils.WriteJSON(w, http.StatusAccepted, utils.Envelope{"Login Response": LoginResponse{token}})
}
