package main

import (
	"fmt"
	"sort"
	"strings"
)

const referenceYear = 2026

type Woman struct {
	Name    string `json:"name"`
	Country string `json:"country"`
	Year    int    `json:"year"`
	Field   string `json:"field"`
}

type Entry struct {
	Woman
	YearsSince int `json:"yearsSince"`
	Decade     int `json:"decade"`
}

type Item struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Metric   string `json:"metric"`
	Detail   string `json:"detail"`
}

type Analysis struct {
	Summary     map[string]any `json:"summary"`
	Entries     []Entry        `json:"entries"`
	Items       []Item         `json:"items"`
	SummaryText string         `json:"summaryText"`
}

func analyzeWomen(input []Woman) (Analysis, error) {
	if len(input) == 0 {
		return Analysis{}, fmt.Errorf("expected a non-empty array of women")
	}
	entries := make([]Entry, 0, len(input))
	decades := map[int]int{}
	countries := map[string]bool{}
	for i, w := range input {
		if strings.TrimSpace(w.Name) == "" || strings.TrimSpace(w.Country) == "" || strings.TrimSpace(w.Field) == "" {
			return Analysis{}, fmt.Errorf("entry %d: name, country and field are required", i)
		}
		if w.Year < 1900 || w.Year > referenceYear {
			return Analysis{}, fmt.Errorf("entry %d: year must be 1900..%d", i, referenceYear)
		}
		decade := w.Year / 10 * 10
		decades[decade]++
		countries[w.Country] = true
		entries = append(entries, Entry{Woman: w, YearsSince: referenceYear - w.Year, Decade: decade})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Year != entries[j].Year {
			return entries[i].Year < entries[j].Year
		}
		return entries[i].Name < entries[j].Name
	})
	busiestDecade, busiestCount := 0, 0
	for d, c := range decades {
		if c > busiestCount || (c == busiestCount && d < busiestDecade) {
			busiestDecade, busiestCount = d, c
		}
	}
	items := make([]Item, 0, len(entries))
	for _, e := range entries {
		items = append(items, Item{Title: e.Name, Subtitle: e.Country + " · " + e.Field,
			Metric: fmt.Sprintf("%d", e.Year),
			Detail: fmt.Sprintf("%d years since · %ds", e.YearsSince, e.Decade)})
	}
	summary := map[string]any{"count": len(entries), "earliest": entries[0].Name,
		"earliestYear": entries[0].Year, "countries": len(countries),
		"busiestDecade": busiestDecade, "busiestCount": busiestCount}
	text := fmt.Sprintf("%d women · earliest: %s (%d) · %d countries · busiest decade: %ds (%d)",
		len(entries), entries[0].Name, entries[0].Year, len(countries), busiestDecade, busiestCount)
	return Analysis{Summary: summary, Entries: entries, Items: items, SummaryText: text}, nil
}

var demoWomen = []Woman{
	{Name: "Katherine Johnson", Country: "USA", Year: 1962, Field: "orbital mechanics"},
	{Name: "Valentina Tereshkova", Country: "USSR", Year: 1963, Field: "cosmonaut"},
	{Name: "Svetlana Savitskaya", Country: "USSR", Year: 1982, Field: "cosmonaut"},
	{Name: "Sally Ride", Country: "USA", Year: 1983, Field: "astronaut"},
	{Name: "Mae Jemison", Country: "USA", Year: 1992, Field: "astronaut"},
	{Name: "Kalpana Chawla", Country: "India/USA", Year: 1997, Field: "astronaut"},
	{Name: "Liu Yang", Country: "China", Year: 2012, Field: "taikonaut"},
	{Name: "Christina Koch", Country: "USA", Year: 2019, Field: "astronaut"},
	{Name: "Jessica Watkins", Country: "USA", Year: 2022, Field: "astronaut"},
}

func demo() Analysis {
	a, err := analyzeWomen(demoWomen)
	if err != nil {
		panic(err)
	}
	return a
}
