package view

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
)

// Reiter der Runde (Taste N).
const (
	RoundFriends = iota
	RoundTraces
	RoundParcels
	RoundSetup
	RoundTabs
)

// RoundKind: was eine Zeile der Runde tut.
type RoundKind int

const (
	RoundInfo   RoundKind = iota // nur ansehen
	RoundName                    // Name eingeben
	RoundCode                    // Code eingeben
	RoundLoc                     // Ordner eingeben
	RoundGo                      // gründen oder beitreten
	RoundMe                      // ich
	RoundFriend                  // Mitspieler I
	RoundWrite                   // Nachricht schreiben
	RoundNote                    // eigene Nachricht I
	RoundTrace                   // Spur I in dieser Welt
	RoundTo                      // Empfänger wählen
	RoundIn                      // Paket I öffnen
	RoundItem                    // Stück I verschicken
	RoundCopy                    // Code kopieren
	RoundBottle                  // Flaschenpost schreiben
	RoundUncork                  // Flaschenpost öffnen
	RoundSync                    // jetzt abgleichen
	RoundLeave                   // verlassen
)

// RoundRow: eine Zeile. I: Nummer in ihrer Liste.
type RoundRow struct {
	Kind RoundKind
	I    int
}

// Round: Bildschirm „Runde“.
type Round struct {
	R       *round.Round // nil: noch keine Runde
	Tab     int
	Sel     int
	Edit    RoundKind // offene Eingabe (RoundInfo: keine)
	Input   string
	Name    string // Beitritt
	Code    string
	Loc     string
	Folders []string // gefundene Cloud-Ordner
	To      int      // Empfänger
	Busy    bool     // Abgleich läuft
	Msg     string
	Err     string
	Confirm bool // zweites Enter verlässt die Runde
	Now     time.Time
}

// Rows: Zeilen des offenen Reiters.
func (d Round) Rows(g *game.Game) []RoundRow {
	if d.R == nil {
		return []RoundRow{{RoundName, 0}, {RoundCode, 0}, {RoundLoc, 0}, {RoundGo, 0}}
	}
	var out []RoundRow
	switch d.Tab {
	case RoundFriends:
		out = append(out, RoundRow{RoundMe, 0})
		for i := range d.R.Friends {
			out = append(out, RoundRow{RoundFriend, i})
		}
	case RoundTraces:
		out = append(out, RoundRow{RoundWrite, 0})
		for i := range d.R.Me.Notes {
			out = append(out, RoundRow{RoundNote, len(d.R.Me.Notes) - 1 - i})
		}
		if g != nil {
			for i := range g.Traces() {
				out = append(out, RoundRow{RoundTrace, i})
			}
		}
	case RoundParcels:
		for i := range d.R.Incoming() {
			out = append(out, RoundRow{RoundIn, i})
		}
		out = append(out, RoundRow{RoundTo, 0})
		if g != nil && !g.NeedsHero() && g.S.Daily == "" {
			for i := range g.S.Hero.Inv {
				out = append(out, RoundRow{RoundItem, i})
			}
		}
	default:
		for _, k := range []RoundKind{RoundCopy, RoundLoc, RoundSync, RoundBottle, RoundUncork, RoundLeave} {
			out = append(out, RoundRow{k, 0})
		}
	}
	return out
}

// Row: gewählte Zeile.
func (d Round) Row(g *game.Game) RoundRow {
	rows := d.Rows(g)
	return rows[min(max(d.Sel, 0), len(rows)-1)]
}

func roundTabName(i int) string {
	return [RoundTabs]string{i18n.T("Mitspieler"), i18n.T("Spuren"), i18n.T("Pakete"), i18n.T("Einrichten")}[i]
}

// since: „vor 3 h“.
func since(t, now time.Time) string {
	switch d := now.Sub(t); {
	case t.IsZero():
		return i18n.T("noch nie")
	case d < time.Minute:
		return i18n.T("gerade eben")
	case d < time.Hour:
		return fmt.Sprintf(i18n.T("vor %d min"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(i18n.T("vor %d h"), int(d.Hours()))
	case d < 48*time.Hour:
		return i18n.T("vor 1 Tag")
	default:
		return fmt.Sprintf(i18n.T("vor %d Tagen"), int(d.Hours()/24))
	}
}

func shadeLine(s game.Shade) string {
	return fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), RaceName(s.Race), ClassName(s.Class), s.Level)
}

