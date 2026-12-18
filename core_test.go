package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	a := demo()
	if a.Summary["count"] != 9 || a.Summary["earliest"] != "Katherine Johnson" {
		t.Fatalf("unexpected summary: %v", a.Summary)
	}
	if a.Entries[1].Name != "Valentina Tereshkova" || a.Entries[1].YearsSince != 63 {
		t.Fatalf("unexpected second entry: %+v", a.Entries[1])
	}
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), "women in space") {
		t.Fatal("chart must be deterministic")
	}
}

func TestValidation(t *testing.T) {
	if _, err := analyzeWomen(nil); err == nil {
		t.Fatal("empty input must fail")
	}
	if _, err := analyzeWomen([]Woman{{Name: "X", Country: "Y", Year: 1800, Field: "z"}}); err == nil {
		t.Fatal("year out of range must fail")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(paginaHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("missing selector %s", lang)
		}
	}
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});\nlet lang`).FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("I18N dictionary not found")
	}
	for _, key := range []string{"title", "subtitle", "hero", "demoBtn", "analyzeBtn", "results", "localNote", "footer"} {
		if c := strings.Count(m[1], `"`+key+`":`); c != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", key, c)
		}
	}
	if !strings.Contains(paginaHTML, "localStorage.getItem('ara1488-lang')||'en'") {
		t.Fatal("saved preference with English default required")
	}
	en, _ := os.ReadFile("README.md")
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README.md must link PT and ES")
	}
	for _, r := range []string{string(en), string(pt), string(es)} {
		if !strings.Contains(r, "assets/demo.gif") || !strings.Contains(r, "127.0.0.1:14880") {
			t.Fatal("each README needs demo.gif and local address")
		}
	}
}
