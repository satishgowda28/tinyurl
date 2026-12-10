package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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
		switch {
		case errors.Is(err, ErrInvalidURL), errors.Is(err, ErrInvalidExpiry):
			errorJson(w, err)
		case errors.Is(err, ErrAliasTaken):
			errorJson(w, err, http.StatusConflict)
		default:
			errorJson(w, errors.New("could not shorten url"), http.StatusInternalServerError)
		}

		return
	}

	payload := ResponsePayload{
		Error:   false,
		Message: "",
		Data: URLShortenResponse{
			ShortURL:   fmt.Sprintf("http://localhost:8080/%s", urlData.ShortCode),
			ShortCode:  urlData.ShortCode,
			OrginalURL: urlData.OriginalUrl,
			ExpireAt:   urlData.ExpiresAt.Time,
			CreatedAt:  urlData.CreatedAt.Time,
		},
	}

	writeJson(w, http.StatusCreated, payload)

}

func (h *URLShortnerHandler) handleGetUrl(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "short_code")
	shortCode = strings.TrimSpace(shortCode)

	urlValue, err := h.Service.getURlValue(r.Context(), shortCode)
	if err != nil {
		h.ErrorLog.Println(err)
		switch {
		case errors.Is(err, ErrInvalidAlias):
			errorJson(w, err, http.StatusBadRequest)
		case errors.Is(err, ErrExpired), errors.Is(err, ErrNotFound):
			errorJson(w, err, http.StatusNotFound)
		default:
			errorJson(w, errors.New("something went wrong"), http.StatusInternalServerError)
		}
		return
	}
	clientIP := middleware.GetClientIP(r.Context())
	userAgent := r.UserAgent()
	referrer := r.Referer()
	err = h.Service.handleClickEvent(r.Context(), EventData{
		ShortCode: shortCode,
		IpAddress: clientIP,
		UserAgent: userAgent,
		Referrer:  referrer,
	})
	if err != nil {
		h.ErrorLog.Printf("\nHANDLER: Issue iserting event data: %v", err)
	}

	http.Redirect(w, r, urlValue, http.StatusFound)

}
