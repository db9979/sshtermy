package gfx

import "testing"

func TestChartsOnlyWhenOn(t *testing.T) {
	lines := []string{"⣀⣤⣶⣿"}
	SetOff(true)
	PutChart(lines, Chart{Vals: []float64{1}})
	if GetChart(lines) != nil {
		t.Fatal("Kurve gemerkt, obwohl Grafik aus ist")
	}
	Enable()
	SetOff(false)
	defer func() { SetOff(false); Disable() }()
	PutChart(lines, Chart{Vals: []float64{0.5}})
	if c := GetChart(lines); c == nil || c.Vals[0] != 0.5 {
		t.Fatalf("Kurve %+v", c)
	}
	for i := 0; i < maxCharts+5; i++ { // Register bleibt begrenzt
		PutChart([]string{string(rune(0x2800 + i))}, Chart{})
	}
	if len(charts) > maxCharts || GetChart(lines) != nil {
		t.Fatalf("Register %d Einträge", len(charts))
	}
}

func TestLayoutRawAndOver(t *testing.T) {
	g := Gen()
	SetLayout(Layout{Raw: []Rect{{X: 0, Y: 1, W: 80, H: 20}}, Over: []Rect{{X: 10, Y: 5, W: 20, H: 6}}})
	l := CurrentLayout()
	if !l.IsRaw(2, 2) || l.IsRaw(12, 6) || l.IsRaw(2, 0) {
		t.Fatal("Flächen falsch")
	}
	if Gen() == g {
		t.Fatal("neue Flächen ohne neuen Stand")
	}
	g = Gen()
	SetLayout(Layout{Raw: []Rect{{X: 0, Y: 1, W: 80, H: 20}}, Over: []Rect{{X: 10, Y: 5, W: 20, H: 6}}})
	if Gen() != g {
		t.Fatal("gleiche Flächen zählen hoch (unnötiges Neuzeichnen)")
	}
}
