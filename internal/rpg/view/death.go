package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Halls: Hallen der Gefallenen (H), Auswahl in der Liste.
type Halls struct {
	Tell bool // die KI kann fehlende Sagas schreiben
	List []game.Report
	Sel  int
}

// Rewind: frühere Stände zur Auswahl (Todesbericht, r).
type Rewind struct {
	Items []game.Meta
	Data  [][]byte
	Sel   int
}

// Conflict: zwei Stände derselben bzw. einer anderen Welt nach dem Sync.
type Conflict struct {
	Local, Remote game.Meta
	Device        string
}

// epitaph: Grabspruch (game.Epitaphs Stück).
func epitaph(i int) string {
	all := [game.Epitaphs]string{
		i18n.T("Ging los, um nachzusehen."),
		i18n.T("Der Weg war länger als die Vorräte."),
		i18n.T("Fand, was gesucht war. Und dann noch etwas."),
		i18n.T("Vertraute dem Würfel. Der Würfel nicht."),
		i18n.T("Hier endet eine Karte, die nie fertig wurde."),
		i18n.T("Salz in die Wunde, Salz ins Grab."),
		i18n.T("Hatte noch so viel vor."),
		i18n.T("Kam weiter als die meisten."),
		i18n.T("Das Gebirge war höher als der Mut."),
		i18n.T("Wer hier liest, gehe vorsichtiger."),
		i18n.T("Starb, wie gelebt: unterwegs."),
		i18n.T("Ruht nun, wo der Wind nicht hinkommt."),
	}
	return all[((i%len(all))+len(all))%len(all)]
}

// causeText: Todesursache als Satz.
func causeText(r game.Report) string {
	if r.End == game.EndDaily {
		return i18n.T("Die fünf Tage sind um.")
	}
	if r.End == game.EndRetire {
		return i18n.T("Hat sich zur Ruhe gesetzt.")
	}
	if r.End == game.EndVictory {
		if r.Tale != "" {
			return fmt.Sprintf(i18n.T("Endgegner besiegt: %s."), EnemyName(r.Cause))
		}
		return fmt.Sprintf(i18n.T("Endgegner besiegt: %s. Die Gräber dieser Welt behalten ihr Salz."), EnemyName(r.Cause))
	}
	switch r.Cause {
	case game.CauseCombat:
		switch r.CauseArg {
		case "fire":
			return i18n.T("Im Feuer umgekommen.")
		case "lightning":
			return i18n.T("Vom Blitz im Wasser getroffen.")
		}
		if r.DC > 0 {
			return fmt.Sprintf(i18n.T("Im Kampf gegen %s gefallen (Wurf %d gegen Rüstung %d)."), EnemyName(r.CauseArg), r.Roll, r.DC)
		}
		return fmt.Sprintf(i18n.T("Im Kampf gegen %s gefallen."), EnemyName(r.CauseArg))
	case game.CauseFall:
		if r.DC > 0 {
			return fmt.Sprintf(i18n.T("Beim Aufstieg ins Gebirge abgestürzt (Wurf %d gegen %d)."), r.Roll, r.DC)
		}
		return i18n.T("Beim Aufstieg ins Gebirge abgestürzt.")
	}
	return i18n.T("Gestorben.")
}

// deedText: eine Tat.
func deedText(d game.Deed) string {
	switch d.Kind {
	case game.DeedLevel:
		return fmt.Sprintf(i18n.T("erreichte Stufe %d"), d.N)
	case game.DeedVisited:
		return fmt.Sprintf(i18n.T("betrat %d Orte"), d.N)
	case game.DeedFound:
		return fmt.Sprintf(i18n.T("entdeckte %d Orte"), d.N)
	case game.DeedClimbs:
		return fmt.Sprintf(i18n.T("bezwang %d-mal das Gebirge"), d.N)
	case game.DeedSteps:
		return fmt.Sprintf(i18n.T("wanderte %s weit"), fields(int(d.N)))
	case game.DeedDays:
		return fmt.Sprintf(i18n.T("überstand %d Tage"), d.N)
	case game.DeedGraves:
		return fmt.Sprintf(i18n.T("holte Salz aus %d Gräbern"), d.N)
	case game.DeedScars:
		return fmt.Sprintf(i18n.T("überlebte %d Tode"), d.N)
	case game.DeedKills:
		return fmt.Sprintf(i18n.T("besiegte %d Gegner"), d.N)
	case game.DeedAbyss:
		return fmt.Sprintf(i18n.T("stieg %d Ebenen in den Abgrund"), d.N)
	case game.DeedBosses:
		return fmt.Sprintf(i18n.T("bezwang %d Herren der Grüfte"), d.N)
	}
	return ""
}

