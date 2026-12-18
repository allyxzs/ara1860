package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"
const porta = 18600

func demoInput() CruiseInput {
	var in CruiseInput
	_ = json.Unmarshal([]byte(demoJSON), &in)
	return in
}

func printResult(r CruiseResult) {
	fmt.Printf("ARA 1860 — Cruise Planner (demo, 2026-12-18) · %s\n", r.Sailing)
	for _, p := range r.Ports {
		fit := "fits"; if !p.Fits { fit = "does not fit" }
		fmt.Printf("- %-12s shore %s · usable %s · buffer %d min · excursion %.0f h %s\n",
			p.Name, hours(p.ShoreMin), hours(p.UsableMin), p.BufferMin, p.ExcursionHours, fit)
	}
	for _, c := range r.Cabins {
		fmt.Printf("  cabin %-10s deck %2d · %.0f · %.0f m2 · score %.2f\n", c.Type, c.Deck, c.Price, c.Sqm, c.Score)
	}
	fmt.Printf("%d ports · total shore %s · avg usable %.1f h · best cabin %s · %d short call(s)\n",
		len(r.Ports), hours(r.TotalShoreMin), r.UsableAvgMin/60, r.BestCabin, r.ShortCalls)
	if len(r.Warnings) > 0 { fmt.Println("warnings:", strings.Join(r.Warnings, ", ")) }
}

func graficoSVG(r CruiseResult) string {
	max := 1.0
	for _, p := range r.Ports { if float64(p.UsableMin)/60 > max { max = float64(p.UsableMin) / 60 } }
	h := 70 + len(r.Ports)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#0a1120\"/>\n", h)
	b.WriteString("<text x=\"28\" y=\"38\" fill=\"#e8eefc\" font-size=\"21\" font-weight=\"bold\">ARA 1860 — usable shore hours per port</text>\n")
	for i, p := range r.Ports {
		y := 62 + i*44; v := float64(p.UsableMin) / 60; bw := int(430 * v / max)
		fmt.Fprintf(&b, "<text x=\"28\" y=\"%d\" fill=\"#a9b8d8\" font-size=\"14\">%s</text>\n", y+17, p.Name)
		fmt.Fprintf(&b, "<rect x=\"230\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"7\" fill=\"#60a5fa\"/>\n", y, bw)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=\"#e8eefc\" font-size=\"14\" font-weight=\"bold\">%.1f h</text>\n", 242+bw, y+17, v)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1860", version)
	case "demo":
		r, err := PlanCruise(demoInput()); must(err); printResult(r)
	case "plan":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1860 plan exemplo/cruise.json"); os.Exit(2) }
		data, err := os.ReadFile(args[1]); must(err)
		var in CruiseInput; must(json.Unmarshal(data, &in))
		r, err := PlanCruise(in); must(err); printResult(r)
	case "grafico":
		r, err := PlanCruise(demoInput()); must(err)
		out := "assets/grafico.svg"; if len(args) > 1 { out = args[1] }
		must(os.WriteFile(out, []byte(graficoSVG(r)), 0o644))
		fmt.Println("wrote", out)
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
func must(err error) { if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) } }