// roundRowText: Zeile links und Zusatz rechts.
func roundRowText(d Round, g *game.Game, x RoundRow, st sty) (string, string) {
	field := func(name, val, empty string, k RoundKind) (string, string) {
		if d.Edit == k {
			return name + ": " + d.Input + "▏", ""
		}
		if val == "" {
			return name + ": " + empty, ""
		}
		return name + ": " + val, ""
	}
	member := func(m round.Member, you bool) (string, string) {
		s := m.Name
		if you {
			s += i18n.T(" (du)")
		}
		if m.Now == nil {
			return s, i18n.T("ohne Held")
		}
		return s, fmt.Sprintf(i18n.T("Stufe %d"), m.Now.Level)
	}
	switch x.Kind {
	case RoundName:
		return field(i18n.T("Dein Name"), d.Name, "…", x.Kind)
	case RoundCode:
		return field(i18n.T("Rundencode"), d.Code, i18n.T("leer lassen und eine neue Runde gründen"), x.Kind)
	case RoundLoc:
		loc := d.Loc
		if d.R != nil {
			loc = d.R.Loc
		}
		return field(i18n.T("Ordner"), round.HideLoc(loc), i18n.T("keiner, nur Flaschenpost"), x.Kind)
	case RoundGo:
		if d.Code == "" {
			return i18n.T("Neue Runde gründen"), ""
		}
		return i18n.T("Der Runde beitreten"), ""
	case RoundMe:
		return member(d.R.Me, true)
	case RoundFriend:
		return member(d.R.Friends[x.I], false)
	case RoundWrite:
		if d.Edit == RoundWrite {
			return i18n.T("Auf den Stein: ") + d.Input + "▏", fmt.Sprintf("%d/%d", len([]rune(d.Input)), round.TextLen)
		}
		return i18n.T("Neue Nachricht auf einen Stein schreiben"), ""
	case RoundNote:
		n := d.R.Me.Notes[x.I]
		tail := i18n.T("noch nicht gefunden")
		if c := d.R.Readers(n.ID); c == 1 {
			tail = i18n.T("1-mal gefunden")
		} else if c > 1 {
			tail = fmt.Sprintf(i18n.T("%d-mal gefunden"), c)
		}
		return i18n.T("„") + n.Text + i18n.T("“"), tail
	case RoundTrace:
		t := g.Traces()[x.I]
		return traceText(t), fields(game.Dist(g.S.Pos, t.P))
	case RoundTo:
		if len(d.R.Friends) == 0 {
			return i18n.T("Verschicken an: niemand da"), ""
		}
		return fmt.Sprintf(i18n.T("Verschicken an: ‹%s›"), d.R.Friends[d.to()].Name), ""
	case RoundIn:
		p := d.R.Incoming()[x.I]
		return fmt.Sprintf(i18n.T("Rabe von %s: öffnen"), p.From), since(p.At, d.Now)
	case RoundItem:
		it := g.S.Hero.Inv[x.I]
		return itemStyled(it, ItemName(it), st), ""
	case RoundCopy:
		return i18n.T("Rundencode kopieren"), d.R.Code
	case RoundBottle:
		return i18n.T("Flaschenpost schreiben"), i18n.T("in die Zwischenablage")
	case RoundUncork:
		if d.Edit == RoundUncork {
			return i18n.T("Text hier einfügen (Strg+V) …"), ""
		}
		return i18n.T("Flaschenpost öffnen"), i18n.T("Text einfügen")
	case RoundSync:
		if d.Busy {
			return i18n.T("Abgleich läuft …"), ""
		}
		return i18n.T("Jetzt abgleichen"), since(d.R.Ran, d.Now)
	}
	if d.Confirm {
		return i18n.T("Noch einmal Enter: Runde wirklich verlassen"), ""
	}
	return i18n.T("Runde verlassen"), ""
}

func (d Round) to() int { return min(max(d.To, 0), max(0, len(d.R.Friends)-1)) }

