package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Ortsplan einer Siedlung mit Leuten und Gesprächen (Meilenstein 10a).

// RoleName: Rolle in der Sprache.
func RoleName(id string) string {
	if r, ok := content.Get().Role(id); ok {
		return r.Name.S()
	}
	return id
}

// fill: Platzhalter {name} in Inhaltstexten ersetzen.
func fill(s string, kv ...string) string {
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+kv[i]+"}", kv[i+1])
	}
	return s
}

// tileLook: Zeichen, Farbe und Grund je Feld; draußen ist der Grund Gras.
type tileLook struct {
	ch     rune
	fg, bg string
}

const lawn, trail, plank = "#1e2a1e", "#3a3226", "#2e2620"

var tileLooks = map[game.TTile]tileLook{
	game.OGrass: {'·', "#5a7a4a", lawn}, game.ORoad: {'·', "#a08a6a", trail}, game.OWall: {'▓', "#8a6a4a", "#4a3a2a"},
	game.OFloor: {' ', "#6a5a4a", plank}, game.ODoor: {'+', "#e0af68", "#4a3a2a"}, game.OTree: {'♣', "#6aaa4a", lawn},
	game.OBoard: {'≡', "#e0b84a", lawn}, game.OWell: {'◎', "#7dcfff", trail}, game.OFence: {'┼', "#9a7a50", lawn},
	game.OGarden: {'"', "#8ab85a", "#33261a"}, game.OStall: {'Π', "#e08a5a", trail}, game.OLamp: {'♦', "#ffd070", trail},
	game.OHay: {'▒', "#c8a850", lawn}, game.OWood: {'=', "#a8784a", lawn}, game.OCart: {'%', "#b08a5a", trail},
	game.OPond:  {'~', "#6ab0e0", "#1a3448"},
	game.ITable: {'■', "#b08050", plank}, game.IBench: {'-', "#9a7048", plank}, game.ICounter: {'█', "#8a5c34", plank},
	game.IHearth: {'▲', "#ff9a50", "#4a2418"}, game.IShelf: {'≡', "#a88058", plank}, game.IBooks: {'≡', "#c07a9a", plank},
	game.IBed: {'▄', "#c8c0d8", plank}, game.IRug: {'░', "#a04448", "#3a2022"}, game.ILoom: {'#', "#c8a878", plank},
	game.ISacks: {'●', "#b89a68", plank}, game.IRack: {'†', "#c0c8d8", plank}, game.ICandle: {'♦', "#ffd070", plank},
	game.IBanner: {'▼', "#c05060", plank}, game.IChest: {'▣', "#e0b84a", plank}, game.IKettle: {'◎', "#80ffb0", plank},
	game.IAnvil: {'■', "#98a0b0", plank}, game.IForge: {'▲', "#ff8040", "#4a2418"}, game.IAltar: {'▲', "#ffe0a0", plank},
	game.IBarrel: {'●', "#a87848", plank},
}

// townTile: Zeichen und Farbe eines Feldes.
func townTile(t game.TTile, night bool) (rune, rgb, rgb) {
	l, ok := tileLooks[t]
	if !ok {
		l = tileLooks[game.OGrass]
	}
	fg, bg := hexc(l.fg), hexc(l.bg)
	if night {
		fg, bg = nightTint(fg), nightTint(bg)
	}
	return l.ch, fg, bg
}

// beastGlyphs: Tiere im Ort.
var beastGlyphs = map[string]rune{"huhn": '•', "schaf": '∩', "hund": '¤', "katze": '^'}

