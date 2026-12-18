package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoPetition(t *testing.T) {
	s := Demo()
	if s.Headline != "83.8%" { t.Fatalf("headline %s", s.Headline) }
	if s.KPIValues[0] != "4190" || s.KPIValues[2] != "810" || s.KPIValues[3] != "3" {
		t.Fatalf("kpis %v", s.KPIValues)
	}
	if len(s.Rows) != 3 { t.Fatalf("rows %d", len(s.Rows)) }
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(TrackRequest{Goal: 0, Channels: []Channel{{Name: "x"}}}); err == nil { t.Fatal("goal 0") }
	if _, err := Analyze(TrackRequest{Goal: 10}); err == nil { t.Fatal("no channels") }
	if _, err := Analyze(TrackRequest{Goal: 10, Channels: []Channel{{Name: "x", Signatures: -1}}}); err == nil { t.Fatal("negative") }
}
func TestDeadlineWarning(t *testing.T) {
	s, err := Analyze(TrackRequest{Goal: 1000, DaysLeft: 2, Channels: []Channel{{Name: "x", Signatures: 100, DailyRate: 10}}})
	if err != nil { t.Fatal(err) }
	if len(s.Warnings) == 0 { t.Fatal("expected deadline warning") }
}
func TestPageTrilingual(t *testing.T) {
	for _, key := range []string{"title", "subtitle", "hero", "indicators", "k1", "k2", "k3", "k4", "list", "try", "tryhint", "analyze", "score", "limits", "ok", "err", "local"} {
		if got := strings.Count(pageHTML, "\""+key+"\":"); got != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", key, got)
		}
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `localStorage.getItem("ara1556-lang")`} {
		if !strings.Contains(pageHTML, frag) { t.Fatalf("page missing %s", frag) }
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, frag := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), frag) { t.Fatalf("%s missing %s", f, frag) }
		}
	}
}
func TestGraficoDeterministic(t *testing.T) {
	a, b := ChartSVG(Demo()), ChartSVG(Demo())
	if a != b || !strings.Contains(a, "#f472b6") { t.Fatal("grafico") }
}
