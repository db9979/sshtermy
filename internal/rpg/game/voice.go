package game

import "strconv"

// Stimmen: Texte, die eine KI beisteuert (Schalter in der Oberfläche,
// anfangs aus). Sie ändern nie Werte, Beute oder Regeln. Ohne KI gibt es die
// festen Texte.

const (
	EvPalSay = "pal_say" // Arg: Name, Arg2: Satz
	EvTaunt  = "taunt"   // Arg: Erzfeind, Arg2: Satz, leer = fester Text (Taunt)

	// Wie der Held dem Erzfeind zuletzt begegnet ist.
	MetKill = ""     // er hat einen Helden erschlagen
	MetFled = "fled" // der Held ist davongelaufen

	// AskLen: so lang darf eine eigene Frage sein.
	AskLen = 160
	askMax = 4 // so viele Fragen kennt die Person noch
)

// Voice: freies Gespräch mit einer Person. Lebt nur, solange das Spiel
// offen ist; gespeichert wird davon nichts.
type Voice struct {
	On     bool // freie Fragen möglich
	Typing bool
	Busy   bool
	Input  string
	Answer string
	Hist   [][2]string // Frage, Antwort
	seq    int
}

// Asked: die getippte Frage abschicken. seq kennzeichnet sie für Answered.
func (g *Game) Asked() (q string, seq int, ok bool) {
	v := &g.Voice
	if !v.Typing || v.Input == "" || g.S.Town == nil || g.S.Town.NPC < 0 {
		return "", 0, false
	}
	q = v.Input
	v.seq++
	v.Typing, v.Busy, v.Input, v.Answer = false, true, "", ""
	g.S.Town.Say, g.S.Town.Args = "ask", nil
	return q, v.seq, true
}

// Answered: Antwort zur Frage seq (leer: die Person weiß es nicht).
func (g *Game) Answered(seq int, q, answer string) {
	v := &g.Voice
	if seq != v.seq || !v.Busy {
		return // Gespräch vorbei oder neue Frage
	}
	v.Busy, v.Answer = false, answer
	if answer != "" {
		v.Hist = append(v.Hist, [2]string{q, answer})
		v.Hist = v.Hist[max(0, len(v.Hist)-askMax):]
	}
}

// hush: neues Gespräch, altes vergessen.
func (g *Game) hush() { g.Voice = Voice{On: g.Voice.On, seq: g.Voice.seq + 1} }

// PalSay: der Gefährte sagt etwas (nur ins Protokoll).
func (g *Game) PalSay(name, text string) {
	if p := g.S.Hero.Pal; p != nil && p.Name == name && text != "" && !g.NeedsHero() {
		g.log(EvPalSay, name, text)
	}
}

// SetTaunt: Spruch für das nächste Treffen mit dem Erzfeind name.
func (g *Game) SetTaunt(name, text string) {
	if n := g.S.World.Nemesis; n != nil && n.Name == name {
		n.Taunt = text
	}
}

// taunt: der Erzfeind erinnert sich, beim Treffen einmal.
func (g *Game) taunt() {
	n := g.S.World.Nemesis
	text := n.Taunt
	if text == "" {
		text = "#" + n.Met + strconv.Itoa(pick(g.nemesisRng(0x44), Taunts))
	}
	g.log(EvTaunt, n.Name, text)
	n.Taunt = ""
}

// Taunts: feste Sprüche je Art der letzten Begegnung.
const Taunts = 3

// NemesisHere: der Erzfeind steht im Kampf.
func (g *Game) NemesisHere() bool {
	b := g.S.Battle
	return b != nil && len(b.Units) > 1 && b.Units[1].Nem > 0
}
