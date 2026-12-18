package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "Petition Builder", "pt": "Construtor de Petição", "es": "Constructor de Peticiones"}
	fmt.Printf("ARA 1556 — %s (demo, 2026-12-18)\n", titles[lang])
	for _, r := range s.Rows { fmt.Printf("- %-28s %s\n", r.Title, r.Detail) }
	fmt.Printf("score %d/100 · %s · %s\n", s.Score, s.Headline, strings.Join(s.KPIValues, " · "))
	for _, w := range s.Warnings { fmt.Printf("⚠ %s\n", w) }
}
func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1556 1.0.0")
	case "demo":
		printSummary(Demo(), lang)
	case "track":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1556 track exemplo/petition.json"); os.Exit(2) }
		raw, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var req TrackRequest
		if err := json.Unmarshal(raw, &req); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		s, err := Analyze(req)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 { out = args[1] }
		if err := os.WriteFile(out, []byte(ChartSVG(Demo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err); os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | track <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
