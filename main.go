package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func parseWomen(body []byte) ([]Woman, error) {
	var arr []Woman
	if err := json.Unmarshal(body, &arr); err == nil {
		return arr, nil
	}
	var wrapped struct {
		Women []Woman `json:"women"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("invalid JSON: %v", err)
	}
	return wrapped.Women, nil
}

func printAnalysis(a Analysis) {
	fmt.Println(a.SummaryText)
	for _, e := range a.Entries {
		fmt.Printf("  %d  %-24s %-12s %s (%d years since)\n", e.Year, e.Name, e.Country, e.Field, e.YearsSince)
	}
}

func main() {
	args := []string{}
	asJSON := false
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--lang") {
			continue
		}
		if a == "--json" {
			asJSON = true
			continue
		}
		args = append(args, a)
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1488 1.0.0")
	case "demo":
		if asJSON {
			json.NewEncoder(os.Stdout).Encode(demo())
		} else {
			fmt.Println("ARA 1488 Women in Space Atlas — demo (fixed illustrative set, 2026)")
			printAnalysis(demo())
		}
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
	case "atlas":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1488 atlas <women.json> [--json]")
			os.Exit(2)
		}
		body, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		women, err := parseWomen(body)
		if err == nil {
			var a Analysis
			a, err = analyzeWomen(women)
			if err == nil {
				if asJSON {
					json.NewEncoder(os.Stdout).Encode(a)
				} else {
					printAnalysis(a)
				}
				return
			}
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	case "serve":
		fmt.Printf("ARA 1488 at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
