package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newTestServer() http.Handler {
	return NewRouter(NewHandler(NewMemStorage()))
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestCRUDFlow(t *testing.T) {
	srv := newTestServer()

	rec := do(srv, "POST", "/todos", `{"title":"learn Go"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	var created Todo
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ID == 0 || created.Title != "learn Go" || created.Done {
		t.Fatalf("created = %+v", created)
	}

	rec = do(srv, "GET", "/todos", "")
	if rec.Code != 200 {
		t.Fatalf("list status = %d", rec.Code)
	}
	var list []Todo
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("list len = %d, want 1", len(list))
	}

	updateBody, _ := json.Marshal(Todo{Title: "learn Go", Done: true})
	rec = do(srv, "PUT", "/todos/1", string(updateBody))
	if rec.Code != 200 {
		t.Fatalf("update status = %d", rec.Code)
	}
	var updated Todo
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if !updated.Done {
		t.Fatalf("expected Done=true, got %+v", updated)
	}

	rec = do(srv, "DELETE", "/todos/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", rec.Code)
	}

	rec = do(srv, "GET", "/todos/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want 404", rec.Code)
	}
}

func TestValidation(t *testing.T) {
	srv := newTestServer()

	rec := do(srv, "POST", "/todos", `{"title":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("empty title status = %d, want 400", rec.Code)
	}

	rec = do(srv, "POST", "/todos", `{"title":`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad json status = %d, want 400", rec.Code)
	}

	rec = do(srv, "GET", "/todos/999", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing id status = %d, want 404", rec.Code)
	}
}

func TestConcurrentCreate(t *testing.T) {
	srv := newTestServer()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := bytes.NewBufferString(`{"title":"x"}`)
			req := httptest.NewRequest("POST", "/todos", body)
			srv.ServeHTTP(httptest.NewRecorder(), req)
		}(i)
	}
	wg.Wait()

	rec := do(srv, "GET", "/todos", "")
	var list []Todo
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 100 {
		t.Errorf("after 100 concurrent creates, list len = %d (lost writes)", len(list))
	}
}
