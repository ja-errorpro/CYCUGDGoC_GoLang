package main

import (
	"net/http"
)

// Handler bundles dependencies for the HTTP layer.
type Handler struct {
	Store Storage
}

func NewHandler(s Storage) *Handler {
	return &Handler{Store: s}
}

// TODO: implement five methods on *Handler, with signatures matching
// http.HandlerFunc. See README for HTTP/status semantics.
//
//   (h *Handler) Create(w, r)
//   (h *Handler) List(w, r)
//   (h *Handler) Get(w, r)
//   (h *Handler) Update(w, r)
//   (h *Handler) Delete(w, r)
//
// Helpers you'll want:
//   - writeJSON(w, status, body)
//   - parseID(r) -> (int, error)  via r.PathValue("id")
//   - decodeBody(r, &dst) -> error
//   - on ErrNotFound -> 404; on JSON / validation error -> 400

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	// TODO
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	// TODO
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	// TODO
}