// townMap: Ausschnitt des Orts um den Helden, höchstens w × h Zeichen.
func townMap(g *game.Game, p *game.TownPlan, w, h int, o Options) []string {
	t := g.S.Town
	night := g.Night() && p.House == 0
	w, h = max(1, min(w, p.W)), max(1, min(h, p.H))
	gr := Grid{Plane: "ort", X0: view0(t.X, w, p.W), Y0: view0(t.Y, h, p.H), CW: 1, CH: 1}
	folk := map[game.Point]int{}
	for i := range p.Folk {
		if q, ok := g.FolkSpot(p, i); ok {
			folk[q] = i
		}
	}
	out := make([]string, 0, h)
	for y := gr.Y0; y < gr.Y0+h; y++ {
		var cw cellWriter
		for x := gr.X0; x < gr.X0+w; x++ {
			ch, fg, bg := townTile(p.At(x, y), night)
			bold := false
			if i, ok := folk[game.Point{X: x, Y: y}]; ok {
				ch, fg = '◉', hexc("#b8c0d8")
				if f := p.Folk[i]; f.Beast {
					ch, fg = beastGlyphs[f.Look], hexc("#e0d0b0")
				}
				if t.Folk == i+1 {
					fg, bold = hexc("#e0b84a"), true
				}
			}
			if n := g.NPCAt(p, x, y); n >= 0 {
				ro, _ := content.Get().Role(p.NPCs[n].Role)
				ch, fg, bold = []rune(ro.Glyph)[0], hexc("#7aa2f7"), true
				if t.NPC == n {
					fg = hexc("#e0b84a")
				}
			}
			if x == t.X && y == t.Y {
				ch, fg, bold = '@', hexc("#ffffff"), true
			}
			cw.field(ch, fg, bg, bold)
		}
		out = append(out, cw.String())
	}
	return o.cells(out, gr)
}

// townH: Höhe des Ortes; als Szene darf er das ganze Fenster füllen.
func townH(h int, o Options) int {
	if o.Scene != nil {
		return h
	}
	return dlgH(h)
}

func townScreen(g *game.Game, w, h int, st sty, o Options) []string {
	t := g.S.Town
	p := g.TownPlanNow()
	pl := g.W.Places[t.Place]
	iw := roomW(w, 116)
	sideW := min(max(iw-p.W-3, 34), 46)
	if iw < 78 {
		sideW = 0
	}
	if o.Scene != nil { // Bild so groß wie möglich, daneben das Gespräch
		iw = w - 4
		if sideW = 0; iw >= 78 {
			sideW = min(max(iw/3, 34), 46)
		}
	}
	if sideW < 24 {
		sideW = 0
	}
	c := content.Get().Towns
	kind := i18n.T("Dorf")
	if pl.Kind == world.Town {
		kind = i18n.T("Stadt")
	}
	head := st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("%s · %s · Schutzheilige(r): %s"), kind, FactionName(g.PlaceFaction(t.Place)), c.Saints[p.Saint].S()), iw, "…"))
	keys := i18n.T("hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Tür: eintreten · Ziffer: zur Person gehen · Esc oder Rand: hinaus")
	if p.House > 0 {
		keys = i18n.T("hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Ziffer: zur Person gehen · Esc oder Tür: auf die Straße")
	}
	switch {
	case t.NPC >= 0 && g.Voice.Typing:
		keys = i18n.T("Enter fragen · Strg+U leeren · Esc abbrechen")
	case t.NPC >= 0:
		keys = i18n.T("↑↓ wählen · Enter sagen · Esc Gespräch beenden")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	var left []string
	if o.Scene != nil {
		mapW, mapH := iw, h-4-len(foot)
		if sideW > 0 {
			mapW = iw - sideW - 3
		} else if t.NPC >= 0 {
			mapH -= 9
		}
		left = sceneTown(g, p, mapW, max(3, mapH), o)
	} else {
		mapW, mapH := iw, h-4-len(foot)
		if sideW > 0 {
			mapW = iw - sideW - 3
		} else if t.NPC >= 0 {
			mapH -= 9
		}
		left = townMap(g, p, mapW, max(3, mapH), o)
	}
	var right []string
	if sideW > 0 {
		if t.NPC >= 0 {
			right = talkPanel(g, p, sideW, h-6, st)
		} else {
			right = townSide(g, p, sideW, h-6, st)
		}
	}
	lines := []string{head, ansi.Truncate(townNote(g, p, st), iw, "…")}
	if sideW > 0 {
		lines = append(lines, joinH(left, right, 3)...)
	} else {
		for _, l := range left {
			lines = append(lines, ansi.Truncate(l, iw, ""))
		}
		if t.NPC >= 0 {
			lines = append(lines, talkPanel(g, p, iw, 8, st)...)
		}
	}
	title := pl.Name
	if p.House > 0 {
		title = houseName(p.Kind) + " · " + pl.Name
	}
	return frame(steady(lines, foot, h-2), iw, title, st, o)
}

