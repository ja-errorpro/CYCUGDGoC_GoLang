package main

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	// TODO: register the five routes
	return mux
}
