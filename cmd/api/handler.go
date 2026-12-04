package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

func handleShortenUrl(w http.ResponseWriter, r *http.Request) {
	var rqstPayload RequestPayload
	err := json.NewDecoder(r.Body).Decode(&rqstPayload)
	if err != nil {
		errorJson(w, errors.New("Payload is not valid format"))
		return
	}

}
