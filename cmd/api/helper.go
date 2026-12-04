package main

import (
	"encoding/json"
	"net/http"
)

func writeJson[T interface{}](w http.ResponseWriter, status int, data T) error {
	out, err := json.Marshal(data)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(out)

	return nil
}

func errorJson(w http.ResponseWriter, errorMsg error, errorStatus ...int) error {
	status := http.StatusBadRequest
	if len(errorStatus) > 0 {
		status = errorStatus[0]
	}
	payload := ResponsePayload{
		Error:   true,
		Message: errorMsg.Error(),
	}
	return writeJson(w, status, payload)
}
