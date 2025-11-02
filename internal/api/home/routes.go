package home

import (
	"github.com/Art0r/golang_api_template/internal/api/middlewares"
	"github.com/gorilla/mux"
)

func SetHomeRoutes(r *mux.Router) {
	homeRoutes := r.PathPrefix("/home").Subrouter()
	homeRoutes.HandleFunc("", IndexHandler)
	homeRoutes.Use(middlewares.DefaultMiddleware)
}
