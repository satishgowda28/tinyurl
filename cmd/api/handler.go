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
		h.ErrorLog.Println(err)
		errorJson(w, errors.New("Payload is not valid format"))
		return
	}

	urlData, err := h.Service.shortenService(r.Context(), rqstPayload)
	if err != nil {
		h.ErrorLog.Println(err)
		errorJson(w, errors.New("could not shorten url"), http.StatusInternalServerError)
		return
	}

	payload := ResponsePayload{
		Error:   false,
		Message: "",
		Data: URLShortenResponse{
			ShortURL:   "",
			ShortCode:  urlData.ShortCode,
			OrginalURL: urlData.OriginalUrl,
			ExpireAt:   urlData.ExpiresAt.Time,
			CreatedAt:  urlData.CreatedAt.Time,
		},
	}

	writeJson(w, http.StatusCreated, payload)

}
