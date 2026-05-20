package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	handler := LoggingMiddleware(logger, RecoveryMiddleware(NewRouter()))
	logger.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		logger.Fatal(err)
	}
}
