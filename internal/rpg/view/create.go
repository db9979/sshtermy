package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Felder der Erschaffung (Create.Focus).
const (
	CrRace = iota
	CrClass
	CrBackground
	CrName
	CrAttr0 // … CrAttr0+5
	CrMode  = CrAttr0 + 6
	CrCount = CrMode + 1
)

// Modes: wählbare Todesmodi in Reihenfolge (Normal ist Voreinstellung).
var Modes = []game.Mode{game.Lenient, game.Normal, game.Iron}

// Create: Erschaffung des Helden auf einem Bildschirm.
type Create struct {
	Focus      int
	Race       int
	Class      int
	Background int
	Name       string
	Base       [6]int
	Mode       int // Index in Modes
	Hybrids    bool
	IronWarned bool // Hinweis zu Eisen gesehen
	Waiting    bool // Held fertig, Welt entsteht noch
	Err        string
}

// Classes: wählbare Klassen (Hybride nur, wenn freigeschaltet).
func (c *Create) Classes() []content.Class {
	var out []content.Class
	for _, cl := range content.Get().Classes {
		if !cl.Hybrid || c.Hybrids {
			out = append(out, cl)
		}
	}
	return out
}

// Hero: Held aus der aktuellen Auswahl.
func (c *Create) Hero() (game.Hero, error) {
	s := content.Get()
	cls := c.Classes()
	if c.Race < 0 || c.Race >= len(s.Races) || c.Class < 0 || c.Class >= len(cls) || c.Background < 0 || c.Background >= len(s.Backgrounds) {
		return game.Hero{}, game.ErrHero
	}
	return game.NewHero(c.Name, s.Races[c.Race].ID, cls[c.Class].ID, s.Backgrounds[c.Background].ID, c.Base, c.Hybrids)
}

// PointsLeft: übrige Punkte im Punktekauf.
func (c *Create) PointsLeft() int { return game.BuyBudget - game.BuyCost(c.Base) }

func modeName(m game.Mode) string {
	switch m {
	case game.Lenient:
		return i18n.T("Nachsichtig")
	case game.Iron:
		return i18n.T("Eisen")
	}
	return i18n.T("Normal")
}

func modeDesc(m game.Mode) string {
	switch m {
	case game.Lenient:
		return i18n.T("Nach dem Tod zurück in die letzte Siedlung, ein Fünftel Salz und Erfahrung weg.")
	case game.Iron:
		return i18n.T("Der Tod beendet den Lauf. Kein Zurückspulen, kein Laden. Die Welt bleibt, der Held nicht.")
	}
	return i18n.T("Nach dem Tod zurück in die letzte Siedlung; Salz und Ausrüstung bleiben am Grab und warten dort.")
}

