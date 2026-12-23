package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
)

// Texte von der KI: hier entstehen die Aufträge an sie, nur aus Spieldaten,
// und die Bildschirme dazu. Was zurückkommt, ist immer nur Text.

// Stimmen, einzeln schaltbar.
const (
	TellNPC = iota
	TellSaga
	TellPal
	TellFoe
	TellPics
	TellForge
	TellCount
)

// Prompt: Auftrag an die KI.
type Prompt struct {
	System, User string
	Tokens       int
	Limit        int // Zeichen der Antwort
}

func tellLang() string {
	if i18n.English() {
		return "Write in English."
	}
	return "Schreibe Deutsch, in ganzen, einfachen Sätzen."
}

const tellFrame = "Du schreibst Texte für das Rollenspiel „Deimelis“, eine herbe, leise humorvolle Fantasywelt, in der Salz das Geld ist. " +
	"Halte dich an die Angaben. Erfinde keine Orte, Schätze, Aufträge, Belohnungen, Werte oder Tasten. " +
	"Antworte nur mit dem Text selbst: keine Überschrift, keine Anführungszeichen, kein Markdown, keine Gedankenstriche. "

// worldFacts: Ort und Zeit, wie sie jeder dort kennt.
func worldFacts(g *game.Game) string {
	var sb strings.Builder
	day := "Tag"
	if g.Night() {
		day = "Nacht"
	}
	fmt.Fprintf(&sb, "Zeit: Tag %d, %s, %s. Wetter: %s.\n", g.Day(), day, SeasonName(g.Season()), WeatherName(g.Weather()))
	h := &g.S.Hero
	fmt.Fprintf(&sb, "Held: %s, %s, %s, Stufe %d.\n", h.Name, RaceName(h.Race), ClassName(h.Class), h.Level)
	return sb.String()
}

// lifeFacts: die letzten n großen Augenblicke.
func lifeFacts(g *game.Game, n int) string {
	var sb strings.Builder
	life := g.S.Hero.Life
	for _, e := range life[max(0, len(life)-n):] {
		if t := lifeText(g, e); t != "" {
			fmt.Fprintf(&sb, "- Tag %d: %s\n", e.Minute/1440+1, t)
		}
	}
	return sb.String()
}

// NPCPrompt: freie Frage q an die Person im Gespräch.
func NPCPrompt(g *game.Game, q string) (Prompt, bool) {
	t, p := g.S.Town, g.TownPlanNow()
	if t == nil || p == nil || t.NPC < 0 || t.NPC >= len(p.NPCs) {
		return Prompt{}, false
	}
	n := p.NPCs[t.NPC]
	pl := g.W.Places[t.Place]
	ro, _ := content.Get().Role(n.Role)
	var sb strings.Builder
	mood := []string{"freundlich", "zurückhaltend", "kühl und misstrauisch"}[min(g.Mood(), 2)]
	fmt.Fprintf(&sb, "Du bist %s, %s in %s (%s). Der Ort gehört zu: %s. Du bist zum Helden %s.\n", n.Name, RoleName(n.Role), pl.Name, KindName(pl.Kind), FactionName(g.PlaceFaction(t.Place)), mood)
	fmt.Fprintf(&sb, "Über dich: %s\n", fill(ro.About.S(), "place", pl.Name))
	sb.WriteString(worldFacts(g))
	if s := StoryGoalText(g); s != "" {
		fmt.Fprintf(&sb, "Worum es dem Helden geht: %s\n", s)
	}
	if nm := g.S.World.Nemesis; nm != nil {
		fmt.Fprintf(&sb, "Man fürchtet hier: %s, %s (%s).\n", nm.Name, NemesisTitle(nm.Title), EnemyName(nm.Enemy))
	}
	k := 0
	for i, x := range g.W.Places {
		if d := game.Dist(g.S.Pos, game.Point{X: x.X, Y: x.Y}); i != t.Place && k < 8 && d <= 40 && g.Found(i) {
			fmt.Fprintf(&sb, "Bekannter Ort: %s (%s), %s Richtung %s.\n", x.Name, KindName(x.Kind), fields(d), DirName(game.DirKey(x.X-pl.X, x.Y-pl.Y)))
			k++
		}
	}
	if s := lifeFacts(g, 6); s != "" {
		sb.WriteString("Was man sich über den Helden erzählt:\n" + s)
	}
	for _, h := range g.Voice.Hist {
		fmt.Fprintf(&sb, "Schon gefragt: %s\nDeine Antwort war: %s\n", h[0], h[1])
	}
	fmt.Fprintf(&sb, "\nDer Held sagt zu dir: %s", q)
	return Prompt{System: tellFrame + "Bleibe in der Rolle der Person und sprich den Helden an. Höchstens zwei kurze Sätze, zusammen höchstens 40 Wörter. " +
		"Weißt du etwas nicht, dann sag das auf deine Art. Fragen nach der Welt außerhalb des Spiels verstehst du nicht. " + tellLang(),
		User: sb.String(), Tokens: 180, Limit: 300}, true
}

