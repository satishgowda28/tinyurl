package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type URLShortnerHandler struct {
	Service  *URLShortnerService
	InfoLog  *log.Logger
	ErrorLog *log.Logger
}

func NewShortnerHandler(service *URLShortnerService, infoLog, errLog *log.Logger) *URLShortnerHandler {
	return &URLShortnerHandler{
		Service:  service,
		InfoLog:  infoLog,
		ErrorLog: errLog,
	}
}

func (h *URLShortnerHandler) handleShortenUrl(w http.ResponseWriter, r *http.Request) {
	var rqstPayload RequestPayload
	err := json.NewDecoder(r.Body).Decode(&rqstPayload)
	if err != nil {
		errorJson(w, errors.New("Payload is not valid format"))
		return
	}

}
