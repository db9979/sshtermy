package view

import (
	"os"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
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
	g.S.UI.Screen = game.ScrMap
	_ = os.WriteFile(dir+"/uebersicht.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	g.S.UI.Screen = ""
	for !g.Night() {
		g.Key(".")
	}
	_ = os.WriteFile(dir+"/nacht.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	g.S.UI.Screen = game.ScrSheet
	_ = os.WriteFile(dir+"/held.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	g.S.UI.Screen = game.ScrTalents
	_ = os.WriteFile(dir+"/talente.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/erschaffen.ans", []byte(RenderCreate(Create{Focus: CrClass, Name: "Ilsa Sturmfels", Base: [6]int{8, 14, 13, 15, 12, 10}, Mode: 1, Race: 2, Class: 3}, 132, 40, pal, Options{})), 0o644)
	r := testReport(game.EndDeath, game.Normal)
	g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
	_ = os.WriteFile(dir+"/tod.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	hs := Halls{List: []game.Report{testReport(game.EndDeath, game.Iron), testReport(game.EndRetire, game.Normal)}}
	_ = os.WriteFile(dir+"/hallen.ans", []byte(RenderHalls(hs, 132, 40, pal, Options{})), 0o644)
	data, _ := g.Marshal()
	m, _ := game.Peek(data)
	_ = os.WriteFile(dir+"/konflikt.ans", []byte(RenderConflict(Conflict{Local: m, Remote: m, Device: "laptop"}, 132, 40, pal, Options{})), 0o644)
	g.S.UI.Screen, g.S.Death = "", nil
	g.S.World.Graves = append(g.S.World.Graves, game.Grave{X: g.S.Pos.X + 1, Y: g.S.Pos.Y, Name: "Odo", Salt: 12})
	_ = os.WriteFile(dir+"/grab.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
	g.S.Calm = 0
	if g.Fight() {
		g.Key("l")
		g.Key("l")
		_ = os.WriteFile(dir+"/kampf.ans", []byte(Render(g, 132, 40, pal, Options{})), 0o644)
		_ = os.WriteFile(dir+"/kampf80.ans", []byte(Render(g, 80, 24, pal, Options{})), 0o644)
	}
	lg := lootGame()
	lg.S.UI.Screen, lg.S.UI.Sel = game.ScrInv, game.NumEquip+1
	_ = os.WriteFile(dir+"/inventar.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/inventar80.ans", []byte(Render(lg, 80, 24, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/inventar-gross.ans", []byte(Render(lg, 200, 52, pal, Options{})), 0o644)
	lg.S.UI.Help = true
	_ = os.WriteFile(dir+"/hilfe-gross.ans", []byte(Render(lg, 200, 52, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/hilfe80.ans", []byte(Render(lg, 80, 30, pal, Options{})), 0o644)
	lg.S.UI.Help = false
	lg.S.UI.Screen = ""
	for _, pl := range lg.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			lg.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	lg.Key("e")
	_ = os.WriteFile(dir+"/haendler.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	lg.S.UI.Screen = ""
	lg.Key("q")
	lg.Key("enter")
	_ = os.WriteFile(dir+"/anschlag.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	lg.S.UI.Side, lg.S.UI.Sel = 0, 0
	_ = os.WriteFile(dir+"/auftraege.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	lg.S.UI.Screen = game.ScrRep
	lg.S.World.Rep = map[string]int{"salzgilde": 34, "grauer_orden": 11, "freie_klingen": -27, "rabenkult": -64, "haintreue": 55}
	_ = os.WriteFile(dir+"/ruf.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	lg.S.UI.Screen = ""
	_ = os.WriteFile(dir+"/siedlung.ans", []byte(Render(lg, 132, 40, pal, Options{})), 0o644)
	cg := cryptGame(t)
	_ = os.WriteFile(dir+"/gruft.ans", []byte(Render(cg, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/gruft80.ans", []byte(Render(cg, 80, 24, pal, Options{})), 0o644)
	bumpBoss(t, cg)
	_ = os.WriteFile(dir+"/herrkampf.ans", []byte(Render(cg, 132, 40, pal, Options{})), 0o644)
	vr := testReport(game.EndVictory, game.Normal)
	vr.Cause, vr.CauseArg, vr.Last = "salzloser_koenig", "", []game.Entry{{Kind: game.EvBossDown, Arg: "salzloser_koenig", Arg2: "Graufurt"}}
	cg.S.Death, cg.S.UI.Screen = &vr, game.ScrDeath
	_ = os.WriteFile(dir+"/sieg.ans", []byte(Render(cg, 132, 40, pal, Options{})), 0o644)
	zg := lootGame()
	zg.S.Hero.Spells = append(zg.S.Hero.Spells, "funkenregen", "eishauch", "kettenblitz", "reifpanzer", "feuerball", "frostnova")
	zg.S.Hero.Level = 10
	zg.S.Hero.Inv = append(zg.S.Hero.Inv, game.Item{Base: "zauberrolle", Lvl: 8, N: 1, Spell: "frostnova"})
	zg.Key("z")
	for i, sp := range zg.BookRows() {
		if sp.ID == "feuerball" {
			zg.S.UI.Sel = i
		}
	}
	_ = os.WriteFile(dir+"/zauberbuch.ans", []byte(Render(zg, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/zauberbuch80.ans", []byte(Render(zg, 80, 24, pal, Options{})), 0o644)
	zg.Key("enter")
	zg.S.UI.Screen = game.ScrInv
	for i, r := range zg.InvRows() {
		if r.Idx == len(zg.S.Hero.Inv)-1 {
			zg.S.UI.Sel = i
		}
	}
	_ = os.WriteFile(dir+"/rolle.ans", []byte(Render(zg, 132, 40, pal, Options{})), 0o644)
	zg.S.UI.Screen = ""
	zg.S.Calm = 0
	if zg.Fight() {
		_ = os.WriteFile(dir+"/zauberkampf.ans", []byte(Render(zg, 132, 40, pal, Options{})), 0o644)
	}
	sg := lootGame()
	sg.S.World.Story.Pages = []int{0, 1}
	sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	_ = os.WriteFile(dir+"/hauptziel.ans", []byte(Render(sg, 132, 40, pal, Options{})), 0o644)
	sg.Key("g")
	_ = os.WriteFile(dir+"/geschichte.ans", []byte(Render(sg, 132, 40, pal, Options{})), 0o644)
	for sg.Act() != "wahl" {
		sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	}
	sg.S.World.Story.Pages = []int{0, 1, 2, 3}
	sg.S.UI.Sel = 2
	_ = os.WriteFile(dir+"/wahl.ans", []byte(Render(sg, 132, 40, pal, Options{})), 0o644)
	er := testReport(game.EndVictory, game.Normal)
	er.Cause, er.CauseArg, er.Last = "salzloser_koenig", "haintreue", nil
	sg.S.Death, sg.S.UI.Screen = &er, game.ScrDeath
	_ = os.WriteFile(dir+"/ende.ans", []byte(Render(sg, 132, 40, pal, Options{})), 0o644)
	wg := craftGame()
	wg.Key("w")
	_ = os.WriteFile(dir+"/werkbank.ans", []byte(Render(wg, 132, 40, pal, Options{})), 0o644)
	wg.S.UI.Side = 1
	for i, r := range wg.GearRows() {
		if r.Idx >= 0 && wg.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
			wg.S.UI.Sel = i
		}
	}
	_ = os.WriteFile(dir+"/sockel.ans", []byte(Render(wg, 132, 40, pal, Options{})), 0o644)
	wg.S.UI.Side, wg.S.UI.Sel = 2, 8
	_ = os.WriteFile(dir+"/beutel.ans", []byte(Render(wg, 132, 40, pal, Options{})), 0o644)
	wg.S.UI.Screen, wg.S.UI.Side, wg.S.UI.Sel = game.ScrInv, 0, 0
	for i, r := range wg.InvRows() {
		if r.Idx >= 0 && wg.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
			wg.S.UI.Sel = i
		}
	}
	_ = os.WriteFile(dir+"/inventar-bild.ans", []byte(Render(wg, 132, 40, pal, Options{})), 0o644)
	tg := townGame(world.Village)
	_ = os.WriteFile(dir+"/dorf.ans", []byte(Render(tg, 132, 40, pal, Options{})), 0o644)
	talk(tg, "wirt")
	tg.Talk("news")
	_ = os.WriteFile(dir+"/gespraech.ans", []byte(Render(tg, 132, 40, pal, Options{})), 0o644)
	sg2 := townGame(world.Town)
	talk(sg2, "lehrerin")
	_ = os.WriteFile(dir+"/stadt.ans", []byte(Render(sg2, 132, 40, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/dorf80.ans", []byte(Render(tg, 80, 24, pal, Options{})), 0o644)
	_ = os.WriteFile(dir+"/setup.ans", []byte(RenderSetup(Setup{Seed: "moos-rabe-137-mond", Size: "mittel", CanCancel: true}, 132, 40, pal, Options{})), 0o644)
}
