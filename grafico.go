package main

import (
	"fmt"
	"strings"
)

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n { return string(r[:n]) }
	return s
}
func ChartSVG(s Summary) string {
	h := 90 + len(s.Rows)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"900\" height=\"%d\" viewBox=\"0 0 900 %d\">\n", h, h)
	fmt.Fprintf(&b, "<rect width=\"900\" height=\"%d\" fill=\"#0a0e14\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"bold\" fill=\"#f2f6fa\">ARA 1556 — Petition Builder</text>\n")
	for i, r := range s.Rows {
		y := 84 + i*44
		w := r.Bar
		if w < 0 { w = 0 }
		if w > 100 { w = 100 }
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#dbe7f0\">%s</text>\n", y+18, xmlEsc(truncRunes(r.Title, 30)))
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"380\" height=\"20\" rx=\"10\" fill=\"#ffffff22\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"%.0f\" height=\"20\" rx=\"10\" fill=\"#f472b6\"/>\n", y, w*3.8)
		fmt.Fprintf(&b, "<text x=\"725\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#a8b6c4\">%s</text>\n", y+18, xmlEsc(truncRunes(r.Detail, 24)))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
