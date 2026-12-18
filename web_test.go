package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1556"`) || !strings.Contains(rec.Body.String(), `"porta":15560`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "83.8%") { t.Fatalf("demo %s", rec.Body.String()) }
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/track", strings.NewReader(`{"goal":100,"channels":[{"name":"x","signatures":50,"daily_rate":10}]}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "50.0%") { t.Fatalf("post %d %s", rec.Code, rec.Body.String()) }
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "data-lang") { t.Fatal("page") }
}
