package view

import (
	"os"
	"testing"
)

func TestDumpShots(t *testing.T) {
	dir := os.Getenv("RPG_DUMP")
	if dir == "" {
		t.Skip()
	}
	g := testGame()
	for range 40 {
		g.Key("l")
		g.Key("u")
	}
	_ = os.WriteFile(dir+"/gegend.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/gegend80.ans", []byte(Render(g, 80, 24, pal, Options{})), 0o644)
	g.S.UI.Map = true
	_ = os.WriteFile(dir+"/uebersicht.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	g.S.UI.Map = false
	for !g.Night() {
		g.Key(".")
	}
	_ = os.WriteFile(dir+"/nacht.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/setup.ans", []byte(RenderSetup(Setup{Seed: "moos-rabe-137-mond", Size: "mittel", CanCancel: true}, 132, 40, pal, Options{})), 0o644)
}
