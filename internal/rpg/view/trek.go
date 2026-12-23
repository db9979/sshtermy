package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Reise und Lager (Z): Jahreszeit, Reittiere, Boot und Lager als Liste mit
// Bild; an der Lagertruhe dazu zwei Reiter zum Einlagern und Herausnehmen.

var campFg = hexc("#ffb86c")

// SeasonName: Name der Jahreszeit.
func SeasonName(s int) string {
	switch s {
	case game.Winter:
		return i18n.T("Winter")
	case game.Spring:
		return i18n.T("Frühling")
	case game.Summer:
		return i18n.T("Sommer")
	}
	return i18n.T("Herbst")
}

func seasonText(s int) (good, bad string) {
	switch s {
	case game.Winter:
		return i18n.T("Flaches Wasser ist zugefroren: du kannst hinüber."), i18n.T("Schnee macht jeden Weg ein Viertel länger, beim Rasten findest du kaum etwas, der Garten ruht.")
	case game.Spring:
		return i18n.T("Rehe und Hasen sind oft unterwegs."), i18n.T("Das Moor ist nach der Schmelze noch zäher.")
	case game.Summer:
		return i18n.T("Die Luft ist klar: du siehst ein Feld weiter."), i18n.T("Hitze: Heide und Sand kosten ein Viertel mehr Zeit.")
	}
	return i18n.T("Erntezeit: beim Rasten findest du öfter Zutaten."), i18n.T("Der Winter steht vor der Tür. Leg dir Vorräte an.")
}

// seasonTint: Farben der Karte je Jahreszeit.
func seasonTint(b world.Biome, s int, ice bool, bg, fg rgb) (rgb, rgb) {
	switch s {
	case game.Autumn:
		switch b {
		case world.Forest:
			return bg.mix(hexc("#7a3f16"), 0.42), fg.mix(hexc("#e08a35"), 0.75)
		case world.Plain, world.Swamp:
			return bg.mix(hexc("#8a6a2a"), 0.22), fg.mix(hexc("#d0a050"), 0.35)
		}
	case game.Winter:
		switch {
		case b == world.Water && ice:
			return bg.mix(hexc("#a8c8e0"), 0.62), fg.mix(hexc("#e8f4ff"), 0.6)
		case b == world.Forest:
			return bg.mix(hexc("#c4cedb"), 0.38), fg.mix(hexc("#f2f6fb"), 0.45)
		case b != world.Water && b != world.Deep && b != world.Snow:
			return bg.mix(hexc("#d5dce6"), 0.52), fg.mix(hexc("#8a96a8"), 0.5)
		}
	case game.Spring:
		switch b {
		case world.Plain, world.Steppe:
			return bg.mix(hexc("#5f9a3a"), 0.25), fg.mix(hexc("#f5a0c0"), 0.6)
		case world.Forest:
			return bg.mix(hexc("#3f7a35"), 0.25), fg.mix(hexc("#a5e07a"), 0.4)
		}
	case game.Summer:
		switch b {
		case world.Steppe, world.Plain:
			return bg.mix(hexc("#b09a3a"), 0.2), fg.mix(hexc("#ffd75f"), 0.35)
		}
	}
	return bg, fg
}

// trekName: Name einer Zeile.
func trekName(id string) string {
	switch id {
	case game.TrekPony:
		return i18n.T("Pony")
	case game.TrekMule:
		return i18n.T("Maultier")
	case game.TrekHorse:
		return i18n.T("Pferd")
	case game.TrekBoat:
		return i18n.T("Faltboot")
	case game.TrekCamp:
		return i18n.T("Eigenes Lager")
	case game.TrekChest:
		return i18n.T("Lagertruhe")
	case game.TrekGarden:
		return i18n.T("Kräutergarten")
	case game.TrekHearth:
		return i18n.T("Feuerstelle")
	case game.TrekAnvil:
		return i18n.T("Amboss")
	case game.TrekKettle:
		return i18n.T("Kessel")
	}
	return i18n.T("Jahreszeit")
}