// SagaPrompt: Heldengeschichte zum Ende eines Laufs. g darf nil sein, dann
// bleibt der Bericht aus den Hallen.
func SagaPrompt(g *game.Game, r game.Report) Prompt {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Held: %s, %s, %s, Stufe %d. Geschichte: %s. Der Weg dauerte %d Tage.\n", r.Name, RaceName(r.Race), ClassName(r.Class), r.Level, taleTitle(r.Tale), r.Day)
	fmt.Fprintf(&sb, "Ende: %s (%s)", endName(r), causeText(r))
	if r.Place != "" {
		fmt.Fprintf(&sb, " Nahe %s.", r.Place)
	}
	sb.WriteString("\n")
	for _, d := range r.Deeds {
		fmt.Fprintf(&sb, "- %s %s\n", r.Name, deedText(d))
	}
	if g != nil && g.S.Hero.Run == r.Run {
		sb.WriteString("Lebenslauf:\n" + lifeFacts(g, 40))
	}
	if len(r.Last) > 0 {
		sb.WriteString("Die letzten Augenblicke:\n")
		for _, e := range r.Last {
			fmt.Fprintf(&sb, "- %s\n", entryText(e))
		}
	}
	return Prompt{System: tellFrame + "Erzähle die Saga dieses Helden, wie sie am Feuer erzählt wird: drei bis vier kurze Absätze, zusammen höchstens 170 Wörter, in der Vergangenheit. " +
		"Nenne wirkliche Orte und Taten aus der Liste. Der letzte Satz soll nachklingen. " + tellLang(), User: sb.String(), Tokens: 600, Limit: SagaLen}
}

// SagaLen: längste Saga in Zeichen.
const SagaLen = round.SagaLen

