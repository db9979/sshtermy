package adventure

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func sample(t testing.TB) (*Adventure, *world.World) {
	t.Helper()
	s, err := seed.Parse("eiche-zwerg-137-blitz")
	if err != nil {
		t.Fatal(err)
	}
	w, err := world.Generate(context.Background(), s.Value(), world.Small)
	if err != nil {
		t.Fatal(err)
	}
	w.Draw(w.Start.X+1, w.Start.Y, world.Forest)
	return &Adventure{ID: "probe-1", Title: "Die Probe", Author: "Ada", Land: FromWorld(s, w)}, w
}

func pack(s string) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte(s))
	z.Close()
	return b.Bytes()
}

func TestRoundTrip(t *testing.T) {
	a, w := sample(t)
	a.Title, a.Note = "Die \x1b[31mProbe\n", strings.Repeat("ä", MaxNote+50)
	data, err := a.Encode()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(b.Title, "\x1b\n") || len([]rune(b.Note)) != MaxNote {
		t.Fatalf("Texte nicht gesäubert: %q", b.Title)
	}
	v, err := b.Land.World()
	if err != nil {
		t.Fatal(err)
	}
	if v.At(w.Start.X+1, w.Start.Y) != w.At(w.Start.X+1, w.Start.Y) || len(v.Places) != len(w.Places) {
		t.Fatal("Welt verändert")
	}
}

func TestDecodeRejects(t *testing.T) {
	if _, err := Decode([]byte("kein gzip")); !errors.Is(err, ErrFile) {
		t.Fatal(err)
	}
	if _, err := Decode(pack(`{"format":99,"id":"probe-1"}`)); !errors.Is(err, ErrNewer) {
		t.Fatal(err)
	}
	if _, err := Decode(pack(strings.Repeat(" ", maxRaw+10))); !errors.Is(err, ErrFile) { // Gzip-Bombe
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Adventure){
		"Kennung":     func(a *Adventure) { a.ID = "../../etc" },
		"Ort draußen": func(a *Adventure) { a.Land.Places[0].X = 1 << 30 },
		"Ortsart":     func(a *Adventure) { a.Land.Places[0].Kind = "böse" },
		"doppelt":     func(a *Adventure) { a.Land.Places[1] = a.Land.Places[0] },
		"Start":       func(a *Adventure) { a.Land.Start.Y = -1 },
		"Gelände":     func(a *Adventure) { a.Land.Patch = []byte{1} },
	} {
		a, _ := sample(t)
		change(a)
		if _, err := a.Encode(); err == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
}

func TestCheckWorld(t *testing.T) {
	_, w := sample(t)
	find := func(k Trouble) bool {
		list, err := CheckWorld(context.Background(), w, nil, Cast{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range list {
			if f.Kind == k {
				return true
			}
		}
		return false
	}
	for _, k := range []Trouble{NoStart, NoVillage, Drowned, CutOff, NoTower} {
		if find(k) {
			t.Fatalf("erzeugte Welt hat Mangel %q", k)
		}
	}
	p := w.Places[0]
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		w.Draw(p.X+d[0], p.Y+d[1], world.Water)
	}
	if !find(CutOff) {
		t.Fatal("Insel nicht bemerkt")
	}
	w.Draw(p.X, p.Y, world.Deep)
	if !find(Drowned) {
		t.Fatal("versunkener Ort nicht bemerkt")
	}
}

func FuzzDecode(f *testing.F) {
	a, _ := sample(f)
	if data, err := a.Encode(); err == nil {
		f.Add(data)
	}
	f.Add(pack(`{"format":1,"id":"abcd","title":"x","land":{"size":"klein","gen":1}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if b, err := Decode(data); err == nil {
			if _, err := b.Land.World(); err != nil {
				t.Fatal("angenommen, aber keine Welt")
			}
		}
	})
}
