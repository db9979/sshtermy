package game

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/seed"
)

var t0 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

func fieldHash(g *Game) string {
	h := sha256.New()
	for y := range FieldH {
		for x := range FieldW {
			if g.Stone(x, y) {
				h.Write([]byte{1})
			} else {
				h.Write([]byte{0})
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Gleicher Seed + gleicher Generator ⇒ bitgenau gleiche Welt (festgeschrieben).
func TestDeterministic(t *testing.T) {
	s, _ := seed.Parse("eiche-zwerg-137-blitz")
	a, b := New(s, Normal, t0), New(s, Normal, t0.Add(time.Hour))
	if fieldHash(a) != fieldHash(b) || a.S.Pos != b.S.Pos {
		t.Fatal("gleicher Seed, andere Welt")
	}
	const want = "13966e6d910bfaed"
	if got := fieldHash(a)[:16]; got != want {
		t.Fatalf("Welt-Hash %s, festgeschrieben %s: ändert sich der Generator, Generator-Nummer erhöhen und den alten behalten", got, want)
	}
	c, _ := seed.Parse("eiche-zwerg-138-blitz")
	if fieldHash(New(c, Normal, t0)) == fieldHash(a) {
		t.Fatal("anderer Seed, gleiche Welt")
	}
}

func TestMoveSaveLoadExact(t *testing.T) {
	s, _ := seed.Parse("moor-hexe-7-regen")
	g := New(s, Iron, t0)
	for _, k := range []string{"l", "l", "j", "n", "y", ".", "?", "[", "esc", "k"} {
		g.Key(k)
	}
	g.S.UI.LogScroll = 1
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	h, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.S, h.S) {
		t.Fatalf("nach Laden anders:\n%+v\n%+v", g.S, h.S)
	}
	if h.S.Mode != Iron {
		t.Fatal("Modus verloren")
	}
}

func TestTamperedStaysDesecrated(t *testing.T) {
	g := New(seed.Seed{}, Iron, t0)
	data, _ := g.Marshal()
	h, _ := Load(data, true)
	if !h.S.Desecrated {
		t.Fatal("nicht entweiht")
	}
	data, _ = h.Marshal()
	k, _ := Load(data, false) // auch nach sauberem Speichern bleibt es so
	if !k.S.Desecrated {
		t.Fatal("Rang zurückgekehrt")
	}
}

func TestLoadRejectsGarbage(t *testing.T) {
	for _, s := range []string{`[]`, `{}`, `{"generator_version":1,"seed":{"nature":999},"mode":"normal"}`,
		`{"generator_version":1,"seed":{},"mode":"gott"}`, `{"generator_version":99,"seed":{},"mode":"normal"}`} {
		if _, err := Load([]byte(s), false); err == nil {
			t.Errorf("%s: ohne Fehler", s)
		}
	}
	g, err := Load([]byte(`{"generator_version":1,"seed":{},"mode":"normal","pos":{"x":-50,"y":999},"ui":{"log_scroll":77}}`), false)
	if err != nil {
		t.Fatal(err)
	}
	if g.S.Pos.X < 0 || g.S.Pos.Y >= FieldH || g.Stone(g.S.Pos.X, g.S.Pos.Y) || g.S.UI.LogScroll != 0 {
		t.Fatalf("nicht bereinigt: %+v", g.S)
	}
}

// Ein Held: das Datenmodell hat keinen Platz für eine Gruppe.
func TestSingleHeroModel(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(State{})} {
		for i := range typ.NumField() {
			f := typ.Field(i)
			if f.Type.Kind() == reflect.Slice && f.Name != "Log" {
				t.Errorf("State.%s ist eine Liste: Gruppen sind nicht vorgesehen", f.Name)
			}
		}
	}
}

func TestStepsCountTurns(t *testing.T) {
	g := New(seed.Seed{}, Normal, t0)
	turn := g.S.Turn
	for range 1000 {
		for _, k := range []string{"h", "j", "k", "l", "y", "u", "b", "n"} {
			g.Key(k)
		}
	}
	if g.S.Turn <= turn || len(g.S.Log) > maxLog {
		t.Fatalf("Turn=%d Log=%d", g.S.Turn, len(g.S.Log))
	}
	if g.Stone(g.S.Pos.X, g.S.Pos.Y) {
		t.Fatal("steht auf einem Stein")
	}
}