// houseName: Art eines Hauses in der Sprache.
func houseName(kind string) string { return content.Get().Towns.Buildings[kind].S() }

// townNote: was jemand im Vorbeigehen sagt oder was man gerade ansieht.
func townNote(g *game.Game, p *game.TownPlan, st sty) string {
	t := g.S.Town
	s := content.Get().Towns.Note(t.Note)
	switch {
	case s == "" || t.NPC >= 0:
		return ""
	case t.Folk > 0 && t.Folk <= len(p.Folk) && !p.Folk[t.Folk-1].Beast:
		return st.gold.Render("„" + s + "“")
	}
	return st.gold.Render(s)
}

// townSide: Leute und Eigenheiten.
func townSide(g *game.Game, p *game.TownPlan, w, h int, st sty) []string {
	c := content.Get().Towns
	pic := "o/dorf"
	if g.W.Places[p.Place].Kind == world.Town {
		pic = "o/stadt"
	}
	stations := townStations(g, w, st)
	// mit Gesichtern zwei Zeilen je Kopf, wenn dafür Platz ist
	rows := 1
	if st.o.Scene != nil && w >= 34 && len(stations)+1+2*len(p.NPCs)+6 <= h {
		rows = 2
	}
	var out []string
	if left := h - len(stations) - 1 - rows*len(p.NPCs) - 7; left >= SpriteRows && h >= 22 {
		if sp := sceneTop(pic, w, left, st); sp != nil {
			out = append(append(out, sp...), "")
		} else {
			out = append(out, spriteLines(pic, st.base)...)
		}
	}
	out = append(out, stations...)
	out = append(out, st.accent.Render(i18n.T("Leute")))
	for i, n := range p.NPCs {
		ro, _ := content.Get().Role(n.Role)
		s, where := st.text, i18n.T("draußen")
		switch {
		case !g.NPCOut(n):
			s, where = st.muted, i18n.T("schläft")
		case n.House == p.House && p.House > 0:
			where = i18n.T("hier")
		case n.House > 0:
			where = houseName(p.Buildings[n.House-1].Kind)
		}
		key := "   "
		if i < 10 {
			key = st.key.Render(strconv.Itoa((i + 1) % 10))
		}
		if rows == 2 {
			face := Art{ID: "p/" + n.Role, Face: true, Pale: !g.NPCOut(n), Cols: 4, Rows: 2}.lines(st.base)
			if face != nil {
				cell := joinH(face, []string{key + " " + s.Render(ansi.Truncate(n.Name, max(1, w-9), "…")),
					"    " + st.muted.Render(ansi.Truncate(ro.Name.S()+" · "+where, max(1, w-9), "…"))}, 1)
				for k := range cell {
					out = append(out, st.o.pick(cell[k]+strings.Repeat(" ", max(0, w-ansi.StringWidth(cell[k]))), NoTab, i))
				}
				continue
			}
		}
		where = " " + where
		row := ansi.Truncate(key+" "+s.Render(n.Name+" · "+ro.Name.S()), max(1, w-ansi.StringWidth(where)), "…")
		row += strings.Repeat(" ", max(0, w-ansi.StringWidth(row)-ansi.StringWidth(where))) + st.muted.Render(where)
		out = append(out, st.o.pick(row, NoTab, i))
	}
	out = append(out, "")
	for _, l := range wrap(i18n.T("Tabu: ")+c.Taboos[p.Taboo].S(), w) {
		out = append(out, st.muted.Render(l))
	}
	for _, l := range wrap(i18n.T("Leibgericht: ")+c.Dishes[p.Dish].S(), w) {
		out = append(out, st.muted.Render(l))
	}
	return out
}

