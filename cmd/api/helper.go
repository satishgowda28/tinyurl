package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrExpired):
		return http.StatusNotFound
	case errors.Is(err, ErrInvalidURL), errors.Is(err, ErrInvalidExpiry), errors.Is(err, ErrInvalidAlias), errors.Is(err, ErrInvalidPayload):
		return http.StatusBadRequest
	case errors.Is(err, ErrAliasTaken):
		return http.StatusConflict
	case errors.Is(err, ErrMaxSize):
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}

func readJson[T interface{}](r *http.Request, payload T) error {
	err := json.NewDecoder(r.Body).Decode(payload)
	if err != nil {
		var mxSize *http.MaxBytesError
		if errors.As(err, &mxSize) {
			return ErrMaxSize
		}
		return ErrInvalidPayload
	}
	return nil
}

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
	status := statusFor(errorMsg)
	if len(errorStatus) > 0 {
		status = errorStatus[0]
	}
	msg := errorMsg.Error()
	if status == http.StatusInternalServerError {
		msg = "Something went wrong"
	}
	payload := ResponsePayload{
		Error:   true,
		Message: msg,
	}
	return writeJson(w, status, payload)
}
