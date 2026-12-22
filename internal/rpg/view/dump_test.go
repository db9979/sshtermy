package view

import (
	"fmt"
	"os"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestDumpShots: RPG_DUMP=/ordner schreibt alle Ansichten als .ans (für
// Bilder mit ansi2html).
func TestDumpShots(t *testing.T) {
	dir := os.Getenv("RPG_DUMP")
	if dir == "" {
		t.Skip()
	}
	for _, sh := range shots(t) {
		_ = os.WriteFile(dir+"/"+sh.name+".ans", []byte(sh.out), 0o644)
	}
}

type shot struct{ name, out string }

// shots: alle wichtigen Ansichten des Spiels, einmal durchgespielt.
func shots(t *testing.T) []shot {
	t.Helper()
	var out []shot
	put := func(name, s string) { out = append(out, shot{name, s}) }
	g := testGame()
	g.S.UI.Tour = 0 // sein Gegner stünde im Weg
	for range 40 {
		g.Key("l")
		g.Key("u")
	}
	put("gegend", Render(g, 132, 40, pal, Options{}))
	put("gegend80", Render(g, 80, 24, pal, Options{}))
	put("gegend96", Render(g, 96, 24, pal, Options{}))
	put("gegend-hoch", Render(g, 110, 64, pal, Options{}))
	put("gegend-breit-hoch", Render(g, 150, 56, pal, Options{}))
	g.S.UI.Zoom = 1
	put("gegend-zoom1", Render(g, 132, 40, pal, Options{}))
	g.S.UI.Zoom = 2
	put("gegend-zoom2", Render(g, 132, 40, pal, Options{}))
	g.S.UI.Zoom = 0
	g.S.PlaySeconds = game.LegendAuto
	put("gegend-eingeklappt", Render(g, 132, 40, pal, Options{}))
	g.S.PlaySeconds = 0
	g.S.UI.Screen = game.ScrMap
	put("uebersicht", Render(g, 132, 40, pal, Options{}))
	g.S.UI.Screen = ""
	tv := travelGame()
	tv.S.UI.Sel = 2
	put("reiseziele", Render(tv, 132, 40, pal, Options{}))
	put("reiseziele80", Render(tv, 80, 24, pal, Options{}))
	tv.S.UI.Screen = ""
	put("wegmarke", Render(tv, 132, 40, pal, Options{}))
	for !g.Night() {
		g.Key(".")
	}
	put("nacht", Render(g, 132, 40, pal, Options{}))
	g.S.UI.Screen = game.ScrSheet
	g.S.Hero.AttrPts = 1
	put("held", Render(g, 132, 40, pal, Options{}))
	put("held100", Render(g, 100, 40, pal, Options{}))
	put("held80", Render(g, 80, 24, pal, Options{}))
	g.S.UI.Screen = game.ScrTalents
	g.S.Hero.TalentPts = 1
	put("talente", Render(g, 132, 40, pal, Options{}))
	tl := lootGame()
	tl.S.Hero.Level, tl.S.Hero.TalentPts = 9, 5
	cl, _ := content.Get().Class(tl.S.Hero.Class)
	for _, x := range content.Get().TreeTalents(cl.Trees[0])[:4] {
		tl.S.Hero.Learn(x.ID)
	}
	tl.S.UI.Screen, tl.S.UI.Sel = game.ScrTalents, 5
	put("talente-kniff", Render(tl, 132, 40, pal, Options{}))
	put("talente80", Render(tl, 80, 24, pal, Options{}))
	put("erschaffen", RenderCreate(Create{Focus: CrClass, Name: "Ilsa Sturmfels", Base: [6]int{8, 14, 13, 15, 12, 10}, Mode: 1, Race: 2, Class: 3}, 132, 40, pal, Options{}))
	r := testReport(game.EndDeath, game.Normal)
	g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
	put("tod", Render(g, 132, 40, pal, Options{}))
	hs := Halls{List: []game.Report{testReport(game.EndDeath, game.Iron), testReport(game.EndRetire, game.Normal)}}
	put("hallen", RenderHalls(hs, 132, 40, pal, Options{}))
	data, _ := g.Marshal()
	m, _ := game.Peek(data)
	put("konflikt", RenderConflict(Conflict{Local: m, Remote: m, Device: "laptop"}, 132, 40, pal, Options{}))
	g.S.UI.Screen, g.S.Death = "", nil
	g.S.World.Graves = append(g.S.World.Graves, game.Grave{X: g.S.Pos.X + 1, Y: g.S.Pos.Y, Name: "Odo", Salt: 12})
	put("grab", Render(g, 132, 40, pal, Options{}))
	g.S.Calm = 0
	if g.Fight() {
		g.Key("l")
		g.Key("l")
		put("kampf", Render(g, 132, 40, pal, Options{}))
		put("kampf-gross", Render(g, 180, 50, pal, Options{}))
		put("kampf100", Render(g, 100, 34, pal, Options{}))
		put("kampf80", Render(g, 80, 24, pal, Options{}))
		b := g.S.Battle
		b.Units[0].Cond = map[string]int{game.CondBless: 3, game.CondPoison: 2}
		if b.Target > 0 {
			b.Units[b.Target].Cond = map[string]int{game.CondStun: 1, game.CondCurse: 3, game.CondBleed: 2}
		}
		put("kampf-zustand", Render(g, 132, 40, pal, Options{}))
		b = g.S.Battle
		if b != nil {
			b.Fx = []game.Fx{{Unit: 0, Dmg: 3, Kind: game.FxHurt}, {Unit: 1, Dmg: 7, Kind: game.FxHit}}
			b.Ambush, b.Round = true, 1
			put("kampf-treffer", Render(g, 132, 40, pal, Options{Flash: true}))
			b.Fx, b.Ambush = nil, false
		}
	}
	lg := lootGame()
	lg.S.UI.Screen, lg.S.UI.Sel = game.ScrInv, game.NumEquip+1
	put("inventar", Render(lg, 132, 40, pal, Options{}))
	put("inventar80", Render(lg, 80, 24, pal, Options{}))
	put("inventar-gross", Render(lg, 200, 52, pal, Options{}))
	lg.S.UI.Help = true
	put("hilfe-gross", Render(lg, 200, 52, pal, Options{}))
	put("hilfe80", Render(lg, 80, 30, pal, Options{}))
	lg.S.UI.Help = false
	lg.S.UI.Screen = ""
	for _, pl := range lg.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			lg.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	lg.Key("e")
	mg := lootGame()
	mg.S.Hero.Level = 9
	for n, u := range content.Get().Items.Uniques {
		if u.Mythic && n%2 == 0 || !u.Mythic && n%3 == 0 {
			if mg.S.Finds == nil {
				mg.S.Finds = map[string]game.Find{}
			}
			mg.S.Finds[u.ID] = game.Find{Hero: "Ilsa Sturmfels", Day: 12, Lvl: 7}
		}
	}
	rh := &mg.S.Hero
	rh.AttrPts, rh.TalentPts = 1, 1
	mg.S.Rise = &game.Rise{From: rh.Level - 1, To: rh.Level, HP: [2]int{rh.MaxHP() - 6, rh.MaxHP()}, MP: [2]int{rh.MaxMP() - 2, rh.MaxMP()}, SP: [2]int{rh.MaxSP() - 1, rh.MaxSP()}, Prof: [2]int{2, 3}, Learnt: rh.Spells[:1]}
	mg.S.UI.Screen, mg.S.UI.Sel = game.ScrRise, 3
	put("aufstieg", Render(mg, 132, 40, pal, Options{}))
	put("aufstieg80", Render(mg, 80, 24, pal, Options{}))
	mg.S.Rise = nil
	mg.GiveChest()
	put("erbtruhe", Render(mg, 132, 40, pal, Options{}))
	put("erbtruhe80", Render(mg, 80, 24, pal, Options{}))
	mg.S.World.Heirs = []game.Heir{{Item: game.Item{Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 14, Dur: 60, MaxDur: 60}, From: "Brun der Alte", Run: "x"}}
	mg.S.UI.Sel = 3
	put("erbtruhe-erbe", Render(mg, 132, 40, pal, Options{}))
	mg.S.UI.Screen, mg.S.UI.Sel = game.ScrVault, 0
	put("fundbuch", Render(mg, 132, 40, pal, Options{}))
	put("fundbuch80", Render(mg, 80, 24, pal, Options{}))
	mg.S.Hero.Inv = append([]game.Item{{Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 9, Dur: 60, MaxDur: 60}, {Base: "sternenstab", Rar: content.RarLegendary, Lvl: 9, Dur: 60, MaxDur: 60}}, mg.S.Hero.Inv...)
	mg.S.UI.Screen, mg.S.UI.Sel = game.ScrInv, 9
	put("mythisch", Render(mg, 180, 44, pal, Options{}))
	put("haendler", Render(lg, 132, 40, pal, Options{}))
	lg.S.UI.Screen = ""
	lg.Key("q")
	lg.Key("enter")
	put("anschlag", Render(lg, 132, 40, pal, Options{}))
	lg.S.UI.Side, lg.S.UI.Sel = 0, 0
	put("auftraege", Render(lg, 132, 40, pal, Options{}))
	lg.S.UI.Screen = game.ScrRep
	lg.S.World.Rep = map[string]int{"salzgilde": 34, "grauer_orden": 11, "freie_klingen": -27, "rabenkult": -64, "haintreue": 55}
	put("ruf", Render(lg, 132, 40, pal, Options{}))
	lg.S.UI.Screen = ""
	put("siedlung", Render(lg, 132, 40, pal, Options{}))
	cg := cryptGame(t)
	put("gruft", Render(cg, 132, 40, pal, Options{}))
	put("gruft80", Render(cg, 80, 24, pal, Options{}))
	bumpBoss(t, cg)
	put("herrkampf", Render(cg, 132, 40, pal, Options{}))
	if b := cg.S.Battle; b != nil && len(b.Units) > 1 { // näher, angeschlagen, holt aus
		u := &b.Units[1]
		u.Enemy, u.X, u.Y, u.HP, u.Wind = "knochenfuerst", 5, 4, 18, true
		u.Area = []game.Point{{X: 1, Y: 4}, {X: 2, Y: 4}, {X: 3, Y: 4}, {X: 4, Y: 4}, {X: 3, Y: 3}, {X: 3, Y: 5}}
		put("herrkampf-gross", Render(cg, 180, 50, pal, Options{}))
		u.Wind, u.Area = false, nil
	}
	vr := testReport(game.EndVictory, game.Normal)
	vr.Cause, vr.CauseArg, vr.Last = "salzloser_koenig", "", []game.Entry{{Kind: game.EvBossDown, Arg: "salzloser_koenig", Arg2: "Graufurt"}}
	cg.S.Death, cg.S.UI.Screen = &vr, game.ScrDeath
	put("sieg", Render(cg, 132, 40, pal, Options{}))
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
	put("zauberbuch", Render(zg, 132, 40, pal, Options{}))
	put("zauberbuch80", Render(zg, 80, 24, pal, Options{}))
	zg.Key("enter")
	zg.S.UI.Screen = game.ScrInv
	for i, r := range zg.InvRows() {
		if r.Idx == len(zg.S.Hero.Inv)-1 {
			zg.S.UI.Sel = i
		}
	}
	put("rolle", Render(zg, 132, 40, pal, Options{}))
	zg.S.UI.Screen = ""
	zg.S.Calm = 0
	if zg.Fight() {
		put("zauberkampf", Render(zg, 132, 40, pal, Options{}))
	}
	sg := lootGame()
	sg.S.World.Story.Pages = []int{0, 1}
	sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	put("hauptziel", Render(sg, 132, 40, pal, Options{}))
	sg.Key("g")
	put("geschichte", Render(sg, 132, 40, pal, Options{}))
	for sg.Act() != "wahl" {
		sg.S.World.Bosses = append(sg.S.World.Bosses, sg.StoryGoal())
	}
	sg.S.World.Story.Pages = []int{0, 1, 2, 3}
	sg.S.UI.Sel = 2
	put("wahl", Render(sg, 132, 40, pal, Options{}))
	er := testReport(game.EndVictory, game.Normal)
	er.Cause, er.CauseArg, er.Last = "salzloser_koenig", "haintreue", nil
	sg.S.Death, sg.S.UI.Screen = &er, game.ScrDeath
	put("ende", Render(sg, 132, 40, pal, Options{}))
	for _, k := range game.Stations {
		put("stelle_"+k, Render(spotGame(k), 132, 40, pal, Options{}))
	}
	xg := stationTownGame(game.StAnvil)
	put("stelle_ort", Render(xg, 132, 40, pal, Options{}))
	xg.Key("w")
	put("stelle_werkbank", Render(xg, 132, 40, pal, Options{}))
	xg = cookGame()
	put("stelle_kalt", Render(xg, 132, 40, pal, Options{}))
	put("stelle_gruft", Render(forgeGame(), 132, 40, pal, Options{}))
	xg = campGame(0, 9)
	put("stelle_lager", Render(xg, 132, 40, pal, Options{}))
	wg := craftGame()
	wg.Key("w")
	put("werkbank", Render(wg, 132, 40, pal, Options{}))
	wg.S.UI.Side = 1
	for i, r := range wg.GearRows() {
		if r.Idx >= 0 && wg.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
			wg.S.UI.Sel = i
		}
	}
	put("sockel", Render(wg, 132, 40, pal, Options{}))
	wg.S.UI.Side, wg.S.UI.Sel = 2, 8
	put("beutel", Render(wg, 132, 40, pal, Options{}))
	wg.S.UI.Screen, wg.S.UI.Side, wg.S.UI.Sel = game.ScrInv, 0, 0
	for i, r := range wg.InvRows() {
		if r.Idx >= 0 && wg.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
			wg.S.UI.Sel = i
		}
	}
	put("inventar-bild", Render(wg, 132, 40, pal, Options{}))
	tg := townGame(world.Village)
	put("dorf", Render(tg, 132, 40, pal, Options{}))
	talk(tg, "wirt")
	tg.Talk("news")
	put("gespraech", Render(tg, 132, 40, pal, Options{}))
	sg2 := townGame(world.Town)
	talk(sg2, "lehrerin")
	put("stadt", Render(sg2, 132, 40, pal, Options{}))
	put("dorf80", Render(tg, 80, 24, pal, Options{}))
	put("setup", RenderSetup(Setup{Seed: "moos-rabe-137-mond", Size: "mittel", CanCancel: true}, 132, 40, pal, Options{}))
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		af := afterGame(t)
		n := fmt.Sprint(sz[0])
		put("kampfende"+n, Render(af, sz[0], sz[1], pal, Options{}))
		af.Key("a")
		put("kampfende-leer"+n, Render(af, sz[0], sz[1], pal, Options{}))
	}
	wi := winterGame()
	put("winter-karte", Render(wi, 160, 46, pal, Options{}))
	wi.Key("m")
	put("winter-uebersicht", Render(wi, 160, 46, pal, Options{}))
	wi.S.UI.Screen = ""
	wi.Key("g")
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		put(fmt.Sprint("winter-geschichte", sz[0]), Render(wi, sz[0], sz[1], pal, Options{}))
	}
	mo := crimeGame()
	sel := mo.S.UI.Sel
	mo.Key("g")
	mo.S.UI.Sel = sel
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		put(fmt.Sprint("mord-geschichte", sz[0]), Render(mo, sz[0], sz[1], pal, Options{}))
		put(fmt.Sprint("geschichtenwahl", sz[0]), RenderTales(Tales{Sel: 1, Back: true, Seen: []string{"haintreue"}}, sz[0], sz[1], pal, Options{}))
	}
	put("welten", RenderWorlds(testWorlds(4), 132, 40, pal, Options{}))
	bl := bloodGame()
	bl.Key("g")
	dp := deepGame()
	dp.S.UI.Tour = 0
	put("hinab-lager", Render(dp, 160, 46, pal, Options{}))
	dp.Key("g")
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		put(fmt.Sprint("blut-geschichte", sz[0]), Render(bl, sz[0], sz[1], pal, Options{}))
		put(fmt.Sprint("hinab-geschichte", sz[0]), Render(dp, sz[0], sz[1], pal, Options{}))
	}
	wa, wc := warGame(), taleGame(game.TaleWar)
	wa.S.UI.Tour = 0
	put("banner-karte", Render(wa, 160, 46, pal, Options{}))
	wa.Key("g")
	wc.Key("g")
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		put(fmt.Sprint("banner-geschichte", sz[0]), Render(wa, sz[0], sz[1], pal, Options{}))
		put(fmt.Sprint("banner-wahl", sz[0]), Render(wc, sz[0], sz[1], pal, Options{}))
	}
	wa.Storm()
	put("banner-sturm", Render(wa, 132, 40, pal, Options{}))
	bg := bookGame()
	bg.Key("B")
	bg.S.UI.Sel = 7
	put("bestiarium", Render(bg, 132, 40, pal, Options{}))
	put("bestiarium80", Render(bg, 80, 24, pal, Options{}))
	bg.Key("esc")
	bg.Key("L")
	put("lebenslauf", Render(bg, 132, 40, pal, Options{}))
	bg.Key("esc")
	bg.Key("i")
	put("waage", Render(bg, 132, 40, pal, Options{}))
	mg = mutGame()
	rg := lootGame()
	rg.S.Hero.Level, rg.S.Hero.Salt = 6, 140
	rg.S.Hero.Restore()
	rg.Fight()
	if b := rg.S.Battle; b != nil {
		b.Units = append(b.Units[:1:1], game.Unit{Enemy: "todesritter", N: 1, X: 6, Y: 3, HP: 41}, game.Unit{Enemy: "kultist", N: 1, X: 7, Y: 4, HP: 9}, game.Unit{Enemy: "wolf", N: 1, X: 3, Y: 2, HP: 11})
		b.Units[0].X, b.Units[0].Y, b.Target = 3, 3, 2
		b.Order = []int{0, 1, 2, 3}
		b.Fx = []game.Fx{{Unit: 1, Dmg: 9, Kind: game.FxHeal}}
		put("rollen", Render(rg, 132, 40, pal, Options{}))
	}
	cp := townGame(world.Village)
	cp.S.Hero.Salt = 180
	cp.S.UI.Screen = game.ScrPal
	put("gefaehrten-taverne", Render(cp, 132, 40, pal, Options{}))
	cp.Key("enter")
	cp.S.Hero.Pal.Wins, cp.S.Hero.Pal.HP = 14, 8
	put("gefaehrte", Render(cp, 132, 40, pal, Options{}))
	cp.S.Town, cp.S.UI.Screen = nil, ""
	cp.S.Hero.Restore()
	cp.Fight()
	put("gefaehrte-kampf", Render(cp, 132, 40, pal, Options{}))
	ag := abyssGame(5)
	ag.S.Hard = game.HardHard + 3
	put("abgrund-tor", Render(ag, 132, 40, pal, Options{}))
	ag.Key(">")
	put("abgrund", Render(ag, 132, 40, pal, Options{}))
	ar := testReport(game.EndVictory, game.Normal)
	ar.Cause, ar.CauseArg = "salzloser_koenig", "haintreue"
	ag.S.Crypt, ag.S.Death, ag.S.UI.Screen = nil, &ar, game.ScrDeath
	put("sieg-weiter", Render(ag, 132, 44, pal, Options{}))
	at := NewTales([]string{"haintreue"}, game.HardHard+7, true)
	at.Grades = 7
	put("salzgrade", RenderTales(*at, 132, 40, pal, Options{}))
	put("mutation", Render(mg, 132, 40, pal, Options{}))
	put("mutation80", Render(mg, 80, 24, pal, Options{}))
	mg.Key("esc")
	put("mutation-karte", Render(mg, 132, 40, pal, Options{}))
	mg.S.Hero.Muts = []string{"hoerner", "federn", "kristall"}
	mg.Key("c")
	put("mutation-bogen", Render(mg, 132, 40, pal, Options{}))
	put("mutation-galerie", mutGallery(pal))
	put("umgebung", Render(hazardGame(), 132, 40, pal, Options{}))
	kg := cookGame()
	put("kampf-reden", Render(hazardGame(), 132, 40, pal, Options{}))
	put("kochen", Render(kg, 132, 40, pal, Options{}))
	put("kochen80", Render(kg, 80, 24, pal, Options{}))
	kg.S.UI.Sel = 7
	put("kochen-unbekannt", Render(kg, 132, 40, pal, Options{}))
	kg.Key("esc")
	put("kochen-karte", Render(kg, 132, 40, pal, Options{}))
	kg.Key("G")
	put("geheimnisse", Render(kg, 132, 40, pal, Options{}))
	put("geheimnisse80", Render(kg, 80, 24, pal, Options{}))
	pg := hazardGame()
	pg.S.Hero.Food = map[string]int{"fleisch": 2}
	pg.Key("a")
	put("reden", Render(pg, 132, 40, pal, Options{}))
	for _, z := range []int{game.ZoneBad, game.ZoneDead} {
		zg := roamGame(z)
		put(fmt.Sprint("zone", z), Render(zg, 160, 46, pal, Options{}))
		if z == game.ZoneDead {
			for i := range zg.S.World.Seen {
				zg.S.World.Seen[i] = 0xff
			}
			zg.Key("m")
			put("zonen-uebersicht", Render(zg, 160, 46, pal, Options{}))
		}
	}
	{
		ag := roamGame(game.ZoneWild)
		ag.S.Roam = nil
		put("rabenpost", Render(ag, 160, 46, pal, Options{Alert: &Alert{Key: "F10", Tab: "db1", Text: "wartet auf ja/nein", More: "+1", Wait: true}}))
	}
	for _, kind := range game.Riddles {
		rg := riddleGame(kind)
		rg.Key("h")
		switch kind {
		case game.RiddleRunes:
			for _, k := range []string{"1", "2", "3", "enter", "2", "4", "5", "enter", "1"} {
				rg.Key(k)
			}
		case game.RiddleScale:
			for _, k := range []string{"1", "2", "3", "4", "4", "5", "5", "6", "6", "w", "1"} {
				rg.Key(k)
			}
		}
		put("raetsel-"+kind, Render(rg, 132, 40, pal, Options{}))
	}
	for _, x := range []struct {
		name, story string
		opt         int
	}{{"weiche-gift", "kraeuter", -1}, {"weiche-ritter", "raubritter", -1}, {"weiche-gewaehlt", "vollmond", 1}, {"weiche-folge", "salz_der_toten", 1}, {"weiche-kampf", "weisser_waechter", 0}} {
		put(x.name, Render(fateGame(x.story, x.opt, x.name == "weiche-folge" || x.name == "weiche-kampf"), 132, 40, pal, Options{}))
	}
	for s, name := range []string{"herbst", "winter", "fruehling", "sommer"} {
		put("jahr-"+name, Render(seasonGame(s), 150, 44, pal, Options{}))
	}
	trk := trekGame(6)
	put("reise-pferd", Render(trk, 132, 40, pal, Options{}))
	put("reise-lager", Render(campGame(0, 7), 132, 40, pal, Options{}))
	put("reise-truhe", Render(campGame(2, 0), 132, 40, pal, Options{}))
	cmp := campGame(0, 0)
	cmp.Key("esc")
	put("lager-karte", Render(cmp, 150, 44, pal, Options{}))
	put("weiche-liste", Render(fateListGame(), 132, 40, pal, Options{}))
	put("runenworte", Render(wordGame(), 132, 40, pal, Options{}))
	gb := shopGame()
	put("haendler", Render(gb, 132, 40, pal, Options{}))
	gb.Key("G")
	put("gluecksspiel-vorher", Render(gb, 132, 40, pal, Options{}))
	gb.Key("enter")
	put("gluecksspiel", Render(gb, 132, 40, pal, Options{}))
	sch := shrineGame("blut", 6)
	sch.S.UI.Tour = 0
	put("schrein-gruft", Render(sch, 160, 46, pal, Options{}))
	sch.Key("enter")
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		put(fmt.Sprint("schrein", sz[0]), Render(sch, sz[0], sz[1], pal, Options{}))
	}
	sch = shrineGame("fehde", 6)
	sch.S.UI.Tour = 0
	sch.S.Hero.Boon = &game.Boon{ID: "stein", Left: 3}
	sch.Key("enter")
	sch.Key("enter")
	put("anfuehrer-kampf", Render(sch, 160, 46, pal, Options{}))
	bl.S.UI.Screen = ""
	bl.Duel()
	put("blut-kampf", Render(bl, 132, 40, pal, Options{}))
	put("geschichtenwahl-blut", RenderTales(Tales{Sel: 5, Blood: bl.Echo()}, 132, 40, pal, Options{}))
	put("geschichtenwahl-zu", RenderTales(Tales{Sel: 5}, 132, 40, pal, Options{}))
	put("geschichtenwahl-los", RenderTales(Tales{Sel: len(content.Get().Tales.List)}, 132, 40, pal, Options{}))
	we := testReport(game.EndVictory, game.Normal)
	we.Cause, we.CauseArg, we.Tale, we.Last = "frostkoenigin", "w_halb", "winter", nil
	wi.S.Death, wi.S.UI.Screen = &we, game.ScrDeath
	put("winter-ende", Render(wi, 132, 44, pal, Options{}))
	tro := trophyGame()
	put("erfolge", Render(tro, 132, 44, pal, Options{}))
	put("erfolge80", Render(tro, 80, 24, pal, Options{}))
	put("tageslauf", RenderDaily(testDaily(), 132, 44, pal, Options{}))
	put("tageslauf80", RenderDaily(testDaily(), 80, 24, pal, Options{}))
	roundG := roundGame()
	roundV := testRound()
	roundV.Sel = 2
	put("runde_mitspieler", RenderRound(roundV, roundG, 132, 44, pal, Options{}))
	roundV.Tab, roundV.Sel = RoundTraces, 3
	put("runde_spuren", RenderRound(roundV, roundG, 132, 44, pal, Options{}))
	roundV.Tab, roundV.Sel = RoundParcels, 0
	put("runde_pakete", RenderRound(roundV, roundG, 132, 44, pal, Options{}))
	roundV.Tab, roundV.Sel = RoundSetup, 3
	put("runde_einrichten", RenderRound(roundV, roundG, 132, 44, pal, Options{}))
	put("runde80", RenderRound(roundV, roundG, 80, 24, pal, Options{}))
	put("runde_neu", RenderRound(Round{Name: "Dominik", Where: "~/OneDrive", Sel: 1, Now: roundNow}, roundG, 132, 44, pal, Options{}))
	put("ki_schalter", RenderTell(Tell{On: [TellCount]bool{true, true}, Sel: 1, Ready: true, Where: "claude-sonnet-5-6 · api.anthropic.com"}, 132, 44, pal, Options{}))
	put("ki_saga", RenderSaga(Saga{R: game.Report{Name: "Ilsa Sturmfels", Race: "elf", Class: "waldlaeufer", Level: 11, Day: 42, End: game.EndVictory, Saga: testSaga}}, 132, 44, pal, Options{}))
	put("ki_gespraech", Render(askGame(), 132, 44, pal, Options{}))
	put("runde_grab", Render(atTrace(0), 132, 44, pal, Options{}))
	put("runde_stein", Render(atTrace(2), 132, 44, pal, Options{}))
	return out
}