// Recipient: gewählter Empfänger.
func (d Round) Recipient() (round.Member, bool) {
	if d.R == nil || len(d.R.Friends) == 0 {
		return round.Member{}, false
	}
	return d.R.Friends[d.to()], true
}

func (d Round) keys(g *game.Game) string {
	if d.Edit != RoundInfo {
		return i18n.T("Enter fertig · Strg+U leeren · Esc abbrechen")
	}
	var ks []string
	x := d.Row(g)
	switch x.Kind {
	case RoundName, RoundCode, RoundWrite:
		ks = append(ks, i18n.T("Enter schreiben"))
	case RoundLoc:
		ks = append(ks, i18n.T("Enter schreiben"))
		if len(d.Folders) > 0 && d.R == nil {
			ks = append(ks, i18n.T("← → Vorschlag"))
		}
	case RoundGo:
		ks = append(ks, i18n.T("Enter los"))
	case RoundFriend:
		if _, ok := FriendSaga(d.R.Friends[x.I]); ok {
			ks = append(ks, i18n.T("Enter Saga lesen"))
		}
	case RoundTo:
		ks = append(ks, i18n.T("← → Empfänger"))
	case RoundIn:
		ks = append(ks, i18n.T("Enter öffnen"))
	case RoundItem:
		ks = append(ks, i18n.T("Enter verschicken"), i18n.T("← → Empfänger"))
	case RoundCopy, RoundBottle:
		ks = append(ks, i18n.T("Enter kopieren"))
	case RoundUncork:
		ks = append(ks, i18n.T("Enter öffnen"))
	case RoundSync:
		ks = append(ks, i18n.T("Enter abgleichen"))
	case RoundLeave:
		ks = append(ks, i18n.T("Enter verlassen"))
	}
	ks = append(ks, i18n.T("↑↓ wählen"))
	if d.R != nil {
		ks = append(ks, i18n.T("Tab Seite"))
	}
	return strings.Join(append(ks, i18n.T("Esc zurück")), " · ")
}

