package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux(10180).ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1018" || body["porta"] != float64(10180) {
		t.Fatalf("health body: %v", body)
	}
}

func TestDemoAndAssessAPI(t *testing.T) {
	mux := novoMux(10180)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=pt", nil))
	var a Assessment
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.Lang != "pt" || len(a.Hazards) != 4 {
		t.Fatalf("demo api: %v %+v", err, a)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/assess",
		strings.NewReader(`{"heat_c":27,"rain_mm_24h":4,"wind_kmh":18,"dry_days":3,"vulnerable_pct":12,"drainage":"good","lang":"es"}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.Level != "green" || a.Lang != "es" {
		t.Fatalf("assess api: %v %+v", err, a)
	}
	// invalid input -> 400
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader(`{"heat_c":999}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
}

func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux(10180).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1018") {
		t.Fatalf("page: %d", rec.Code)
	}
}