// RenderCreate: Bildschirm „Held erschaffen“.
func RenderCreate(c Create, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	s := content.Get()
	cls := c.Classes()
	race := s.Races[min(c.Race, len(s.Races)-1)]
	cl := cls[min(c.Class, len(cls)-1)]
	bg := s.Backgrounds[min(c.Background, len(s.Backgrounds)-1)]
	hero, _ := c.Hero()
	if hero.Level == 0 { // Name fehlt noch: Vorschau trotzdem zeigen
		tmp := c
		tmp.Name = "?"
		hero, _ = tmp.Hero()
	}

	lw := 36
	row := func(f int, label, value string) string {
		mark, ls, vs := "  ", st.muted, st.text
		if c.Focus == f {
			mark, ls, vs = "▶ ", st.accent, st.gold
			value = o.press("‹", "←") + " " + ansi.Truncate(value, lw-20, "…") + " " + o.press("›", "→")
		}
		return st.pick(c.Focus == f, ls.Render(fmt.Sprintf("%s%-14s", mark, label))+vs.Render(value), lw, NoTab, f)
	}
	left := []string{
		row(CrRace, i18n.T("Volk"), race.Name.S()),
		row(CrClass, i18n.T("Klasse"), cl.Name.S()),
		row(CrBackground, i18n.T("Hintergrund"), bg.Name.S()),
	}
	name := c.Name
	if c.Focus == CrName {
		left = append(left, st.pick(true, st.accent.Render(fmt.Sprintf("▶ %-14s", i18n.T("Name")))+st.gold.Render(ansi.Truncate(name+"▏", lw-16, "…")), lw, NoTab, CrName))
	} else {
		left = append(left, st.pick(false, st.muted.Render(fmt.Sprintf("  %-14s", i18n.T("Name")))+st.text.Render(ansi.Truncate(name, lw-16, "…")), lw, NoTab, CrName))
	}
	left = append(left, "", st.muted.Render(fmt.Sprintf(i18n.T("  Werte (Punkte übrig: %d)"), c.PointsLeft())))
	for i := range 6 {
		left = append(left, row(CrAttr0+i, AttrName(i), fmt.Sprintf("%2d", c.Base[i])))
	}
	left = append(left, "", row(CrMode, i18n.T("Todesmodus"), modeName(Modes[c.Mode])))

	// Vorschau rechts: Endwerte und Texte zum gewählten Feld
	rw := max(20, min(w-4, 110)-lw-3)
	full := rw
	var fig []string
	if h >= 26 && rw >= FigureCols+30 { // Figur links, Werte rechts daneben
		fig = figureLines(kitLook(race.ID, cl), st.base)
		rw -= FigureCols + 2
	}
	t := func(s string) string { return ansi.Truncate(s, rw, "…") }
	var right []string
	var a1 strings.Builder
	for i := range 6 {
		fmt.Fprintf(&a1, "%s %2d (%s)  ", AttrShort(i), hero.Attr(i), signed(dice.Mod(hero.Attr(i))))
		if i == 2 || rw < 34 && i%2 == 1 && i < 5 {
			right = append(right, st.text.Render(t(strings.TrimSpace(a1.String()))))
			a1.Reset()
		}
	}
	right = append(right, st.text.Render(t(strings.TrimSpace(a1.String()))))
	res := fmt.Sprintf(i18n.T("LP %d · AU %d · Rüstung %d · Salz %d"), hero.MaxHP(), hero.MaxSP(), hero.AC(), hero.Salt)
	if hero.MaxMP() > 0 {
		res = fmt.Sprintf(i18n.T("LP %d · MA %d · AU %d · Rüstung %d · Salz %d"), hero.MaxHP(), hero.MaxMP(), hero.MaxSP(), hero.AC(), hero.Salt)
	}
	for _, l := range wrap(res, rw) {
		right = append(right, st.gold.Render(l))
	}
	right = append(right, "")
	wrapAdd := func(head string, body string) {
		right = append(right, st.accent.Render(t(head)))
		for _, l := range wrap(body, rw) {
			right = append(right, st.keys(st.text, l))
		}
		right = append(right, "")
	}
	switch {
	case c.Focus == CrRace:
		wrapAdd(race.Name.S(), race.Desc.S()+" "+race.Trait.S())
	case c.Focus == CrClass:
		wrapAdd(cl.Name.S(), cl.Desc.S())
	case c.Focus == CrBackground:
		wrapAdd(bg.Name.S(), bg.Desc.S()+" "+bg.Consequence.S())
	case c.Focus == CrMode:
		wrapAdd(modeName(Modes[c.Mode]), modeDesc(Modes[c.Mode]))
	case c.Focus >= CrAttr0 && c.Focus < CrMode:
		wrapAdd(AttrName(c.Focus-CrAttr0), i18n.T("Punktekauf: jeder Wert 8 bis 15, 14 und 15 kosten mehr. Volk und Hintergrund kommen obendrauf."))
	default:
		wrapAdd(i18n.T("Name"), i18n.T("Steht auf dem Grabstein und in den Hallen. Strg+R schlägt einen vor."))
	}
	if Modes[c.Mode] == game.Iron {
		right = append(right, st.danger.Render(t(i18n.T("■ Eisen: ein Tod ist endgültig, auch nach dem Sync."))))
	}

	// feste Größe: Breite und Höhe hängen nicht vom gewählten Feld ab, sonst
	// springt der Kasten bei jedem ↑↓ (Beschreibungen sind verschieden lang)
	if fig != nil {
		right = joinH(fig, right, 2)
	}
	iw := min(w-4, lw+3+full)
	body := steady(joinH(left, right, 3), nil, max(len(left), 16))
	body = append(body, "")
	switch {
	case c.Waiting:
		body = append(body, st.gold.Render(i18n.T("Die Welt entsteht noch …")))
	case c.Err != "":
		body = append(body, st.danger.Render(c.Err))
	case Modes[c.Mode] == game.Iron && c.IronWarned:
		body = append(body, st.keys(st.danger, i18n.T("Wirklich Eisen? Enter noch einmal bestätigt.")))
	default:
		body = append(body, "")
	}
	body = append(body, st.keys(st.muted, i18n.T("↑↓ Feld · ←→ ändern · Strg+R Name · Enter aufbrechen")))
	return fit(center(frame(body, iw, i18n.T("Held erschaffen · Deimelis"), st, o), iw, w, h), w, h)
}

// wrap: Text in Zeilen höchstens w breit (an Leerzeichen).
func wrap(s string, w int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		switch {
		case line == "":
			line = word
		case lipgloss.Width(line)+1+lipgloss.Width(word) <= w:
			line += " " + word
		default:
			out = append(out, line)
			line = word
		}
	}
	if line != "" {
		out = append(out, ansi.Truncate(line, w, "…"))
	}
	return out
}