func endName(r game.Report) string {
	switch r.End {
	case game.EndRetire:
		return i18n.T("Ruhestand")
	case game.EndVictory:
		return i18n.T("Sieg")
	case game.EndDaily:
		return i18n.T("Tageslauf")
	}
	return i18n.T("Tod")
}

func reportTitle(r game.Report) string {
	c := content.Get()
	ra, _ := c.Race(r.Race)
	cl, _ := c.Class(r.Class)
	return fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), ra.Name.S(), cl.Name.S(), r.Level)
}

// center: Kasten mittig in w × h.
func center(box []string, _, w, h int) []string { return place(box, w, h) }

// reportLines: Inhalt des Berichts (Todesbericht und Hallen).
func reportLines(r game.Report, iw int, st sty, withLog bool) []string {
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	var lines []string
	switch r.End {
	case game.EndRetire:
		lines = append(lines, st.gold.Render(t(fmt.Sprintf(i18n.T("%s setzt sich zur Ruhe"), r.Name))))
	case game.EndDaily:
		lines = append(lines, st.gold.Render(t(fmt.Sprintf(i18n.T("%s hat durchgehalten"), r.Name))))
	case game.EndVictory:
		lines = append(lines, st.gold.Render(t(fmt.Sprintf(i18n.T("Ruhm für %s"), r.Name))))
	default:
		lines = append(lines, st.gold.Render(t(fmt.Sprintf(i18n.T("Hier ruht %s"), r.Name))))
	}
	lines = append(lines, st.muted.Render(t(reportTitle(r))))
	if r.End != game.EndVictory && r.End != game.EndDaily {
		lines = append(lines, st.text.Render(t("„"+epitaph(r.Epitaph)+"“")))
	}
	lines = append(lines, "", st.text.Render(t(causeText(r))))
	where := fmt.Sprintf(i18n.T("Tag %d, %02d:%02d"), r.Day, r.Minute/60%24, r.Minute%60)
	if r.Place != "" {
		where += fmt.Sprintf(i18n.T(", nahe %s"), r.Place)
	}
	lines = append(lines, st.muted.Render(t(where+" · "+modeName(r.Mode))))
	tale := taleTitle(r.Tale) + " · " + HardName(r.Hard)
	if r.Own != nil {
		tale = r.Own.Story + " · " + HardName(r.Hard) + " · " + r.Own.Title
	} else if r.End == game.EndVictory {
		if e, _, ok := content.Get().EndingOf(r.CauseArg); ok {
			tale += " · " + e.Title.S()
		}
	}
	lines = append(lines, st.muted.Render(t(tale)))
	if r.Daily != "" {
		lines = append(lines, st.accent.Render(t(fmt.Sprintf(i18n.T("Tageslauf vom %s: %d Punkte"), dayName(r.Daily), r.Score))))
	}
	if len(r.Deeds) > 0 {
		lines = append(lines, "", st.accent.Render(t(i18n.T("Taten"))))
		for _, d := range r.Deeds {
			lines = append(lines, st.text.Render(t("• "+deedText(d))))
		}
	}
	if withLog && len(r.Last) > 0 {
		lines = append(lines, "", st.accent.Render(t(i18n.T("Die letzten Augenblicke"))))
		for _, e := range r.Last {
			lines = append(lines, st.muted.Render(t(entryText(e))))
		}
	}
	return lines
}