// roundInfo: rechte Seite zur gewählten Zeile.
func roundInfo(d Round, g *game.Game, w, h int, st sty) []string {
	var out []string
	add := func(s lipgloss.Style, x string) {
		for _, l := range wrap(x, max(4, w)) {
			out = append(out, s.Render(l))
		}
	}
	pic := func(id string) {
		if w >= SpriteCols && h >= 16 {
			out = append(append(out, spriteLines(id, st.base)...), "")
		}
	}
	member := func(m round.Member, you bool) {
		if m.Now != nil && w >= SpriteCols && h >= 18 {
			out = append(append(out, faceLines(content.Look{Race: m.Now.Race, Class: m.Now.Class}, st.base)...), "")
		}
		add(st.gold, m.Name)
		if m.Now != nil {
			add(st.text, m.Now.Name)
			add(st.text, shadeLine(*m.Now))
			if m.Now.Place != "" {
				add(st.muted, fmt.Sprintf(i18n.T("Tag %d, nahe %s"), m.Now.Day, m.Now.Place))
			}
		} else {
			add(st.muted, i18n.T("Gerade kein Held unterwegs"))
		}
		add(st.text, fmt.Sprintf(i18n.T("Erfolge: %d · Gefallene: %d"), m.Trophies, deaths(m)))
		today := d.Now.Local().Format(time.DateOnly)
		for _, r := range m.Daily {
			if r.Date == today {
				add(st.accent, fmt.Sprintf(i18n.T("Tageslauf heute: %d Punkte"), r.Score))
			}
		}
		if n := len(m.Shades); n > 0 {
			s := m.Shades[n-1]
			add(st.muted, i18n.T("Zuletzt: ")+s.Name+" · "+causeText(s.Report()))
		}
		if !you {
			add(st.muted, i18n.T("Letzte Nachricht: ")+since(m.At, d.Now))
		}
	}
	switch x := d.Row(g); x.Kind {
	case RoundName:
		pic("n/g_runde")
		add(st.text, i18n.T("So sehen dich die anderen. Nimm auf jedem deiner Rechner denselben Namen, dann bleibst du eine Person."))
	case RoundCode:
		pic("n/g_runde")
		add(st.text, i18n.T("Der Code ist zugleich der Schlüssel. Wer ihn hat, spielt mit und kann alles aus der Runde lesen. Schicke ihn nur deinen Freunden."))
	case RoundLoc:
		pic("n/g_runde")
		add(st.text, i18n.T("Ein Ordner, den ihr euch teilt: OneDrive, Dropbox, Nextcloud, Syncthing oder ein Laufwerk im Netz. Auch https://name:passwort@rechner/ordner/ (WebDAV) geht. Ohne Ordner tauscht ihr Flaschenpost aus."))
	case RoundGo:
		pic("n/g_runde")
		add(st.text, i18n.T("In die Runde kommen nur Spieldaten, verschlüsselt: Name, Held, Gräber, Steine, Pakete, Tagesläufe. Nie Verbindungen, Passwörter oder der Name deines Rechners."))
	case RoundMe:
		member(d.R.Me, true)
		if len(d.R.Friends) == 0 {
			out = append(out, "")
			add(st.text, i18n.T("Noch bist du allein. Unter Einrichten kopierst du den Code für deine Freunde."))
		}
	case RoundFriend:
		member(d.R.Friends[x.I], false)
	case RoundWrite, RoundNote:
		pic("n/g_stein")
		if x.Kind == RoundNote {
			n := d.R.Me.Notes[x.I]
			add(st.gold, i18n.T("„")+n.Text+i18n.T("“"))
			add(st.muted, n.At.Local().Format("02.01.2006"))
		}
		add(st.text, i18n.T("Deine Steine stehen in den Welten der anderen am Wegrand. Die letzten fünf bleiben."))
	case RoundTrace:
		t := g.Traces()[x.I]
		if t.Shade != nil {
			pic("n/g_totenlicht")
			add(st.gold, markText(*t.Shade))
			add(st.text, shadeLine(*t.Shade))
			add(st.muted, causeText(t.Shade.Report()))
		} else {
			pic("n/g_stein")
			add(st.gold, traceText(t))
		}
		if n := game.Dist(g.S.Pos, t.P); n > 0 {
			add(st.text, fmt.Sprintf(i18n.T("Von dir aus %s Richtung %s."), fields(n), DirName(game.DirKey(t.P.X-g.S.Pos.X, t.P.Y-g.S.Pos.Y))))
		}
	case RoundTo, RoundIn, RoundItem:
		if x.Kind != RoundItem || h >= 24 {
			pic("n/g_paket")
		}
		if x.Kind == RoundItem {
			out = append(out, itemDetail(g.S.Hero.Inv[x.I], w, st)...)
			out = append(out, "")
		}
		if x.Kind == RoundIn {
			add(st.text, i18n.T("Was drin ist, zeigt sich beim Öffnen. Ist das Stück zu stark für dich, trägst du es erst ab der passenden Stufe."))
		} else {
			add(st.text, i18n.T("Ein Rabe am Tag, ein Stück je Rabe. Mythische Stücke bleiben bei dir."))
			if err := d.R.CanSend(d.Now); err != nil {
				add(st.danger, err.Error())
			}
		}
		switch {
		case g != nil && g.S.Daily != "":
			add(st.danger, i18n.T("Im Tageslauf fliegen keine Raben."))
		case g == nil || !g.CanCollect():
			add(st.danger, i18n.T("Raben landen nur in Siedlungen."))
		case x.Kind == RoundItem && !g.CanParcel(x.I):
			add(st.danger, i18n.T("Dieses Stück kann nicht mit."))
		}
	case RoundCopy:
		pic("n/g_runde")
		add(st.gold, d.R.Code)
		add(st.text, i18n.T("Diesen Code geben deine Freunde beim Beitreten ein, dazu denselben Ordner. Er ist der Schlüssel zu eurer Runde."))
	case RoundBottle, RoundUncork:
		pic("n/g_paket")
		if x.Kind == RoundBottle {
			add(st.text, i18n.T("Packt das Neueste von dir in einen verschlüsselten Text. Schick ihn per Chat oder Mail, nur eure Runde kann ihn öffnen."))
		} else {
			add(st.text, i18n.T("Kopiere den ganzen Text, der mit DEIMELIS1 beginnt, und füge ihn hier ein."))
		}
	case RoundSync:
		pic("n/g_runde")
		add(st.text, i18n.T("Geschieht von selbst beim Öffnen und alle paar Minuten. Ihr müsst nicht zur selben Zeit spielen."))
		if d.R.Loc == "" {
			add(st.muted, i18n.T("Ohne Ordner geht es nur per Flaschenpost."))
		}
		if d.R.Err != "" {
			add(st.danger, d.R.Err)
		}
	case RoundLeave:
		add(st.text, i18n.T("Löscht die Runde von diesem Rechner. Deine Datei im Ordner bleibt liegen, mit demselben Code und Namen kommst du zurück."))
	}
	return out
}

