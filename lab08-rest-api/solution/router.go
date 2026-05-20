package main

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", h.Create)
	mux.HandleFunc("GET /todos", h.List)
	mux.HandleFunc("GET /todos/{id}", h.Get)
	mux.HandleFunc("PUT /todos/{id}", h.Update)
	mux.HandleFunc("DELETE /todos/{id}", h.Delete)
	return mux
}
