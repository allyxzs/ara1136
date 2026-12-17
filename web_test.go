package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1136"`) || !strings.Contains(rec.Body.String(), `"porta":11360`) {
		t.Fatal(rec.Body.String())
	}
}

func TestPageAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1136") {
		t.Fatal("page")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), `"urgency":"urgent_soon"`) {
		t.Fatal(rec.Body.String())
	}
}

func TestGuideAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	body := `{"symptoms":["sudden_loss"],"duration_days":0}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"emergency"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader(`{"symptoms":["nope"],"duration_days":1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("unknown symptom should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/guide", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET guide should 405")
	}
}