func trekText(id string) string {
	switch id {
	case game.TrekPony:
		return i18n.T("Klein, zäh und mit allem zufrieden.")
	case game.TrekMule:
		return i18n.T("Trägt, was du nicht tragen willst, und hat zu allem eine Meinung.")
	case game.TrekHorse:
		return i18n.T("Das schnellste Tier am Markt. Es frisst auch so.")
	case game.TrekBoat:
		return i18n.T("Leinen über Weidenholz, passt auf den Rücken. Damit kommst du über flaches Wasser, und dort greift dich niemand an. Bei Sturm bleibt es an Land.")
	case game.TrekCamp:
		return i18n.T("Ein Zelt in der Wildnis, das dir gehört. Enter am Lager: schlafen bis zum Morgen, dann bist du wieder ganz gesund. Du kannst es später versetzen.")
	case game.TrekChest:
		return fmt.Sprintf(i18n.T("Platz für %d Stücke, die du nicht mitschleppen willst."), game.StashMax)
	case game.TrekGarden:
		return i18n.T("Alle drei Tage reift eine Ernte, höchstens vier warten auf dich. Du erntest beim Schlafen. Im Winter wächst nichts.")
	case game.TrekAnvil:
		return i18n.T("Schwer, laut und ganz dein: schmieden, bohren und Steine einsetzen im eigenen Lager.")
	case game.TrekKettle:
		return i18n.T("Hängt über dem Feuer und braut Heil- und Manatränke, ohne dass jemand zusieht.")
	}
	return i18n.T("Was du am eigenen Feuer kochst, wirkt zwei Kämpfe länger.")
}

// trekWhy: warum es gerade nicht geht.
func trekWhy(why string) string {
	switch why {
	case "deep":
		return i18n.T("Unten im Schacht nützt das nichts.")
	case "town":
		return i18n.T("Das gibt es nur in Dörfern und Städten.")
	case "shunned":
		return i18n.T("Hier verkauft dir niemand etwas.")
	case "shore":
		return i18n.T("Boote gibt es nur in Orten am Wasser.")
	case "wild":
		return i18n.T("Ein Lager braucht freies Feld, keinen Ort und keinen Berghang.")
	case "zone":
		return i18n.T("Hier ist es zu gefährlich für ein Lager.")
	case "camp":
		return i18n.T("Dafür musst du an deinem Lager stehen.")
	case "salt":
		return i18n.T("Dafür fehlt dir Salz.")
	case "have":
		return i18n.T("Hast du schon.")
	case "full":
		return i18n.T("Die Lagertruhe ist voll.")
	case "bag":
		return i18n.T("Dein Gepäck ist voll.")
	}
	return ""
}

// campArt: das eigene Lager mit allem, was schon steht; id ist gewählt.
func campArt(g *game.Game, id string) Art {
	switch id {
	case game.TrekCamp, game.TrekChest, game.TrekGarden, game.TrekHearth, game.TrekAnvil, game.TrekKettle:
	default:
		return Art{}
	}
	var have []string
	for _, x := range game.TrekItems {
		if x != game.TrekSeason && x != game.TrekBoat && g.HasTrek(x) {
			have = append(have, x)
		}
	}
	return Art{ID: fmt.Sprintf("hof/%d/%s/%s", g.Season(), strings.Join(have, "+"), id)}
}

