package main

import (
	"log"
	"net/http"
)

// TODO: implement a statusRecorder that wraps http.ResponseWriter to capture
// the status code so LoggingMiddleware can log it.

// LoggingMiddleware logs: METHOD PATH STATUS DURATION
func LoggingMiddleware(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: time.Now() before, time.Since after, wrap w, then next.ServeHTTP
		next.ServeHTTP(w, r)
	})
}

// RecoveryMiddleware turns panics into 500 responses.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: defer recover() ; on recover, write 500
		next.ServeHTTP(w, r)
	})
}
