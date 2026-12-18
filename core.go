package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Port struct {
	Name           string  `json:"name"`
	Arrive         string  `json:"arrive"`
	Depart         string  `json:"depart"`
	Tender         bool    `json:"tender"`
	ExcursionHours float64 `json:"excursion_hours"`
}
type Cabin struct {
	Type    string  `json:"type"`
	Deck    int     `json:"deck"`
	Price   float64 `json:"price"`
	Sqm     float64 `json:"sqm"`
	Midship bool    `json:"midship"`
}
type CruiseInput struct {
	Sailing string  `json:"sailing"`
	Ports   []Port  `json:"ports"`
	Cabins  []Cabin `json:"cabins"`
}
type PortResult struct {
	Name string; ShoreMin, BufferMin, UsableMin int; ExcursionHours float64; Fits bool; Tag string
}
type CabinResult struct {
	Type string; Deck int; Price, Sqm, Score float64
}
type CruiseResult struct {
	Sailing string; Ports []PortResult; Cabins []CabinResult
	TotalShoreMin, ShortCalls int; UsableAvgMin float64; BestCabin string; Warnings []string
}

func parseClock(s string) (int, error) {
	p := strings.Split(s, ":")
	if len(p) != 2 { return 0, fmt.Errorf("bad time %q (want HH:MM)", s) }
	h, e1 := strconv.Atoi(p[0]); m, e2 := strconv.Atoi(p[1])
	if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 { return 0, fmt.Errorf("bad time %q", s) }
	return h*60 + m, nil
}

// CabinScore: space per 1000 currency units, midship bonus, deck-distance penalty from deck 9.
func CabinScore(c Cabin) float64 {
	if c.Price <= 0 { return 0 }
	s := c.Sqm * 1000 / c.Price
	if c.Midship { s += 2 }
	s -= math.Abs(float64(c.Deck-9)) * 0.3
	return math.Round(s*100) / 100
}

func PlanCruise(in CruiseInput) (CruiseResult, error) {
	if len(in.Ports) == 0 { return CruiseResult{}, fmt.Errorf("at least one port is required") }
	r := CruiseResult{Sailing: in.Sailing, Warnings: []string{}}
	seen := map[string]bool{}
	warn := func(code string) { if !seen[code] { seen[code] = true; r.Warnings = append(r.Warnings, code) } }
	usableSum := 0
	for _, p := range in.Ports {
		a, err := parseClock(p.Arrive); if err != nil { return r, fmt.Errorf("%s: %w", p.Name, err) }
		d, err := parseClock(p.Depart); if err != nil { return r, fmt.Errorf("%s: %w", p.Name, err) }
		shore := d - a
		if shore <= 0 { shore += 24 * 60 } // overnight / next-day departure
		buffer := 45
		if p.Tender { buffer = 90; warn("warn_tender") }
		usable := shore - buffer
		if usable < 0 { usable = 0 }
		fits := float64(usable) >= p.ExcursionHours*60
		tag := "tag_ok"
		if shore >= 480 { tag = "tag_long" }
		if shore < 240 { tag = "tag_short"; r.ShortCalls++; warn("warn_short") }
		if p.ExcursionHours > 0 && !fits { warn("warn_excursion") }
		r.TotalShoreMin += shore; usableSum += usable
		r.Ports = append(r.Ports, PortResult{p.Name, shore, buffer, usable, p.ExcursionHours, fits, tag})
	}
	r.UsableAvgMin = float64(usableSum) / float64(len(in.Ports))
	for _, c := range in.Cabins {
		r.Cabins = append(r.Cabins, CabinResult{c.Type, c.Deck, c.Price, c.Sqm, CabinScore(c)})
	}
	sort.SliceStable(r.Cabins, func(i, j int) bool { return r.Cabins[i].Score > r.Cabins[j].Score })
	if len(r.Cabins) > 0 { r.BestCabin = r.Cabins[0].Type }
	return r, nil
}

func hours(min int) string { return fmt.Sprintf("%.1f h", float64(min)/60) }
