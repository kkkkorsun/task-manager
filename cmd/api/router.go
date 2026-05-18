package main

import (
	"net/http"

	"go-url-shortener/internal/http/handlers"

	"github.com/go-chi/chi/v5"
)

func newRouter(linkHandler *handlers.LinkHandler) http.Handler {
	router := chi.NewRouter()

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Post("/shorten", linkHandler.Create)
	router.Get("/links/{code}", linkHandler.GetByCode)
	router.Get("/{code}", linkHandler.Redirect)

	return router
}
