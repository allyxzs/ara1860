package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPlanDemo(t *testing.T) {
	r, err := PlanCruise(demoInput())
	if err != nil { t.Fatal(err) }
	if len(r.Ports) != 6 || r.ShortCalls != 1 { t.Fatalf("ports=%d short=%d", len(r.Ports), r.ShortCalls) }
	if r.BestCabin != "Balcony" { t.Fatalf("best=%s", r.BestCabin) }
	kotor := r.Ports[1]
	if kotor.BufferMin != 90 || kotor.UsableMin != 390 { t.Fatalf("kotor %+v", kotor) }
}
func TestOvernightAndBadTime(t *testing.T) {
	in := CruiseInput{Ports: []Port{{Name: "Night", Arrive: "20:00", Depart: "08:00"}}}
	r, err := PlanCruise(in)
	if err != nil || r.Ports[0].ShoreMin != 720 { t.Fatalf("%+v %v", r, err) }
	in.Ports[0].Arrive = "25:00"
	if _, err := PlanCruise(in); err == nil { t.Fatal("expected error") }
	if _, err := PlanCruise(CruiseInput{}); err == nil { t.Fatal("expected empty error") }
}
func TestCabinScore(t *testing.T) {
	if CabinScore(Cabin{Price: 1000, Sqm: 20, Deck: 9, Midship: true}) != 22 { t.Fatal("score") }
	if CabinScore(Cabin{Price: 0, Sqm: 20}) != 0 { t.Fatal("zero price") }
}
func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler()); defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health"); if err != nil { t.Fatal(err) }
	var h map[string]any; _ = json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara1860" || h["porta"] != float64(18600) { t.Fatalf("%v", h) }
	resp, err = http.Post(srv.URL+"/api/plan", "application/json", strings.NewReader(demoJSON))
	if err != nil || resp.StatusCode != 200 { t.Fatalf("plan %v %v", resp, err) }
	var p payload; _ = json.NewDecoder(resp.Body).Decode(&p)
	if len(p.Items) != 10 || len(p.Summary) != 5 { t.Fatalf("%+v", p) }
	resp, _ = http.Post(srv.URL+"/api/plan", "application/json", strings.NewReader("{}"))
	if resp.StatusCode != 400 { t.Fatal("expected 400") }
}
func TestTrilingual(t *testing.T) {
	for _, s := range []string{`"en":{`, `"pt":{`, `"es":{`, `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, s) { t.Fatalf("page missing %s", s) }
	}
	// identical key sets across the three dictionaries
	blocks := regexp.MustCompile(`"(en|pt|es)":\{([^}]*)\}`).FindAllStringSubmatch(paginaHTML, -1)
	if len(blocks) != 3 { t.Fatalf("dicts=%d", len(blocks)) }
	keys := map[string][]string{}
	for _, b := range blocks {
		for _, k := range regexp.MustCompile(`"([A-Za-z_]+)":`).FindAllStringSubmatch(b[2], -1) {
			keys[b[1]] = append(keys[b[1]], k[1])
		}
	}
	if strings.Join(keys["en"], ",") != strings.Join(keys["pt"], ",") ||
		strings.Join(keys["en"], ",") != strings.Join(keys["es"], ",") {
		t.Fatalf("key mismatch %v", keys)
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), link) { t.Fatalf("%s missing link %s", f, link) }
		}
	}
}
func TestGraficoDeterministic(t *testing.T) {
	r, _ := PlanCruise(demoInput())
	if graficoSVG(r) != graficoSVG(r) { t.Fatal("not deterministic") }
	b, err := os.ReadFile("assets/grafico.svg"); if err != nil { t.Fatal(err) }
	if string(b) != graficoSVG(r) { t.Fatal("grafico.svg differs from code output") }
}
