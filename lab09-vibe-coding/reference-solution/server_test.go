package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newTestServer() http.Handler {
	return NewServer(NewMemStore()).Routes()
}

func TestShorten_Success(t *testing.T) {
	h := newTestServer()
	req := httptest.NewRequest("POST", "/api/shorten",
		strings.NewReader(`{"url":"https://example.com/abc"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	var out shortenResp
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if len(out.Code) != codeLen {
		t.Errorf("code length = %d, want %d", len(out.Code), codeLen)
	}
	if !strings.HasSuffix(out.ShortURL, "/"+out.Code) {
		t.Errorf("short_url = %q, want suffix /%s", out.ShortURL, out.Code)
	}
}

func TestShorten_RejectsInvalidURL(t *testing.T) {
	cases := []string{
		`{"url":""}`,
		`{"url":"not a url"}`,
		`{"url":"ftp://example.com"}`,
		`{"url":`,
	}
	for _, body := range cases {
		req := httptest.NewRequest("POST", "/api/shorten", strings.NewReader(body))
		rec := httptest.NewRecorder()
		newTestServer().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body=%q -> status %d, want 400", body, rec.Code)
		}
	}
}

func TestRedirect_Flow(t *testing.T) {
	h := newTestServer()

	req := httptest.NewRequest("POST", "/api/shorten",
		strings.NewReader(`{"url":"https://example.com/target"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out shortenResp
	_ = json.Unmarshal(rec.Body.Bytes(), &out)

	req = httptest.NewRequest("GET", "/"+out.Code, nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("redirect status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://example.com/target" {
		t.Errorf("Location = %q", loc)
	}
}

func TestRedirect_NotFound(t *testing.T) {
	req := httptest.NewRequest("GET", "/nope12", nil)
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestConcurrentShorten(t *testing.T) {
	h := newTestServer()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("POST", "/api/shorten",
				strings.NewReader(`{"url":"https://example.com"}`))
			h.ServeHTTP(httptest.NewRecorder(), req)
		}()
	}
	wg.Wait()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/links", nil))
	var links []Link
	_ = json.Unmarshal(rec.Body.Bytes(), &links)
	if len(links) != 100 {
		t.Errorf("len(links) = %d, want 100 (lost writes?)", len(links))
	}
}
