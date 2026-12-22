package adventure

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/cellar"
)

// TestDigEditor: bauen, einmalige Dinge, Rückgängig, Prüfung.
func TestDigEditor(t *testing.T) {
	e := newEditor(t)
	e.Key("u")
	if e.Dig == nil || len(e.A.Plans) != 1 {
		t.Fatal("keine Gruft offen")
	}
	stops := func() bool {
		for _, f := range e.Found {
			if f.Kind == NoWay {
				return f.Stops && f.Floor == e.Dig.Floor+1
			}
		}
		return false
	}
	if stops() {
		t.Fatal("gewürfelte Gruft hat einen Mangel")
	}
	// eine Schmiede je Gruft: die neue verdrängt die alte
	for f := range e.DigPlan().Levels {
		e.Dig.Floor = f
		e.digHome()
		e.DigGoto(e.Dig.X+1, e.Dig.Y)
		e.Dig.Tool = DigForge
		e.DigApply()
	}
	if n := e.DigPlan().count(cellar.Forge); n != 1 {
		t.Errorf("%d Schmieden", n)
	}
	// zumauern und zurück
	e.digHome()
	before := e.Undos()
	e.Dig.Tool, e.Dig.Brush = DigWall, 0
	e.DigApply()
	if !stops() || e.Playable() || e.Undos() != before+1 {
		t.Error("fehlende Treppe nicht bemerkt")
	}
	e.Key("z")
	if e.Dig == nil || stops() {
		t.Error("Rückgängig")
	}
	// ein Gegner kommt und geht mit derselben Taste
	e.DigLevel().Foes = nil
	e.DigGoto(e.Dig.X, e.Dig.Y+1)
	e.DigLevel().Set(e.Dig.X, e.Dig.Y, cellar.Floor)
	e.Dig.Tool = DigFoe
	e.Key("space")
	if len(e.DigLevel().Foes) != 1 {
		t.Fatal("Gegner fehlt")
	}
	e.Key("space")
	if len(e.DigLevel().Foes) != 0 {
		t.Error("Gegner bleibt")
	}
	for range 9 {
		e.Key("a")
	}
	if len(e.DigPlan().Levels) != MaxLevels {
		t.Error("Zahl der Ebenen")
	}
	for range 9 {
		e.Key("x")
	}
	if len(e.DigPlan().Levels) != 1 {
		t.Error("letzte Ebene entfernt")
	}
	e.Key("o")
	if e.Dig != nil || len(e.A.Plans) != 0 {
		t.Error("nicht wieder wie vom Spiel")
	}
}
