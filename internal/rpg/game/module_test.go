package game

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestModule: eine übermalte Welt lässt sich spielen, speichern und laden;
// ihre Helden kommen nicht in die Hallen.
func TestModule(t *testing.T) {
	w, err := world.Generate(context.Background(), s1.Value(), world.Small)
	if err != nil {
		t.Fatal(err)
	}
	x, y := w.Start.X+2, w.Start.Y
	w.Draw(x, y, world.Swamp)
	a := &adventure.Adventure{ID: "test-abenteuer", Title: "Probe", Author: "Ada", Land: adventure.FromWorld(s1, w)}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	g, err := NewModule(a, Normal, now)
	if err != nil {
		t.Fatal(err)
	}
	if g.S.ID == worldID(s1, now) {
		t.Fatal("gleiche Kennung wie die Welt aus dem Seed")
	}
	raw, err := json.Marshal(g.S)
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(raw, false)
	if err != nil {
		t.Fatal(err)
	}
	if l.W.At(x, y).Biome != world.Swamp || l.S.Module == nil || l.S.Module.Author != "Ada" {
		t.Fatalf("nach dem Laden: %v %+v", l.W.At(x, y), l.S.Module)
	}
	l.toHalls(Report{Name: "Held"})
	if n := l.S.HallPending; len(n) != 1 || n[0].Module != l.S.Module.ID {
		t.Fatal("Held aus einem eigenen Abenteuer ohne dessen Kennung")
	}
	l.S.Module = nil
	l.toHalls(Report{Name: "Held"})
	if n := l.S.HallPending; len(n) != 2 || n[1].Module != "" {
		t.Fatal("gewöhnlicher Held fehlt in den Hallen")
	}
}