// talkPanel: Bild, Name, Antwort, Auswahl.
func talkPanel(g *game.Game, p *game.TownPlan, w, h int, st sty) []string {
	t := g.S.Town
	n := p.NPCs[t.NPC]
	var out []string
	head := []string{st.gold.Render(ansi.Truncate(n.Name, w, "…")), st.muted.Render(ansi.Truncate(RoleName(n.Role), w, "…"))}
	if sp := bigSprite("p/"+n.Role, st.base, w-16, h-len(g.TalkOptions())-14); sp != nil && h >= 20 && w >= SpriteCols+14 {
		out = joinH(sp, head, 2)
	} else {
		out = head
	}
	out = append(out, "")
	say := wrap("„"+SayText(g)+"“", w)
	if room := h - len(out) - 1 - len(g.TalkOptions()); t.Say == "ask" && len(say) > room { // erst weicht das Bild, dann das Ende der Rede
		if len(out) > 3 {
			out = append(head[:2:2], "")
			room = h - len(out) - 1 - len(g.TalkOptions())
		}
		if room = max(room, 2); len(say) > room {
			say = say[:room]
			say[room-1] = ansi.Truncate(say[room-1], max(1, w-2), "") + " …"
		}
	}
	for _, l := range say {
		out = append(out, st.text.Render(l))
	}
	out = append(out, "")
	if v := g.Voice; v.Typing {
		for _, l := range wrap(i18n.T("Du fragst: ")+v.Input+"▏", w) {
			out = append(out, st.gold.Render(l))
		}
		return out
	}
	for i, opt := range g.TalkOptions() {
		mark := "  "
		s := st.muted
		if i == t.Sel {
			mark, s = st.accent.Render("▶ "), st.text
		}
		out = append(out, st.pick(i == t.Sel, mark+s.Render(OptionText(g, opt)), w, NoTab, i))
	}
	return out
}

// OptionText: Antwort zur Auswahl.
func OptionText(g *game.Game, opt string) string {
	if opt == "ask" {
		return i18n.T("Eigene Frage stellen …")
	}
	a := content.Get().Towns.Acts[opt].S()
	if t, ok := content.Get().Tale(g.Tale()); ok && opt == "king" {
		a = t.Ask.S()
	}
	cost := map[string]int{"room": g.RoomPrice(), "dice": game.DiceStake, "song": game.SongCost, "chronicle": game.ChronicleCost, "teach": g.TeachCost(), "cure": g.CureCost(), "dish": g.DishCost(), "basket": g.BasketCost(), "hear": g.HearCost()}
	if d, ok := g.TownDish(); ok && opt == "dish" {
		a = fill(a, "dish", d.Name.S())
	}
	if c, ok := cost[opt]; ok {
		a = fill(a, "cost", strconv.Itoa(c))
	}
	return a
}