// PalPrompt: der Gefährte bemerkt, was eben geschah.
func PalPrompt(g *game.Game) (Prompt, bool) {
	p := g.S.Hero.Pal
	if p == nil {
		return Prompt{}, false
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Du bist %s, %s und Gefährte des Helden. Vertrauen: %d von %d.\n", p.Name, palKind(p.Kind), p.Trust(), game.TrustMax)
	sb.WriteString(worldFacts(g) + "Eben geschah:\n")
	for _, e := range g.S.Log[max(0, len(g.S.Log)-6):] {
		if e.Kind != game.EvPalSay {
			fmt.Fprintf(&sb, "- %s\n", entryText(e))
		}
	}
	return Prompt{System: tellFrame + "Sag als Gefährte einen einzigen kurzen Satz dazu, höchstens zwölf Wörter, trocken oder herzlich, je nach Vertrauen. " + tellLang(),
		User: sb.String(), Tokens: 60, Limit: 110}, true
}

// FoePrompt: Spruch des Erzfeinds für das nächste Treffen.
func FoePrompt(g *game.Game) (Prompt, bool) {
	n := g.S.World.Nemesis
	if n == nil {
		return Prompt{}, false
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Du bist %s, %s, ein %s und der Erzfeind des Helden. Erschlagene Helden: %d.\n", n.Name, NemesisTitle(n.Title), EnemyName(n.Enemy), n.Kills)
	sb.WriteString(worldFacts(g))
	switch {
	case n.Met == game.MetFled:
		sb.WriteString("Beim letzten Mal ist der Held vor dir davongelaufen.\n")
	case n.Last == g.S.Hero.Name:
		sb.WriteString("Beim letzten Mal hast du genau diesen Helden niedergeschlagen.\n")
	default:
		fmt.Fprintf(&sb, "Dein letztes Opfer hieß %s, der jetzige Held folgt ihm nach.\n", n.Last)
	}
	return Prompt{System: tellFrame + "Du triffst den Helden wieder. Sag einen einzigen spöttischen Satz, der an das letzte Mal erinnert, höchstens sechzehn Wörter, ohne Schimpfwörter. " + tellLang(),
		User: sb.String(), Tokens: 80, Limit: 140}, true
}

// tauntText: Spruch des Erzfeinds, fest („#…“) oder von der KI.
func tauntText(s string) string {
	if !strings.HasPrefix(s, "#") {
		return s
	}
	kind, n := strings.TrimRight(s[1:], "0123456789"), int(s[len(s)-1]-'0')
	all := [game.Taunts]string{i18n.T("Du riechst nach dem Letzten, den ich begraben habe."), i18n.T("Schon wieder einer. Ich verliere langsam den Überblick."), i18n.T("Bleib ruhig stehen. Der Vorige hat das auch versucht.")}
	if kind == game.MetFled {
		all = [game.Taunts]string{i18n.T("Du bist zurück. Hast du deinen Mut wiedergefunden?"), i18n.T("Diesmal kenne ich deinen Rücken schon."), i18n.T("Lauf ruhig wieder. Ich habe Zeit.")}
	}
	return all[min(max(n, 0), game.Taunts-1)]
}

func voiceEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvPalSay:
		return e.Arg + ": " + i18n.T("„") + e.Arg2 + i18n.T("“")
	case game.EvTaunt:
		return e.Arg + ": " + i18n.T("„") + tauntText(e.Arg2) + i18n.T("“")
	}
	return ""
}

// Tell: Bildschirm „KI-Texte“ (Taste I).
type Tell struct {
	On    [TellCount]bool
	Sel   int
	Ready bool   // eine KI ist eingerichtet
	Where string // Modell und Rechner, an den die Texte gehen
	Own   bool   // eigene KI (bleibt im eigenen Netz)

	// Bild-KI
	Model    string // gewähltes Modell, leer = noch keins
	PicWhere string // Rechner, leer = kein passender
	PicOwn   bool
	PicBusy  bool
	PicErr   string
	Typing   bool // Adresse wird eingegeben
	Input    string
}

func tellName(i int) string {
	return [TellCount]string{i18n.T("Freie Gespräche"), i18n.T("Deine Saga"), i18n.T("Gefährte redet mit"), i18n.T("Erzfeind erinnert sich"), i18n.T("Bilder deiner Taten"), i18n.T("Mitautor im Editor")}[i]
}

