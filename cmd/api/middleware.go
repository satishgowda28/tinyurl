package main

import (
	"net/http"

	"github.com/go-chi/cors"
)

func (app *AppConfig) corsConfig() func(next http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost"},
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}

// any other middleware will come here