// SayText: was die Person zuletzt gesagt hat.
func SayText(g *game.Game) string {
	t := g.S.Town
	p := g.TownPlanNow()
	c := content.Get().Towns
	arg := func(i int) string {
		if i < len(t.Args) {
			return t.Args[i]
		}
		return ""
	}
	variant := func(kind string) string {
		vs := c.Rumors[kind]
		if len(vs) == 0 {
			return ""
		}
		return vs[min(max(t.Var, 0), len(vs)-1)].S()
	}
	switch t.Say {
	case "ask":
		switch {
		case g.Voice.Busy:
			return i18n.T("Hm. Lass mich überlegen …")
		case g.Voice.Answer != "":
			return g.Voice.Answer
		}
		return i18n.T("Darauf weiß ich keine Antwort. Frag mich lieber nach Neuigkeiten.")
	case "greet":
		ro, _ := content.Get().Role(p.NPCs[t.NPC].Role)
		return fill(ro.Greet[min(g.Mood(), len(ro.Greet)-1)].S(), "hero", g.S.Hero.Name) + " " + fill(ro.About.S(), "place", g.W.Places[t.Place].Name)
	case "place", "crypt":
		return fill(variant(t.Say), "place", arg(0), "dir", DirName(arg(1)), "dist", arg(2), "lord", EnemyName(arg(3)))
	case "grave":
		return fill(variant("grave"), "place", arg(0), "name", arg(1))
	case "cleared":
		return fill(variant("cleared"), "lord", EnemyName(arg(0)))
	case "nemesis":
		ti, _ := strconv.Atoi(arg(2))
		return fill(variant("nemesis"), "name", arg(0), "title", NemesisTitle(ti), "enemy", EnemyName(arg(1)), "last", arg(3))
	case "war":
		return fill(variant("war"), "hi", FactionName(arg(0)), "lo", FactionName(arg(1)))
	case "none", "fail":
		return variant(t.Say)
	case "again":
		return i18n.T("Mehr weiß ich heute nicht. Komm morgen wieder.")
	case "king":
		if g.Tale() == game.TaleOwn {
			return ownTalk(g)
		}
		if g.Tale() != game.TaleSalt {
			a, _ := content.Get().Act(arg(0))
			return taleFill(g, a.Talk.S())
		}
		side := ""
		if f := arg(1); f != "" {
			side = FactionName(f)
		}
		return fill(c.King[arg(0)].S(), "place", arg(1), "count", arg(1), "side", side)
	case "room":
		return i18n.T("Gut geschlafen? Das Frühstück ist im Preis.")
	case "dicewin":
		return fmt.Sprintf(i18n.T("%s gegen %s. Du gewinnst, verflixt."), arg(0), arg(1))
	case "dicelose":
		return fmt.Sprintf(i18n.T("%s gegen %s. Das Salz gehört mir."), arg(0), arg(1))
	case "salt":
		if n := len(g.S.Log); n > 0 {
			return entryText(g.S.Log[n-1])
		}
	case "nosalt":
		return fmt.Sprintf(i18n.T("Das kostet %s Salz, und so viel hast du nicht."), arg(0))
	case "week":
		return i18n.T("Diese Woche habe ich dir schon alles gezeigt.")
	case "page":
		return fmt.Sprintf(i18n.T("Hier, ein Fetzen der Chronik. Das ist Seite %s. Lies sie mit g."), arg(0))
	case "teach":
		return fmt.Sprintf(i18n.T("Nimm diese Fibel: %s. Lies sie, dann sitzt der Zauber."), SpellName(arg(0)))
	case "teachnone":
		return i18n.T("Ich kann dir gerade nichts beibringen, was du nicht schon kannst.")
	case "cure":
		return fmt.Sprintf(i18n.T("Halt still. So. %s ist fort, und du bist wieder ein Stück mehr du."), mutName(arg(0)))
	case "secret":
		return i18n.T("Beug dich vor. Das hast du nicht von mir. Schau unter G nach, wenn du allein bist.")
	case "headfull":
		return i18n.T("Du platzt ja schon vor Geheimnissen. Werd erst eins los.")
	case "dish":
		d, _ := content.Get().Dish(arg(0))
		if arg(1) != "" {
			return fmt.Sprintf(i18n.T("%s, frisch vom Herd. Und weil du so nett fragst, verrate ich dir, wie es geht."), d.Name.S())
		}
		return fmt.Sprintf(i18n.T("%s, frisch vom Herd. Wie es geht, weißt du ja."), d.Name.S())
	case "basket":
		return i18n.T("Korn, Rüben und ein Glas Honig. Die Schnecke ist umsonst.")
	case "full":
		return i18n.T("Du trägst schon zu viel.")
	case "fence":
		return fmt.Sprintf(i18n.T("%s Sachen, %s Salz. Und du warst nie hier."), arg(0), arg(1))
	case "fencenone":
		return i18n.T("Du hast nichts, was ich will.")
	case "shunned":
		return i18n.T("Mit dir rede ich nicht. Nicht nach dem, was du getan hast.")
	case "frostday":
		n, _ := strconv.Atoi(arg(0))
		return fmt.Sprintf(i18n.T("Ich habe gerechnet und noch einmal gerechnet. Der Frost ist hier in %s."), inDays(n))
	case "frostnever":
		return i18n.T("Nach allem, was ich berechnen kann, kommt der Frost nicht hierher. Es sei denn, ich habe mich verrechnet.")
	case "clue":
		return i18n.T("Das hat man mir zugetragen: ") + lastClue(g)
	case "songking":
		switch g.Tale() {
		case game.TaleWinter:
			return i18n.T("Ich singe von der Frostkönigin, die niemand mehr beim Namen nennt. Vielleicht ist ihr deshalb so kalt.")
		case game.TaleCrime:
			return i18n.T("Ich singe von sechs Leuten im Schnee, und einer davon trägt eine Maske. Das Ende fehlt mir noch.")
		case game.TaleBlood:
			return i18n.T("Ich singe von einem Grab, das von innen geöffnet wurde. Es ist ein höfliches Lied, denn der Tote hört zu.")
		case game.TaleWar:
			return i18n.T("Ich singe von drei Bannern und einer Rechnung. Den Refrain singe ich je nach Fahne am Tor.")
		case game.TaleOwn:
			return i18n.T("Ich singe von dir, aber mir fehlt noch der Schluss. Beeil dich, das Publikum wird unruhig.")
		case game.TaleDeep:
			return i18n.T("Ich singe von einem Schacht, der zurücksingt. Hör genau hin: Er kennt die zweite Stimme.")
		}
		return i18n.T("Ich singe vom Salzlosen König, der in seinem Turm wartet. Noch hat ihn niemand bezwungen.")
	}
	return "…"
}