// FriendSaga: jüngste Heldengeschichte eines Mitspielers.
func FriendSaga(m round.Member) (game.Shade, bool) {
	for _, s := range slices.Backward(m.Shades) {
		if s.Saga != "" {
			return s, true
		}
	}
	return game.Shade{}, false
}

func deaths(m round.Member) int {
	n := 0
	for _, s := range m.Shades {
		if s.End == game.EndDeath {
			n++
		}
	}
	return n
}

// RenderRound: Reiter, Zeilen links, Auskunft rechts.
func RenderRound(d Round, g *game.Game, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := min(w-4, 112)
	rw := 40
	wide := iw >= 44+4+rw
	lw := iw
	if wide {
		lw = iw - rw - 4
	} else {
		rw = iw
	}
	foot := append([]string{""}, st.keyRows(st.muted, d.keys(g), iw)...)

	var head []string
	if d.R != nil {
		line := ""
		for i := range RoundTabs {
			s := " " + roundTabName(i) + " "
			if i == RoundParcels && len(d.R.Incoming()) > 0 {
				s = fmt.Sprintf(" %s ● ", roundTabName(i))
			}
			style := st.muted
			if i == d.Tab {
				style = st.bar.Bold(true)
			}
			if i > 0 {
				line += " "
			}
			line += o.tab(style.Render(s), i)
		}
		head = append(head, ansi.Truncate(line, iw, "…"))
	} else {
		head = append(head, st.accent.Render(ansi.Truncate(i18n.T("Spielt zusammen, jeder zu seiner Zeit"), iw, "…")))
	}
	msg, ms := d.Msg, st.ok
	if d.Err != "" {
		msg, ms = d.Err, st.danger
	}
	head = append(head, ms.Render(ansi.Truncate(msg, iw, "…")))
	room := h - 2 - len(foot) - len(head)

	info := roundInfo(d, g, rw, room, st)
	rows := room
	if !wide {
		info = roundInfo(d, g, rw, 0, st) // ohne Bild
		rows = max(4, min(room-3, room-len(info)-1))
	}
	all := d.Rows(g)
	sel := min(max(d.Sel, 0), len(all)-1)
	from := max(0, min(sel-rows/2, len(all)-rows))
	var left []string
	for i := from; i < len(all) && len(left) < rows; i++ {
		text, tail := roundRowText(d, g, all[i], st)
		mark, style := "  ", st.text
		if i == sel {
			mark, style = "▶ ", st.gold
		}
		if k := all[i].Kind; k == RoundIn || k == RoundGo {
			style = st.gold
		}
		if tail != "" {
			tail = " " + tail
		}
		tw := max(6, lw-2-lipgloss.Width(tail))
		if d.Edit != RoundInfo && i == sel { // beim Tippen das Ende zeigen
			if n := lipgloss.Width(text); n > tw {
				text = "…" + ansi.TruncateLeft(text, n-tw+1, "")
			}
		}
		text = ansi.Truncate(text, tw, "…")
		text += strings.Repeat(" ", max(0, tw-lipgloss.Width(text)))
		if all[i].Kind != RoundItem {
			text = style.Render(text)
		}
		left = append(left, st.pick(i == sel, mark+text+st.muted.Render(tail), lw, NoTab, i))
	}
	var body []string
	if wide {
		body = joinH(steady(left, nil, room), info, 4)
	} else {
		body = append(append(left, ""), info...)
	}
	return fit(place(frame(steady(append(head, body...), foot, h-2), iw, i18n.T("Runde · Deimelis"), st, o), w, full), w, full)
}
