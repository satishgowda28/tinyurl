package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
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
	case errors.Is(err, ErrUnknownField):
		return "Unknown field", http.StatusBadRequest
	case errors.Is(err, ErrSingleJson):
		return "Body must contain only a single JSON object", http.StatusBadRequest
	default:
		return "Something went wrong", http.StatusInternalServerError
	}
}

func readJson[T interface{}](r *http.Request, payload T) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(payload)
	if err != nil {
		var mxSize *http.MaxBytesError
		if errors.As(err, &mxSize) {
			return ErrMaxSize
		}
		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			return fmt.Errorf("%w: %v", ErrUnknownField, err)
		}
		return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return ErrSingleJson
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
