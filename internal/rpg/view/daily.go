package view

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Daily: Bildschirm „Tageslauf“ (D).
type Daily struct {
	Today   string // heute, 2026-12-22
	Back    int    // so viele Tage zurückgeblättert
	Halls   []game.Report
	Running bool // der heutige Lauf ist angefangen und nicht zu Ende
	Busy    bool // Welt entsteht gerade
	Err     string
}

// DailyBack: so weit lässt sich zurückblättern.
const DailyBack = 30

// Date: gezeigter Tag.
func (d Daily) Date() string {
	t, err := time.Parse(time.DateOnly, d.Today)
	if err != nil {
		return d.Today
	}
	return t.AddDate(0, 0, -d.Back).Format(time.DateOnly)
}

// Mine: eigener Lauf am gezeigten Tag.
func (d Daily) Mine() (game.Report, bool) {
	for _, r := range game.DailyRanks(d.Halls, d.Date()) {
		if r.Player == "" {
			return r, true
		}
	}
	return game.Report{}, false
}

// CanStart: heute noch zu spielen (oder fortzusetzen)?
func (d Daily) CanStart() bool {
	_, done := d.Mine()
	return d.Back == 0 && !d.Busy && !done
}

// dayName: 2026-12-22 → 22.12.2026.
func dayName(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	if i18n.English() {
		return t.Format("Jan 2, 2006")
	}
	return t.Format("02.01.2006")
}

// RenderDaily: links der Held des Tages und die Regeln, rechts die Bestenliste.
func RenderDaily(d Daily, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := roomW(w, 104)
	lw := 46
	wide := iw >= lw+4+30
	if !wide {
		lw = iw
	}
	plan := game.DailyOf(d.Date())
	mine, done := d.Mine()

	keys := i18n.T("← → Tag · Esc zurück")
	switch {
	case d.Busy:
		keys = i18n.T("Die Welt des Tages entsteht …")
	case d.CanStart() && d.Running:
		keys = i18n.T("Enter weiterspielen · ← → Tag · Esc zurück")
	case d.CanStart():
		keys = i18n.T("Enter aufbrechen · ← → Tag · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)

	c := content.Get()
	ra, _ := c.Race(plan.Race)
	cl, _ := c.Class(plan.Class)
	bg, _ := c.Background(plan.Back)
	var left []string
	face := faceLines(content.Look{Race: plan.Race, Class: plan.Class}, st.base)
	add := func(render func(...string) string, s string, n int) {
		for _, l := range wrap(s, n) {
			left = append(left, render(l))
		}
	}
	if lw >= SpriteCols+22 && (wide || room >= 24) {
		add(st.gold.Render, plan.Name, lw-SpriteCols-2)
		add(st.text.Render, ra.Name.S()+" · "+cl.Name.S(), lw-SpriteCols-2)
		add(st.text.Render, bg.Name.S(), lw-SpriteCols-2)
		add(st.muted.Render, i18n.T("Welt: ")+plan.Seed.Text(o.English), lw-SpriteCols-2)
		left = joinH(face, left, 2)
	} else {
		add(st.gold.Render, plan.Name, lw)
		add(st.text.Render, fmt.Sprintf(i18n.T("%s · %s · %s"), ra.Name.S(), cl.Name.S(), bg.Name.S()), lw)
		add(st.muted.Render, i18n.T("Welt: ")+plan.Seed.Text(o.English), lw)
	}
	if d.Err != "" {
		add(st.danger.Render, d.Err, lw)
	}
	left = append(left, "")
	add(st.text.Render, fmt.Sprintf(i18n.T("Alle spielen heute denselben Helden in derselben Welt. %d Tage Weltzeit, ein Versuch, ein Leben."), game.DailyDays), lw)
	left = append(left, "")
	add(st.muted.Render, i18n.T("Punkte: Stufe 100 · Gegner 10 · Herr 400 · Auftrag 80 · Ort 25 · Rätselpforte 60 · je 5 Salz 1. Wer bis zum Ende lebt, bekommt ein Viertel dazu."), lw)
	left = append(left, "")
	add(st.muted.Render, i18n.T("Deine eigene Welt bleibt unberührt. Funde und Bestiarium nimmst du mit."), lw)

	rw := lw
	if wide {
		rw = iw - lw - 4
	}
	ranks := game.DailyRanks(d.Halls, d.Date())
	right := []string{st.accent.Render(ansi.Truncate(i18n.T("Bestenliste vom ")+dayName(d.Date()), rw, "…"))}
	for i, r := range ranks {
		who := r.Player
		style := st.text
		if who == "" {
			who, style = i18n.T("du"), st.gold
		}
		medal := fmt.Sprintf("%2d.", i+1)
		end := i18n.T("überlebt")
		if r.End != game.EndDaily {
			end = fmt.Sprintf(i18n.T("† Tag %d"), r.Day)
			if r.End == game.EndRetire {
				end = i18n.T("aufgegeben")
			}
		}
		right = append(right, style.Render(ansi.Truncate(fmt.Sprintf("%s %s %5d  %s", medal, padCell(who, max(4, rw-26)), r.Score, end), rw, "…")))
	}
	if len(ranks) == 0 {
		s := i18n.T("An diesem Tag hat niemand gespielt.")
		if d.Back == 0 {
			s = i18n.T("Heute hat noch niemand gespielt.")
		}
		for _, l := range wrap(s, rw) {
			right = append(right, st.muted.Render(l))
		}
		if wide && !done {
			if p := sceneTop("t/zufall", rw, room-len(right)-10, st); p != nil {
				right = append(append(right, ""), p...)
				right = append(right, "")
				for _, l := range wrap(i18n.T("Der erste Lauf des Tages setzt die Marke. In der Runde siehst du hier auch die Punkte der anderen."), rw) {
					right = append(right, st.text.Render(l))
				}
			}
		}
	}
	if done {
		right = append(right, "", st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Dein Lauf: Stufe %d, %s"), mine.Level, orDash(mine.Place)), rw, "…")))
	}
	// eigene letzte Tage als Balken
	var best, days int
	last := make([]int, 7)
	for i := range last {
		e := Daily{Today: d.Today, Back: i, Halls: d.Halls}
		if r, ok := e.Mine(); ok {
			last[i] = r.Score
			best = max(best, r.Score)
			days++
		}
	}
	if days > 0 {
		right = append(right, "", st.accent.Render(ansi.Truncate(i18n.T("Deine letzte Woche"), rw, "…")))
		for i, v := range last {
			t, _ := time.Parse(time.DateOnly, d.Today)
			lbl := t.AddDate(0, 0, -i).Format("02.01. ")
			if i18n.English() {
				lbl = t.AddDate(0, 0, -i).Format("Jan 02 ")
			}
			if v == 0 {
				right = append(right, st.muted.Render(lbl+"·"))
				continue
			}
			bw := max(4, min(rw, 40)-lipgloss.Width(lbl)-6)
			right = append(right, st.muted.Render(lbl)+st.gold.Render(strings.Repeat("█", max(1, v*bw/best)))+st.text.Render(fmt.Sprintf(" %d", v)))
		}
	}
	var lines []string
	if wide {
		lines = joinH(steady(left, nil, room), right, 4)
	} else {
		lines = append(append(right, ""), left...)
	}
	return fit(place(frame(steady(lines, foot, h-2), iw, i18n.T("Tageslauf · Deimelis"), st, o), w, full), w, full)
}