func tellDesc(i int) string {
	return [TellCount]string{
		i18n.T("In Siedlungen kannst du Leuten eigene Fragen stellen. Sie antworten in ihrer Rolle und wissen nur, was man dort wissen kann."),
		i18n.T("Endet ein Lauf, schreibt die KI aus dem Lebenslauf eine kurze Heldengeschichte. Du findest sie in den Hallen, und deine Runde kann sie lesen."),
		i18n.T("Dein Gefährte sagt ab und zu einen Satz zu dem, was gerade geschah."),
		i18n.T("Triffst du deinen Erzfeind wieder, spielt er auf eure letzte Begegnung an."),
		i18n.T("Große Siege, mythische Funde und das Ende deines Helden malt eine Bild-KI, während du weiterspielst. Die Bilder hängen im Lebenslauf und in den Hallen."),
		i18n.T("Baust du ein eigenes Abenteuer, schlägt die KI Namen und Texte vor und schreibt auf Wunsch einen ganzen Entwurf. Ablauf, Orte, Gegner und Lohn bestimmen weiter du und das Spiel."),
	}[i]
}

// RenderTell: Schalter, wohin die Texte gehen, was gesendet wird.
func RenderTell(d Tell, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = min(dlgH(h), 26)
	iw := roomW(w, 88)
	keys := i18n.T("↑↓ wählen · Enter an oder aus · Esc zurück")
	switch {
	case d.Typing:
		keys = i18n.T("Enter übernehmen · Esc abbrechen")
	case d.Sel == TellPics:
		keys = i18n.T("↑↓ wählen · Enter an oder aus · m anderes Modell · a Adresse · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	lw := iw
	pic := iw >= SpriteCols+40 && room >= 16
	if pic {
		lw = iw - SpriteCols - 3
	}
	var out []string
	add := func(s lipgloss.Style, x string, w int) {
		for _, l := range wrap(x, w) {
			out = append(out, s.Render(l))
		}
	}
	add(st.text, i18n.T("Eine KI schreibt Texte dazu. Regeln, Werte und Beute bleiben unberührt, und ohne KI gelten die festen Texte."), lw)
	out = append(out, "")
	for i := range TellCount {
		mark, style := "  ", st.text
		if i == d.Sel {
			mark, style = "▶ ", st.gold
		}
		state := st.muted.Render(i18n.T("aus"))
		if d.On[i] {
			state = st.ok.Render(i18n.T("an"))
		}
		out = append(out, st.pick(i == d.Sel, mark+style.Render(padCell(tellName(i), max(8, lw-8)))+" "+state, lw, NoTab, i))
	}
	if pic {
		out = joinH(out, spriteLines("n/g_feder", st.base), 3)
	}
	out = append(out, "")
	add(st.muted, tellDesc(min(max(d.Sel, 0), TellCount-1)), iw)
	out = append(out, "")
	switch {
	case d.Sel == TellPics:
		d.picLines(add, st, iw)
	case !d.Ready:
		add(st.danger, i18n.T("Noch ist keine KI eingerichtet oder sie ist ausgeschaltet. Das geht außerhalb des Spiels in den Einstellungen unter KI."), iw)
	case d.Own:
		add(st.ok, fmt.Sprintf(i18n.T("Geht an deine eigene KI: %s"), d.Where), iw)
	default:
		add(st.gold, fmt.Sprintf(i18n.T("Geht an: %s. Das kann etwas kosten."), d.Where), iw)
	}
	add(st.muted, i18n.T("Gesendet werden nur Spieldaten: Held, Ort, Erlebnisse, deine Frage und die Texte deines Abenteuers. Nie Server, Terminalinhalt oder Zugangsdaten."), iw)
	return fit(place(frame(steady(out, foot, h-2), iw, i18n.T("KI-Texte · Deimelis"), st, o), w, full), w, full)
}

// picLines: wohin die Beschreibungen gehen und welches Modell malt.
func (d Tell) picLines(add func(lipgloss.Style, string, int), st sty, iw int) {
	if d.Typing {
		add(st.accent, i18n.T("Adresse der Bild-KI (leer: wie die eingestellte KI):"), iw)
		add(st.text, d.Input+"▏", iw)
		return
	}
	model := d.Model
	if model == "" {
		model = i18n.T("noch keins, m wählt eins")
	}
	switch {
	case d.PicWhere == "":
		add(st.danger, i18n.T("Die eingestellte KI kann keine Bilder malen. Mit a trägst du die Adresse einer Bild-KI ein, etwa http://mein-rechner:4000/v1."), iw)
	case d.PicOwn:
		add(st.ok, fmt.Sprintf(i18n.T("Malt auf deiner eigenen KI: %s · Modell: %s"), d.PicWhere, model), iw)
	default:
		add(st.gold, fmt.Sprintf(i18n.T("Malt bei: %s · Modell: %s. Das kann etwas kosten."), d.PicWhere, model), iw)
	}
	switch {
	case d.PicErr != "":
		add(st.danger, d.PicErr, iw)
	case d.PicBusy:
		add(st.accent, i18n.T("Gerade entsteht ein Bild."), iw)
	}
}

// Saga: Bildschirm mit der Heldengeschichte.
type Saga struct {
	R    game.Report
	Busy bool
	Can  bool // die KI kann sie jetzt schreiben
	Err  string
	Top  int
}

// Lines: Zeilen der Saga bei Breite w.
func (d Saga) lines(w int) []string {
	var out []string
	for i, para := range strings.Split(d.R.Saga, "\n\n") {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, wrap(para, w)...)
	}
	return out
}

// RenderSaga: Bild des Helden, Titel, Geschichte.
func RenderSaga(d Saga, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := roomW(w, 76)
	r := d.R
	keys := i18n.T("Esc zurück")
	switch {
	case d.Busy:
	case r.Saga == "" && d.Can:
		keys = i18n.T("Enter schreiben lassen · Esc zurück")
	case r.Saga != "":
		keys = i18n.T("↑↓ blättern · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	head := []string{st.gold.Render(ansi.Truncate(r.Name, max(4, iw-SpriteCols-3), "…")),
		st.text.Render(ansi.Truncate(reportTitle(r), max(4, iw-SpriteCols-3), "…")),
		st.muted.Render(ansi.Truncate(taleTitle(r.Tale), max(4, iw-SpriteCols-3), "…")),
		st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Tag %d"), r.Day)+" · "+endName(r), max(4, iw-SpriteCols-3), "…"))}
	if face := faceLines(content.Look{Race: r.Race, Class: r.Class}, st.base); room >= len(face)+10 && iw >= SpriteCols+20 {
		head = joinH(face, head, 3)
	} else {
		head = head[:2]
	}
	head = append(head, "")
	if p := eventPic(DeathPicKey(r.Run), deathScene(r), st); p != nil && r.Run != "" && iw >= eventCols && room >= len(head)+eventRows+8 {
		head = append(append(head, centeredIn(p, iw)...), "")
	}
	var body []string
	switch {
	case d.Err != "":
		for _, l := range wrap(d.Err, iw) {
			body = append(body, st.danger.Render(l))
		}
	case r.Saga == "" && d.Busy:
		body = append(body, st.accent.Render(ansi.Truncate(i18n.T("Am Feuer wird es still, jemand räuspert sich …"), iw, "…")))
	case r.Saga == "":
		for _, l := range wrap(i18n.T("Von diesem Helden erzählt noch niemand."), iw) {
			body = append(body, st.muted.Render(l))
		}
	default:
		n := max(1, room-len(head))
		all := d.lines(iw)
		top := min(max(d.Top, 0), max(0, len(all)-n))
		for i, l := range all[top:min(len(all), top+n)] {
			if i == n-1 && top+n < len(all) {
				l = ansi.Truncate(l, max(1, iw-2), "") + " ↓"
			}
			body = append(body, st.text.Render(l))
		}
	}
	return fit(place(frame(steady(append(head, body...), foot, h-2), iw, i18n.T("Saga · Deimelis"), st, o), w, full), w, full)
}

// MaxTop: so weit lässt sich blättern.
func (d Saga) MaxTop(w int) int { return max(0, len(d.lines(roomW(w, 76)))-4) }
