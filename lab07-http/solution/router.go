package main

import "net/http"

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", pingHandler)
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("GET /users/{id}", userHandler)
	return mux
}