// deathScreen: Todesbericht bzw. Ruhestand (ScrDeath).
func deathScreen(g *game.Game, w, h int, st sty, o Options) []string {
	r := g.S.Death
	if r == nil {
		return nil
	}
	iw := max(10, roomW(w, 76))
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	lines := reportLines(*r, iw, st, h >= 30)
	pic := spriteLines("x/grab", st.base)
	if len(lines)+eventRows+14 <= h && iw >= eventCols { // Platz für das gemalte Bild
		if p := eventPic(DeathPicKey(r.Run), deathScene(*r), st); p != nil {
			pic = p
		}
	}
	if pic != nil && r.End == game.EndDeath && h >= 34 {
		lines = append(append(centeredIn(pic, iw), ""), lines...)
	}
	if r.End == game.EndVictory && h >= 38 { // Bildtafel der Geschichte zum Abschied
		tl, _ := content.Get().Tale(r.Tale)
		pic := panelLines(tl.ID, st.base)
		if r.Own != nil {
			pic = panelLines("w_ende", st.base)
		}
		if n := len(tl.Acts); n > 0 { // der Nachklang
			pic = panelLines(tl.Acts[n-1].ID, st.base)
		}
		if pic != nil && iw >= content.PanelW {
			pad := strings.Repeat(" ", (iw-content.PanelW)/2)
			for i := range pic {
				pic[i] = pad + pic[i]
			}
			lines = append(append(pic, ""), lines...)
		}
	}
	lines = append(lines, "")
	switch {
	case r.Daily != "":
		for _, l := range wrap(i18n.T("Der Tageslauf steht in der Bestenliste (D). Weiter geht es in deiner eigenen Welt, dein Stand dort ist unberührt."), iw) {
			lines = append(lines, st.ok.Render(l))
		}
	case r.End == game.EndRetire:
		lines = append(lines, wrapStyled(st.ok, i18n.T("Der Lauf ist zu Ende und steht in den Hallen. Die Welt bleibt: ein neuer Held kann hier anfangen."), iw)...)
	case r.End == game.EndVictory:
		if e, _, ok := content.Get().EndingOf(r.CauseArg); ok {
			lines = append(lines, st.accent.Render(t(e.Title.S())))
			for _, l := range wrap(e.Text.S(), iw) {
				lines = append(lines, st.text.Render(l))
			}
			lines = append(lines, "")
		}
		note := i18n.T("Sieg! Er steht in den Hallen. Hybridklassen und Salzgrade sind jetzt frei.")
		if r.Own != nil {
			lines = append(lines, st.accent.Render(t(r.Own.Title)))
			lines = append(append(lines, wrapStyled(st.text, r.Own.Text, iw)...), "")
		}
		if g.S.Module != nil {
			note = i18n.T("Sieg! Der Lauf steht in der Bestenliste dieses Abenteuers, nicht in den Hallen.")
		}
		for _, l := range wrap(note, iw) {
			lines = append(lines, st.gold.Render(l))
		}
		if g.Won() {
			for _, l := range wrap(fmt.Sprintf(i18n.T("%s zieht weiter. Unter %s ist der Boden weggebrochen: ein Abgrund ohne Boden. Wer genug hat, geht in einer Siedlung mit R in den Ruhestand."), g.S.Hero.Name, g.W.Places[g.S.World.Abyss.Place].Name), iw) {
				lines = append(lines, st.ok.Render(l))
			}
		}
	case r.Mode == game.Iron:
		lines = append(lines, wrapStyled(st.danger, i18n.T("Eisen: der Lauf ist zu Ende. Die Welt bleibt mit deinem Grab, ein neuer Held kann hier anfangen."), iw)...)
	case r.Mode == game.Lenient:
		lines = append(lines, wrapStyled(st.ok, fmt.Sprintf(i18n.T("Du erwachst in %s. Verloren: %d Salz, %d Erfahrung."), orDash(r.Home), r.LostSalt, r.LostXP), iw)...)
	default:
		lines = append(lines, wrapStyled(st.ok, fmt.Sprintf(i18n.T("Du erwachst in %s. Dein Salz (%d) liegt am Grab und wartet auf dich."), orDash(r.Home), r.LostSalt), iw)...)
		if r.LostItems > 0 {
			lines = append(lines, wrapStyled(st.ok, fmt.Sprintf(i18n.T("Auch deine Ausrüstung (%d Gegenstände) liegt dort. Hol sie, bevor sie rostet."), r.LostItems), iw)...)
		}
	}
	if r.Saga != "" {
		lines = append(lines, st.accent.Render(t(i18n.T("Am Feuer erzählt man schon davon: S öffnet die Saga."))))
	}
	keys := i18n.T("Enter weiter · H Hallen")
	if r.End == game.EndDeath && !g.NeedsHero() && g.S.Daily == "" {
		keys = i18n.T("Enter aufwachen und weiterspielen · H Hallen")
	}
	if r.End == game.EndVictory && g.Won() {
		keys = i18n.T("Enter weiterziehen · H Hallen")
	}
	if g.S.Daily == "" {
		keys += i18n.T(" · n neues Spiel")
	}
	if r.Saga != "" {
		keys += i18n.T(" · S Saga")
	}
	if r.Mode != game.Iron && r.End == game.EndDeath && !g.NeedsHero() {
		keys += i18n.T(" · r zurückspulen")
	}
	lines = append(append(lines, ""), st.keyRows(st.muted, keys, iw)...)
	title := i18n.T("Todesbericht")
	switch r.End {
	case game.EndDaily:
		title = i18n.T("Tageslauf")
	case game.EndRetire:
		title = i18n.T("Ruhestand")
	case game.EndVictory:
		title = i18n.T("Sieg")
	}
	box := frame(lines, iw, title, st, o)
	return center(box, iw, w, h)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// RenderHalls: Hallen der Gefallenen.
func RenderHalls(hs Halls, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := max(10, roomW(w, 110))
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	var lines []string
	if len(hs.List) == 0 {
		lines = append(lines, st.muted.Render(t(i18n.T("Noch leer. Hier stehen beendete Läufe: Tod in Eisen, Ruhestand und Sieg."))))
		if p := sceneTop("x/grab", iw, h-7, st); p != nil {
			lines = append(append(lines, ""), p...)
			lines = append(lines, "", centeredText(st.text.Render(t(i18n.T("Wer zuerst fällt, bekommt den besten Platz."))), iw))
		}
	}
	listH := max(3, (h-4)/2)
	if len(hs.List) > 0 && h < 24 {
		listH = max(3, h-6)
	}
	from := max(0, min(hs.Sel-listH/2, len(hs.List)-listH))
	for i := from; i < len(hs.List) && i < from+listH; i++ {
		r := hs.List[i]
		mark := "  "
		style := st.text
		if i == hs.Sel {
			mark, style = "» ", st.gold
		}
		row := fmt.Sprintf("%s%-22s %-26s %-10s %s", mark, ansi.Truncate(r.Name, 22, "…"), ansi.Truncate(reportTitle(r), 26, "…"), endName(r), fmt.Sprintf(i18n.T("Tag %d"), r.Day))
		if r.Daily != "" {
			row += fmt.Sprintf(i18n.T(" · %d Punkte"), r.Score)
		}
		if r.Saga != "" {
			row += " · " + i18n.T("Saga")
		}
		if r.Device != "" {
			row += " · " + r.Device
		}
		lines = append(lines, st.pick(i == hs.Sel, style.Render(t(row)), iw, NoTab, i))
	}
	if hs.Sel >= 0 && hs.Sel < len(hs.List) && h >= 24 {
		_, _, _, _, hz, _ := corners(o)
		lines = append(lines, "", st.border.Render(strings.Repeat(hz, iw)))
		lines = append(lines, reportLines(hs.List[hs.Sel], iw, st, false)...)
	}
	title := fmt.Sprintf(i18n.T("Hallen der Gefallenen · %d"), len(hs.List))
	// feste Höhe: der Rahmen bleibt, wenn ein kürzerer Bericht gewählt wird
	var foot []string
	if hs.Sel >= 0 && hs.Sel < len(hs.List) && (hs.List[hs.Sel].Saga != "" || hs.Tell) {
		foot = append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · S Saga · Esc zurück"), iw)...)
	} else if len(hs.List) > 0 {
		foot = append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Esc zurück"), iw)...)
	} else {
		foot = append([]string{""}, st.keyRows(st.muted, i18n.T("Esc zurück"), iw)...)
	}
	return fit(place(frame(steady(lines, foot, h-2), iw, title, st, o), w, full), w, full)
}

// RenderRewind: frühere Stände zur Auswahl.
func RenderRewind(rw Rewind, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	iw := max(10, roomW(w, 72))
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	lines := []string{st.text.Render(t(i18n.T("Zurück zu einem früheren Stand dieses Helden. Was danach geschah, ist dann nie passiert."))), ""}
	if len(rw.Items) == 0 {
		lines = append(lines, st.muted.Render(t(i18n.T("Kein früherer Stand gespeichert."))))
	}
	for i, m := range rw.Items {
		if len(lines) >= h-4 {
			break
		}
		mark, style := "  ", st.text
		if i == rw.Sel {
			mark, style = "» ", st.gold
		}
		lines = append(lines, st.pick(i == rw.Sel, style.Render(t(fmt.Sprintf(i18n.T("%sTag %d, %02d:%02d · %s · Stufe %d"), mark, m.Day(), m.Minute/60%24, m.Minute%60, orDash(m.Place), m.Level))), iw, NoTab, i))
	}
	lines = append(lines, "", t(st.keys(st.muted, i18n.T("Enter zurückspulen · Esc zurück"))))
	box := frame(lines, iw, i18n.T("Zurückspulen"), st, o)
	return fit(center(box, iw, w, h), w, h)
}

// RenderConflict: zwei Stände nach dem Sync, der Spieler wählt.
func RenderConflict(c Conflict, w, h int, p Palette, o Options) string {
	st := styles(p)
	iw := max(10, roomW(w, 76))
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	desc := func(m game.Meta) string {
		if m.Name == "" {
			return fmt.Sprintf(i18n.T("Seed %s, noch ohne Held"), m.Seed.Text(o.English))
		}
		return fmt.Sprintf(i18n.T("%s, Stufe %d · Tag %d · Zug %d · nahe %s"), m.Name, m.Level, m.Day(), m.Turn, orDash(m.Place))
	}
	head := i18n.T("Auf beiden Rechnern wurde weitergespielt. Welcher Stand soll gelten? Der andere wird dabei ersetzt.")
	if c.Local.ID != c.Remote.ID {
		head = i18n.T("Auf dem anderen Rechner läuft eine andere Welt. Welche soll hier weiterlaufen? Die andere bleibt unter Welten (W) erhalten.")
	}
	var lines []string
	for _, l := range wrap(head, iw) {
		lines = append(lines, st.text.Render(l))
	}
	lines = append(lines, "")
	lines = append(lines,
		st.accent.Render(t(i18n.T("1  hier"))), st.text.Render(t("   "+desc(c.Local))), "",
		st.accent.Render(t(fmt.Sprintf(i18n.T("2  von %s"), orDash(c.Device)))), st.text.Render(t("   "+desc(c.Remote))), "",
		t(st.keys(st.muted, i18n.T("Esc: erst einmal hier weiterspielen, beim nächsten Abgleich wieder fragen"))))
	box := frame(lines, iw, i18n.T("Zwei Spielstände"), st, o)
	return fit(center(box, iw, w, h), w, h)
}

// graveLine: Grab auf dem Feld oder daneben (Kasten „Hier“).
func graveLine(g *game.Game) string {
	if s := traceLine(g); s != "" {
		return s
	}
	for _, d := range [9][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		if i := g.GraveAt(g.S.Pos.X+d[0], g.S.Pos.Y+d[1]); i >= 0 && g.Seen(g.S.Pos.X+d[0], g.S.Pos.Y+d[1]) {
			gr := g.S.World.Graves[i]
			s := fmt.Sprintf(i18n.T("† Grab von %s"), gr.Name)
			if gr.Salt > 0 {
				s += fmt.Sprintf(i18n.T(" · %d Salz"), gr.Salt)
			}
			if len(gr.Items) > 0 {
				s += fmt.Sprintf(i18n.T(" · %d Gegenstände"), len(gr.Items))
			}
			return s
		}
	}
	return ""
}

// centeredText: eine Zeile mittig in w.
func centeredText(s string, w int) string {
	return strings.Repeat(" ", max(0, (w-ansi.StringWidth(s))/2)) + s
}
