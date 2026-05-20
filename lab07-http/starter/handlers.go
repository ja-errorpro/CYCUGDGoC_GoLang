package main

import "net/http"

// TODO: pingHandler -> "pong\n"
func pingHandler(w http.ResponseWriter, r *http.Request) {
	// TODO
}

// TODO: helloHandler -> "Hello, <name>!\n" where name comes from ?name=... (default "world")
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// TODO
}

// TODO: userHandler -> "user id = <id>\n" where id is r.PathValue("id")
func userHandler(w http.ResponseWriter, r *http.Request) {
	// TODO
}
