package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebEndpoints(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1488" || health["porta"] != float64(14880) {
		t.Fatalf("health: %v", health)
	}
	resp, _ = http.Post(srv.URL+"/api/atlas", "application/json",
		strings.NewReader(`[{"name":"X","country":"Y","year":2000,"field":"astronaut"}]`))
	var a Analysis
	json.NewDecoder(resp.Body).Decode(&a)
	if len(a.Items) != 1 || a.Items[0].Metric != "2000" {
		t.Fatalf("atlas: %+v", a)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 65536)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), `data-lang="pt"`) {
		t.Fatal("page must carry the language selector")
	}
}