// townEntry: Protokolltexte des Ortsplans.
func townEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvTownIn:
		return fmt.Sprintf(i18n.T("Du gehst durch %s."), e.Arg)
	case game.EvTownOut:
		return fmt.Sprintf(i18n.T("Du verlässt %s."), e.Arg)
	case game.EvRumor:
		p := strings.SplitN(e.Arg2, "|", 2)
		if len(p) == 2 {
			return fmt.Sprintf(i18n.T("Gerücht: %s, %s nach %s."), e.Arg, fieldsS(p[1]), DirName(p[0]))
		}
	case game.EvPilfer:
		return fmt.Sprintf(i18n.T("In eine fremde Kiste gegriffen: +%s Salz, und der Ort redet darüber."), e.Arg)
	case game.EvRoom:
		return fmt.Sprintf(i18n.T("Eine Nacht in der Taverne (%s Salz): ausgeruht."), e.Arg)
	case game.EvDice:
		if e.Arg == "win" {
			return fmt.Sprintf(i18n.T("Gewürfelt und gewonnen: +%s Salz."), e.Arg2)
		}
		return fmt.Sprintf(i18n.T("Gewürfelt und verloren: −%s Salz."), e.Arg2)
	case game.EvSong:
		return fmt.Sprintf(i18n.T("Ein Lied über %s."), e.Arg)
	case game.EvTeach:
		return fmt.Sprintf(i18n.T("Fibel gekauft: %s (%s Salz)."), SpellName(e.Arg), e.Arg2)
	case game.EvFence:
		return fmt.Sprintf(i18n.T("Beim Hehler %s Unerkanntes für %s Salz verkauft."), e.Arg, e.Arg2)
	}
	return ""
}

// inDays: „5 Tagen“ (nach „in“).
func inDays(n int) string {
	if n <= 1 {
		return i18n.T("einem Tag")
	}
	return fmt.Sprintf(i18n.T("%d Tagen"), n)
}