// trekDetail: rechte Spalte.
func trekDetail(g *game.Game, id string, w, room int, pic bool, st sty) []string {
	var out []string
	add := func(style func(...string) string, s string) {
		for _, l := range wrap(s, w) {
			out = append(out, style(l))
		}
	}
	sprite := "n/t_" + id
	if id == game.TrekSeason {
		sprite += strconv.Itoa(g.Season())
		add(st.gold.Render, SeasonName(g.Season()))
	} else {
		add(st.gold.Render, trekName(id))
	}
	head := out
	out = nil
	done := func() []string {
		if !pic {
			return append(head, out...)
		}
		if a := campArt(g, id); a.ID != "" {
			if p := a.wide(w, room-len(head)-len(out)-1, st.base); p != nil {
				return append(append(append(head, p...), ""), out...)
			}
		}
		return fillPic(sprite, head, out, w, room, st)
	}
	if id == game.TrekSeason {
		good, bad := seasonText(g.Season())
		add(st.ok.Render, "+ "+good)
		add(st.danger.Render, "− "+bad)
		if n := g.SeasonLeft(); n > 0 {
			out = append(out, "")
			next := SeasonName((g.Season() + 1) % game.NumSeasons)
			if n == 1 {
				add(st.muted.Render, fmt.Sprintf(i18n.T("Morgen beginnt: %s"), next))
			} else {
				add(st.muted.Render, fmt.Sprintf(i18n.T("In %d Tagen beginnt: %s"), n, next))
			}
		}
		return done()
	}
	add(st.text.Render, trekText(id))
	if b, ok := game.Beasts[id]; ok {
		out = append(out, "")
		add(st.ok.Render, fmt.Sprintf(i18n.T("%d %% schneller auf offenem Land, im Gelände die Hälfte"), b.Speed))
		add(st.ok.Render, fmt.Sprintf(i18n.T("trägt %s kg mehr"), kg(b.Carry)))
		add(st.danger.Render, fmt.Sprintf(i18n.T("frisst %d Salz je Woche, sonst läuft es davon"), b.Fodder))
	}
	out = append(out, "")
	h := &g.S.Hero
	switch {
	case id == game.TrekCamp && g.HasTrek(id):
		p := game.Point{X: h.Camp.X, Y: h.Camp.Y}
		if p == g.S.Pos {
			add(st.accent.Render, i18n.T("Dein Lager ist hier."))
		} else {
			add(st.accent.Render, fmt.Sprintf(i18n.T("Dein Lager: %s nach %s"), fields(game.Dist(p, g.S.Pos)), DirName(game.DirKey(p.X-g.S.Pos.X, p.Y-g.S.Pos.Y))))
		}
	case id == game.TrekGarden && g.HasTrek(id):
		add(st.accent.Render, fmt.Sprintf(i18n.T("Reife Ernten: %d"), g.GardenReady()))
	}
	why := g.TrekBlock(id)
	switch {
	case why != "":
		add(st.muted.Render, trekWhy(why))
	case h.Mount == id:
		add(st.muted.Render, fmt.Sprintf(i18n.T("Der Händler gibt dir %d Salz zurück."), game.TrekBack(id)))
	case h.Mount != "" && game.Beasts[id].Speed > 0:
		add(st.muted.Render, fmt.Sprintf(i18n.T("Dein altes Tier geht für %d Salz in Zahlung."), game.TrekBack(h.Mount)))
	}
	return done()
}

func trekScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 100)
	h = dlgH(h)
	ui := &g.S.UI
	hero := &g.S.Hero
	leftW := min(46, max(18, iw/2-2))
	rightW := iw - leftW - 3
	if iw < 60 {
		leftW, rightW = iw, iw
	}
	side := ui.Side
	if !g.StashOpen() {
		side = 0
	}
	var lines, left, right []string
	if g.StashOpen() {
		tab := func(s string, i int) string {
			if i == side {
				return o.tab(st.accent.Render("["+s+"]"), i)
			}
			return o.tab(st.muted.Render(s), i)
		}
		lines = append(lines, tab(i18n.T("Reise"), 0)+"  "+tab(i18n.T("Einlagern"), 1)+"  "+
			tab(fmt.Sprintf(i18n.T("Truhe %d/%d"), len(hero.Camp.Stashed), game.StashMax), 2), "")
	}
	mark := func(on bool) string {
		if on {
			return st.accent.Render("▶ ")
		}
		return "  "
	}
	var keys string
	if side == 0 {
		sel := min(max(ui.Sel, 0), len(game.TrekItems)-1)
		for i, id := range game.TrekItems {
			tag, style := "", st.text
			switch {
			case id == game.TrekSeason:
				tag = st.gold.Render(SeasonName(g.Season()))
			case g.HasTrek(id):
				tag = st.ok.Render("✓ " + i18n.T("dein"))
			case g.TrekBlock(id) == "":
				tag = st.gold.Render(fmt.Sprintf(i18n.T("%d Salz"), g.TrekPrice(id)))
			default:
				tag, style = st.muted.Render(fmt.Sprintf(i18n.T("%d Salz"), g.TrekPrice(id))), st.muted
			}
			if i == sel {
				style = st.accent
			}
			left = append(left, st.pick(i == sel, tagged(mark(i == sel)+style.Render(trekName(id)), tag, leftW), leftW, 0, i))
		}
		left = append(left, "", st.muted.Render(fmt.Sprintf(i18n.T("Du hast %d Salz."), hero.Salt)))
		id := game.TrekItems[sel]
		right = trekDetail(g, id, rightW, h-4-len(lines), h >= 22, st)
		keys = i18n.T("↑↓ wählen · Esc zurück")
		if g.TrekBlock(id) == "" {
			switch {
			case ui.Confirm == "sell":
				keys = i18n.T("Enter noch einmal: wirklich verkaufen · Esc zurück")
			case hero.Mount == id:
				keys = i18n.T("↑↓ wählen · Enter verkaufen · Esc zurück")
			case id == game.TrekCamp && hero.Camp != nil:
				keys = i18n.T("↑↓ wählen · Enter hierher versetzen · Esc zurück")
			case id == game.TrekCamp:
				keys = i18n.T("↑↓ wählen · Enter hier aufschlagen · Esc zurück")
			case id == game.TrekChest || id == game.TrekGarden || id == game.TrekHearth:
				keys = i18n.T("↑↓ wählen · Enter bauen · Esc zurück")
			default:
				keys = i18n.T("↑↓ wählen · Enter kaufen · Esc zurück")
			}
		}
		if g.StashOpen() {
			keys += " · " + i18n.T("Tab Truhe")
		}
	} else {
		items := hero.Inv
		keys = i18n.T("↑↓ wählen · Enter einlagern · Tab weiter · Esc zurück")
		if side == 2 {
			items = hero.Camp.Stashed
			keys = i18n.T("↑↓ wählen · Enter herausnehmen · Tab weiter · Esc zurück")
		}
		sel := min(max(ui.Sel, 0), max(0, len(items)-1))
		room := max(1, h-7)
		first := max(0, min(sel-room/2, len(items)-room))
		for i := first; i < min(len(items), first+room); i++ {
			left = append(left, st.pick(i == sel, tagged(mark(i == sel)+itemLabel(items[i], st), st.muted.Render(kg(items[i].Weight())+" kg"), leftW), leftW, side, i))
		}
		if len(items) == 0 {
			left = append(left, st.muted.Render(i18n.T("Hier ist nichts.")))
		} else {
			right = itemDetail(items[sel], rightW, st)
		}
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	if iw >= 60 {
		lines = append(lines, joinH(steady(left, nil, h-2-len(foot)-len(lines)), right, 3)...)
	} else if len(left)+1 < h-2-len(foot) {
		lines = append(append(append(lines, left...), ""), right...)
	} else {
		lines = append(lines, left...)
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Reise und Lager · Z"), st, o)
}

// trekEntry: Protokoll zu Jahreszeit, Reise und Lager.
func trekEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvTour:
		return i18n.T("Die ersten Schritte sind getan. Zum Dank liegen zwei Heiltränke und ein Beutel Salz in deinem Gepäck.")
	case game.EvSeason:
		n, _ := strconv.Atoi(e.Arg)
		good, _ := seasonText(n)
		return fmt.Sprintf(i18n.T("Die Jahreszeit wechselt: %s. %s"), SeasonName(n), good)
	case game.EvTrekBuy:
		return fmt.Sprintf(i18n.T("%s: gehört jetzt dir (%s Salz)."), trekName(e.Arg), e.Arg2)
	case game.EvTrekSell:
		return fmt.Sprintf(i18n.T("%s verkauft für %s Salz."), trekName(e.Arg), e.Arg2)
	case game.EvTrekNo:
		return trekWhy(e.Arg)
	case game.EvFodder:
		return fmt.Sprintf(i18n.T("%s: Futter für eine Woche, %s Salz."), trekName(e.Arg), e.Arg2)
	case game.EvMountGone:
		return fmt.Sprintf(i18n.T("%s: kein Salz für Futter. Es ist davongelaufen."), trekName(e.Arg))
	case game.EvCampPitch:
		return fmt.Sprintf(i18n.T("Du schlägst dein Lager auf (%s Salz)."), e.Arg)
	case game.EvCampSleep:
		return i18n.T("Du schläfst am eigenen Feuer, bis es hell wird. Ausgeruht.")
	case game.EvHarvest:
		return fmt.Sprintf(i18n.T("Aus dem Garten: %s× %s."), e.Arg2, foodName(e.Arg))
	case game.EvStorm:
		return i18n.T("Bei diesem Sturm legst du nicht ab.")
	}
	return ""
}
