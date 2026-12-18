package main

import (
	"fmt"
	"strings"
)

func chartSVG() string {
	a := demo()
	var b strings.Builder
	h := 70 + len(a.Entries)*34
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"980\" height=\"%d\" viewBox=\"0 0 980 %d\"><rect width=\"100%%\" height=\"100%%\" fill=\"#0b1220\"/>", h, h)
	b.WriteString("<text x=\"20\" y=\"30\" fill=\"#f9a8d4\" font-size=\"20\" font-family=\"sans-serif\">ARA 1488 · women in space by decade</text>\n")
	decades := map[int]int{}
	order := []int{}
	for _, e := range a.Entries {
		if decades[e.Decade] == 0 {
			order = append(order, e.Decade)
		}
		decades[e.Decade]++
	}
	for i, d := range order {
		w := decades[d] * 160
		fmt.Fprintf(&b, "<text x=\"20\" y=\"%d\" fill=\"#e5e7eb\" font-size=\"15\" font-family=\"sans-serif\">%ds</text><rect x=\"110\" y=\"%d\" width=\"%d\" height=\"18\" rx=\"6\" fill=\"#f9a8d4\"/><text x=\"%d\" y=\"%d\" fill=\"#e9d5ff\" font-size=\"14\" font-family=\"sans-serif\">%d</text>\n",
			58+i*34, d, 44+i*34, w, 122+w, 58+i*34, decades[d])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
