package adventure

import (
	"reflect"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func shopField(t *testing.T, e *Editor, id ShopID) {
	t.Helper()
	for i, f := range e.ShopFields() {
		if f.ID == id {
			e.ShopPick(true, i)
			return
		}
	}
	t.Fatalf("Angabe %d fehlt", id)
}

// TestShop: Figuren und Gegenstände bauen, jede Angabe ändern, in die
// Geschichte setzen, entfernen, zurücknehmen; alles übersteht die Datei.
func TestShop(t *testing.T) {
	e := newEditor(t)
	plotKeys(e, "w", "x", "c", "enter", "right", "tab") // leer: nichts geht kaputt
	if e.Shop == nil || e.Dirty {
		t.Fatal("leere Werkstatt")
	}
	plotKeys(e, "n", "n", "g")
	if len(e.A.Beasts) != 2 || len(e.A.Relics) != 1 || !e.Playable() {
		t.Fatalf("%+v", e.A.Cast)
	}
	for row := range e.ShopRows() {
		e.ShopPick(false, row)
		for i := 0; i < len(e.ShopFields()); i++ {
			for range 9 {
				e.ShopPick(true, i)
				plotKeys(e, "right")
				if err := e.Result().Clean(); err != nil {
					t.Fatalf("Zeile %d Angabe %d: %v", row, i, err)
				}
			}
			for range 9 {
				plotKeys(e, "left")
			}
		}
	}
	e.ShopPick(false, 1)
	shopField(t, e, ShopRank)
	plotKeys(e, "right")
	if !e.A.Beasts[1].Final {
		t.Fatal("kein Endgegner")
	}
	shopField(t, e, ShopName)
	plotKeys(e, "enter", "ctrl+u")
	e.Type("Der Graue")
	plotKeys(e, "enter", "esc", "esc")
	if e.Shop != nil || e.A.Beasts[1].Name != "Der Graue" {
		t.Fatal("Name nicht übernommen")
	}

	// in die Geschichte
	e.Key("s")
	s := e.A.Story
	goalOf(t, e, GoalHunt)
	s.Steps[0].Enemy, s.Steps[0].Gift, s.Final.Boss = e.A.Beasts[0].Ref, e.A.Relics[0].Ref, e.A.Beasts[1].Ref
	e.check()
	if !e.Playable() {
		t.Fatalf("%+v", e.Found)
	}
	raw, err := e.Result().Encode()
	if err != nil {
		t.Fatal(err)
	}
	a, err := Decode(raw)
	if err != nil || !reflect.DeepEqual(a.Cast, e.A.Cast) || a.Story.Steps[0].Gift != "g1" || a.Story.Final.Boss != "w2" {
		t.Fatalf("Datei: %v\n%+v\n%+v", err, a.Cast, e.A.Cast)
	}
	c := a.Story.Cast(a.Cast)
	if !content.IsOwn(c.Final.Boss) || !content.IsOwn(c.Steps[0].Enemy) || a.Story.Final.Boss != "w2" {
		t.Fatal("Kennungen nicht eingesetzt")
	}
	if err := c.Clean(a.Cast); err != nil {
		t.Fatal("Spielstand muss die Prüfung bestehen", err)
	}

	// entfernen räumt die Geschichte auf, zurück stellt alles wieder her
	before := e.Result()
	plotKeys(e, "esc", "esc", "w")
	for range 3 {
		e.ShopPick(false, 0)
		e.Key("x")
	}
	if s := e.A.Story; e.ShopRows() != 0 || s.Steps[0].Gift != "" || content.IsOwn(s.Final.Boss) || !e.Playable() {
		t.Fatalf("%+v", s)
	}
	plotKeys(e, "z", "z", "z")
	if after := e.Result(); !reflect.DeepEqual(before.Cast, after.Cast) || !reflect.DeepEqual(before.Story, after.Story) {
		t.Fatal("zurücknehmen")
	}
	for range MaxBeasts + 5 {
		plotKeys(e, "n", "g")
	}
	if len(e.A.Beasts) != MaxBeasts || len(e.A.Relics) != MaxRelics {
		t.Fatal("Grenzen")
	}
}

// TestCastForeign: fremde Dateien können nichts einschmuggeln.
func TestCastForeign(t *testing.T) {
	good := Beast{Ref: "w1", Design: content.Design{Name: "A", Like: "wolf", Level: 3, Homes: []string{"wald"}}}
	for name, mod := range map[string]func(*Beast){
		"Gestalt": func(b *Beast) { b.Like = "../../x" }, "Kennung": func(b *Beast) { b.Ref = "wolf" }, "ohne Namen": func(b *Beast) { b.Name = "\x1b" },
		"eigene Gestalt": func(b *Beast) { b.Like = "eigen~wolf~rot~1" }, "Wiedergänger": func(b *Beast) { b.Like = "blut_klinge" }, "Null": func(b *Beast) { b.Ref = "w01" },
	} {
		b := good
		mod(&b)
		if c := (Cast{Beasts: []Beast{b}}); c.Clean() == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
	if c := (Cast{Beasts: []Beast{good, good}}); c.Clean() == nil {
		t.Error("doppelte Kennung angenommen")
	}
	b := good
	b.Level, b.Lore = 5000, "böse\x1b[31m\nZeile"
	c := Cast{Beasts: []Beast{b}, Relics: []Relic{{Ref: "g1", Relic: content.Relic{Name: "R", Base: "ring", Level: -4, Effects: []string{"hp", "god"}}, At: world.Point{X: 1, Y: 1}}}}
	if err := c.Clean(); err != nil || c.Beasts[0].Level != content.OwnTop || c.Beasts[0].Lore != "böse[31m Zeile" || len(c.Relics[0].Effects) != 1 || c.Relics[0].Level < 1 {
		t.Errorf("%v %+v", err, c)
	}
}
