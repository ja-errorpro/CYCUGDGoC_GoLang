package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

func do(h http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPing(t *testing.T) {
	rec := do(NewRouter(), "GET", "/ping")
	if rec.Code != 200 || rec.Body.String() != "pong\n" {
		t.Errorf("got status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestHello(t *testing.T) {
	rec := do(NewRouter(), "GET", "/hello")
	if rec.Body.String() != "Hello, world!\n" {
		t.Errorf("default name: got %q", rec.Body.String())
	}
	rec = do(NewRouter(), "GET", "/hello?name=Alice")
	if rec.Body.String() != "Hello, Alice!\n" {
		t.Errorf("with name: got %q", rec.Body.String())
	}
}

func TestUser(t *testing.T) {
	rec := do(NewRouter(), "GET", "/users/42")
	if rec.Body.String() != "user id = 42\n" {
		t.Errorf("got %q", rec.Body.String())
	}
}

func TestRecovery(t *testing.T) {
	panicHandler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	h := RecoveryMiddleware(panicHandler)
	rec := do(h, "GET", "/")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	h := LoggingMiddleware(logger, NewRouter())
	_ = do(h, "GET", "/ping")
	if buf.Len() == 0 {
		t.Errorf("logger produced no output")
	}
}
