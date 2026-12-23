package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func statusFor(err error) (string, int) {
	var pe *PublicError
	if errors.As(err, &pe) {
		return pe.Msg, pe.Status
	}
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrExpired):
		return "Alias not found", http.StatusNotFound
	case errors.Is(err, ErrInvalidURL):
		return "Invalid URL", http.StatusBadRequest
	case errors.Is(err, ErrInvalidExpiry):
		return "Invalid Expiry", http.StatusBadRequest
	case errors.Is(err, ErrInvalidAlias):
		return "Invalid Alias", http.StatusBadRequest
	case errors.Is(err, ErrInvalidPayload):
		return "Invalid Payload", http.StatusBadRequest
	case errors.Is(err, ErrAliasTaken):
		return "Alias already in use", http.StatusConflict
	case errors.Is(err, ErrMaxSize):
		return "Max size payload", http.StatusRequestEntityTooLarge
	default:
		return "Something went wrong", http.StatusInternalServerError
	}
}

func readJson[T interface{}](r *http.Request, payload T) error {
	err := json.NewDecoder(r.Body).Decode(payload)
	if err != nil {
		var mxSize *http.MaxBytesError
		if errors.As(err, &mxSize) {
			return ErrMaxSize
		}
		return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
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

func errorJson(w http.ResponseWriter, errorMsg error) error {
	msg, status := statusFor(errorMsg)

	payload := ResponsePayload{
		Error:   true,
		Message: msg,
	}
	return writeJson(w, status, payload)
}
