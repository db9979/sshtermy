package adventure

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestCode: ein Abenteuer übersteht Chat-Umbrüche und Text davor und danach.
func TestCode(t *testing.T) {
	data := []byte(strings.Repeat("Deimelis \x00\xff", 60))
	s := Code(data)
	broken := "Schau mal:\n> " + s[:70] + "\n  " + s[70:200] + "\r\n" + s[200:] + "\n"
	if got, ok := FromCode(broken); !ok || !slices.Equal(got, data) {
		t.Error("umbrochener Code nicht gelesen")
	}
	if got, ok := FromCode(s + "\n"); !ok || !slices.Equal(got, data) {
		t.Error("Code nicht gelesen")
	}
	if _, ok := FromCode("/home/x/abenteuer.deimelis"); ok {
		t.Error("Pfad für einen Code gehalten")
	}
	if got, ok := FromCode(s[:len(s)-1] + "!"); ok && slices.Equal(got, data) {
		t.Error("beschädigter Code angenommen")
	}
}

// TestLibrary: Bestenliste, Grenzen und was Mitspieler erfahren.
func TestLibrary(t *testing.T) {
	l := &Library{Name: "Ada"}
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	for i := range MaxRuns + 5 {
		l.Add("abenteuer-1", Run{Hero: "Ilsa", Class: "magier", Level: 3 + i%7, Day: 40 - i, Won: i%3 == 0, At: at.Add(time.Duration(i) * time.Hour)})
	}
	l.Add("abenteuer-1", Run{}) // ohne Namen: kein Lauf
	b := l.Book("abenteuer-1")
	if b.Played != MaxRuns+5 || b.Won != 9 || len(b.Runs) != MaxRuns {
		t.Fatalf("%+v", b)
	}
	if !b.Runs[0].Won || b.Runs[0].Day != 16 || b.Runs[8].Day != 40 || b.Runs[9].Won || b.Runs[9].Level != 9 {
		t.Errorf("Reihenfolge %+v", b.Runs[:10])
	}
	l.Change("abenteuer-2", func(b *Book) { b.Stars = 4 })
	l.Change("../weg", func(b *Book) { b.Stars = 4 })
	l.Change("abenteuer-3", func(b *Book) { b.Got, b.From = true, "Geheim" })
	ms := l.Marks(10)
	if len(ms) != 2 || ms[0].Best == nil || ms[1].Stars != 4 {
		t.Errorf("%+v", ms)
	}
	if m, ok := (Mark{ID: "abenteuer-9", Stars: 99, Best: &Run{Hero: "\x1b[31mBö", Class: "gott", Level: 999}}).Clean(); !ok || m.Stars != MaxStars || m.Best.Class != "" || m.Best.Level > 60 || strings.Contains(m.Best.Hero, "\x1b") {
		t.Errorf("%+v", m)
	}
	l.Drop("abenteuer-1")
	if l.Book("abenteuer-1").Played != 0 {
		t.Error("nicht vergessen")
	}
	if p := ParseLibrary([]byte("kaputt")); p == nil || len(p.Books) != 0 {
		t.Error("kaputte Datei")
	}
}

// TestBranch: wer weiterbaut, kann die Urheber nicht verlieren.
func TestBranch(t *testing.T) {
	a := &Adventure{ID: "abenteuer-0", Title: "Probe"}
	b := a.Branch("abenteuer-1", "Mara", "Unbekannt")
	if a.Origins != nil || b.ID == a.ID || b.Author != "Mara" || !slices.Equal(b.Origins, []string{"Unbekannt"}) {
		t.Fatalf("%+v", b)
	}
	b = b.Branch("abenteuer-2", "Mara", "").Branch("abenteuer-3", "Jo", "")
	if !slices.Equal(b.Origins, []string{"Unbekannt", "Mara"}) {
		t.Errorf("%q", b.Origins)
	}
	for i := range 30 {
		b = b.Branch("abenteuer-4", strings.Repeat("x", 1+i%5), "")
	}
	if len(b.Origins) != MaxOrigins || b.Origins[0] != "Unbekannt" {
		t.Errorf("%q", b.Origins)
	}
}

// TestCover: jedes Titelbild ist erlaubt und eine Runde führt zurück.
func TestCover(t *testing.T) {
	a := &Adventure{}
	n := 0
	for a.TurnCover(1); a.Cover != ""; a.TurnCover(1) {
		if n++; n > 500 || cleanPic(a.Cover) != a.Cover {
			t.Fatal(a.Cover)
		}
	}
	if a.TurnCover(-1); n < 10 || a.Cover == "" || a.CoverPic() != a.Cover {
		t.Errorf("%d Bilder", n)
	}
}
