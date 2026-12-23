package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

func (app *AppConfig) routes() http.Handler {
	mux := chi.NewRouter()
	mux.Use(app.corsConfig())
	mux.Use(middleware.Logger)
	mux.Use(middleware.Heartbeat("/ping"))
	mux.Use(middleware.ClientIPFromRemoteAddr)

	handlers := app.container()
	mux.Mount("/api", app.apiRoutes(handlers))
	mux.With(middleware.ClientIPFromRemoteAddr).Get("/{short_code}", handlers.handleGetUrl)

	return mux
}

func (app *AppConfig) apiRoutes(handlers *URLShortnerHandler) http.Handler {
	mux := chi.NewRouter()
	mux.Use(httprate.LimitBy(2, time.Minute, func(r *http.Request) (string, error) {
		return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
	}))
	mux.Use(httprate.LimitBy(10, time.Hour, func(r *http.Request) (string, error) {
		return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
	}))
	mux.Use(middleware.RequestSize(1024 * 1024))

	mux.Post("/shorten", handlers.handleShortenUrl)
	/* show the analytics */

	return mux
}

func (app *AppConfig) container() *URLShortnerHandler {
	shortnerRepo := NewRepository(app.DB, app.Redis)

	shortnerService := NewShortnerService(shortnerRepo, app.InfoLog, app.ErrorLog)

	shortnerHandler := NewShortnerHandler(shortnerService, app.InfoLog, app.ErrorLog)

	return shortnerHandler
}
