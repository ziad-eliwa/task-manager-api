package api

import (
	"log"
	"net/http"
)

type AuthHandler struct {
	InfoLogger    *log.Logger
	ErrorLogger    *log.Logger
}

func (ah *AuthHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {

}

func (ah *AuthHandler) HandleLoginUser(w http.ResponseWriter, r *http.Request) {

}
