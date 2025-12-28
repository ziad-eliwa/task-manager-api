package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Envelope map[string]interface{}

func WriteJSON(w http.ResponseWriter, status int, data Envelope) error {
	js, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}

	js = append(js, '\n')
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
	return nil
}

func ReadIDParam(r *http.Request) (int64, error) {
	idParam := chi.URLParam(r, "id")
	if idParam == "" {
		return 0, errors.New("invalid id parameter")
	}
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		return 0, errors.New("invalid id parameter type")
	}
	return id, nil
}

func ReadParamString(r *http.Request, param string) (string,error) {
	userName := chi.URLParam(r, param)
	if userName == "" {
		return "", fmt.Errorf("Invalid Param %v",param)
	}
	return userName,nil
}

/*
db.Users.UpdateOne(
	{username: "ziadeliwa"},
	{$pull : {
		tasks: {
			task_id: 1
		}
	}}
)


*/