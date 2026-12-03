package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (app *AppConfig) routes() http.Handler {
	mux := chi.NewRouter()
	mux.Use(app.corsConfig())
	mux.Use(middleware.Heartbeat("/ping"))

	return mux
}
