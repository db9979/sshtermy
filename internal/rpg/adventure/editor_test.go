package adventure

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

func newEditor(t *testing.T) *Editor {
	t.Helper()
	a, _ := sample(t)
	e, err := NewEditor(a)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func keys(e *Editor, ks ...string) {
	for _, k := range ks {
		e.Key(k)
	}
}

// TestEditorPaint: malen, Stift, zurück und wieder vor.
func TestEditorPaint(t *testing.T) {
	e := newEditor(t)
	before := e.W.Drawn()
	e.Tool, e.Brush = Tool(world.Snow), 0
	keys(e, "right", "right", "space")
	if e.W.At(e.X, e.Y).Biome != world.Snow || !e.Dirty {
		t.Fatal("nicht gemalt")
	}
	keys(e, "p", "right", "right", "p", "right")
	if e.W.At(e.X-1, e.Y).Biome != world.Snow || e.W.At(e.X, e.Y).Biome == world.Snow {
		t.Fatal("Stift malt nicht beim Gehen oder malt weiter")
	}
	for e.Undos() > 0 {
		e.Key("z")
	}
	if e.W.Drawn() != before {
		t.Fatalf("nach dem Rückgängigmachen %d statt %d Felder", e.W.Drawn(), before)
	}
	for e.Redos() > 0 {
		e.Key("y")
	}
	if e.W.At(e.X-1, e.Y).Biome != world.Snow {
		t.Fatal("Wiederholen fehlt")
	}
}

// TestEditorPlaces: Ort setzen, umbenennen, ändern, entfernen, Start.
func TestEditorPlaces(t *testing.T) {
	e := newEditor(t)
	n := len(e.W.Places)
	e.Goto(e.X+3, e.Y)
	e.Tool = ToolPlace + 3
	e.Key("space")
	if len(e.W.Places) != n+1 || e.W.Places[n].Kind != world.Tower || e.W.Places[n].Name == "" {
		t.Fatalf("Turm fehlt: %+v", e.W.Places[n:])
	}
	keys(e, "r", "ctrl+u")
	e.Type("Der alte ")
	e.Type("Turm\x1b")
	if e.Text != "Der alte Turm" {
		t.Fatalf("Text %q", e.Text)
	}
	e.Key("enter")
	if e.W.Places[n].Name != "Der alte Turm" {
		t.Fatal("nicht umbenannt")
	}
	e.Tool = ToolStart
	e.Key("space")
	if e.Result().Land.Start != (world.Point{X: e.X, Y: e.Y}) {
		t.Fatal("Start nicht versetzt")
	}
	if _, err := e.Result().Encode(); err != nil {
		t.Fatal(err)
	}
	e.Key("x")
	if len(e.W.Places) != n {
		t.Fatal("Ort noch da")
	}
}

// TestEditorFill: alles fluten macht unspielbar, zurück geht wieder; auch in
// der größten Welt ohne spürbares Warten.
func TestEditorFill(t *testing.T) {
	a, _ := sample(t)
	a.Land.Size, a.Land.Patch = world.Huge, nil
	e, err := NewEditor(a)
	if err != nil {
		t.Fatal(err)
	}
	e.Tool = Tool(world.Deep)
	t0 := time.Now()
	e.Key("g")
	if d := time.Since(t0); d > 5*time.Second {
		t.Errorf("Fluten dauert %v", d)
	}
	if e.Playable() {
		t.Fatal("Meer gilt als spielbar")
	}
	if _, err := e.Result().Encode(); err != nil {
		t.Fatal(err)
	}
	e.Tool = Tool(world.Plain)
	e.Key("f")
	if e.W.At(0, 0).Biome != world.Plain {
		t.Fatal("Füllen endet zu früh")
	}
	keys(e, "z", "z")
	e.Tool = Tool(world.Forest)
	t0 = time.Now()
	e.Key("space")
	t.Logf("ein Pinselstrich in der größten Welt: %v", time.Since(t0))
}
