package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type metric struct{ K string `json:"k"`; V string `json:"v"` }
type item struct {
	Name string `json:"name"`; Tag string `json:"tag"`; Metrics []metric `json:"metrics"`
}
type payload struct {
	Summary []metric `json:"summary"`; Items []item `json:"items"`
	Warnings []string `json:"warnings"`; Input CruiseInput `json:"input"`
}

func toPayload(in CruiseInput, r CruiseResult) payload {
	p := payload{Warnings: r.Warnings, Input: in}
	if p.Warnings == nil { p.Warnings = []string{} }
	p.Summary = []metric{
		{"ports", fmt.Sprint(len(r.Ports))},
		{"shoreTotal", hours(r.TotalShoreMin)},
		{"usableAvg", fmt.Sprintf("%.1f h", r.UsableAvgMin/60)},
		{"bestCabin", r.BestCabin},
		{"shortCalls", fmt.Sprint(r.ShortCalls)},
	}
	for _, pr := range r.Ports {
		fit := "fits"; if !pr.Fits { fit = "noFit" }
		p.Items = append(p.Items, item{pr.Name, pr.Tag, []metric{
			{"shore", hours(pr.ShoreMin)}, {"usable", hours(pr.UsableMin)},
			{"buffer", fmt.Sprintf("%d min", pr.BufferMin)},
			{"excursion", fmt.Sprintf("%.0f h · %s", pr.ExcursionHours, fit)},
		}})
	}
	for _, c := range r.Cabins {
		p.Items = append(p.Items, item{c.Type, "tag_cabin", []metric{
			{"deck", fmt.Sprint(c.Deck)}, {"price", fmt.Sprintf("%.0f", c.Price)},
			{"area", fmt.Sprintf("%.0f m²", c.Sqm)}, {"score", fmt.Sprintf("%.2f", c.Score)},
		}})
	}
	return p
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1860","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, req *http.Request) {
		in := demoInput(); r, _ := PlanCruise(in)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(toPayload(in, r))
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in CruiseInput
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil { http.Error(w, err.Error(), 400); return }
		r, err := PlanCruise(in)
		if err != nil { http.Error(w, err.Error(), 400); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(toPayload(in, r))
	})
	return mux
}

func serve() {
	fmt.Printf("ARA 1860 Cruise Planner at http://127.0.0.1:%d\n", porta)
	must(http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler()))
}
