package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Aufräumen mit Vorschau (X): zeigt genau, welche gestoppten Container,
// Images, Volumes, Netze und wie viel Build-Cache weg würden, und fügt dann
// einen Befehl ein, der nur diese Dinge entfernt (⏎ im Terminal führt ihn
// aus). „Alles“ entspricht docker system prune -a (ohne Volumes).

type dkPrune struct {
	busy bool
	err  string
	plan containers.PrunePlan
	kind containers.PruneKind
	top  int
	seq  int
}

type dkPruneMsg struct {
	seq  int
	plan containers.PrunePlan
	err  error
}

var dkPruneKinds = []containers.PruneKind{containers.PruneContainers, containers.PruneDangling, containers.PruneImages,
	containers.PruneVolumes, containers.PruneNetworks, containers.PruneBuild, containers.PruneAll}

func dkPruneLabel(k containers.PruneKind) string {
	switch k {
	case containers.PruneContainers:
		return i18n.T("Gestoppte Container")
	case containers.PruneDangling:
		return i18n.T("Images ohne Namen")
	case containers.PruneImages:
		return i18n.T("Ungenutzte Images")
	case containers.PruneVolumes:
		return i18n.T("Ungenutzte Volumes (Daten gehen verloren)")
	case containers.PruneNetworks:
		return i18n.T("Ungenutzte Netze")
	case containers.PruneBuild:
		return i18n.T("Build-Cache")
	}
	return i18n.T("Alles wie system prune -a (ohne Volumes)")
}

func (a *App) dkOpenPrune(s *session) tea.Cmd {
	d := &a.dk
	rt, sudo := a.dkRuntime()
	if rt == "" {
		a.flash(i18n.T("Aufräumen gibt es für Docker und Podman"))
		return nil
	}
	seq, cl, run := d.seq, s.client, dkRun
	d.prune = &dkPrune{busy: true, seq: seq, kind: containers.PruneContainers}
	d.mode = dmPrune
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		out, err := run(cl, ctx, containers.PruneScript(rt, sudo))
		p := containers.ParsePrune(out, rt, sudo)
		if err != nil && !p.Done {
			return dkPruneMsg{seq: seq, err: err}
		}
		return dkPruneMsg{seq: seq, plan: p}
	}
}

func (a *App) dkPruneMsg(m dkPruneMsg) tea.Cmd {
	p := a.dk.prune
	if p == nil || m.seq != p.seq {
		return nil
	}
	p.busy = false
	if m.err != nil {
		p.err = m.err.Error()
		return nil
	}
	p.plan = m.plan
	return nil
}

func (a *App) dkPruneKeys() [][2]string {
	return [][2]string{{"1…7", i18n.T("was")}, {"↑↓", i18n.T("wählen")}, {"⏎", i18n.T("Befehl einfügen")}, {"Esc", i18n.T("zurück")}}
}

func (a *App) dkPruneCount(k containers.PruneKind) string {
	p := a.dk.prune.plan
	if k == containers.PruneBuild {
		if p.BuildCache == "" {
			return "–"
		}
		return p.BuildCache
	}
	n := len(p.Items(k))
	if k == containers.PruneAll && p.BuildCache != "" {
		return fmt.Sprintf("%d + %s", n, p.BuildCache)
	}
	return fmt.Sprint(n)
}

func (a *App) viewDkPrune() string {
	st := a.s
	d := &a.dk
	p := d.prune
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	b.WriteString(st.Accent.Render(i18n.T("Aufräumen · ")+d.host) + "\n")
	switch {
	case p.busy:
		b.WriteString(st.AI.Render(spinGlyph(time.Now()) + " " + i18n.T("Sehe nach, was ungenutzt ist (nur lesend) …")))
		return b.String()
	case p.err != "":
		b.WriteString(st.Danger.Render("× " + p.err))
		return b.String()
	}
	b.WriteString(keyText(st.Muted, trunc(i18n.T("Nur Vorschau. ⏎ fügt einen Befehl ein, der genau diese Dinge entfernt; erst ⏎ im Terminal führt ihn aus."), w)) + "\n")
	for _, e := range p.plan.Errors {
		b.WriteString(st.Warn.Render(trunc("▲ "+e, w)) + "\n")
	}
	b.WriteString("\n")
	for i, k := range dkPruneKinds {
		k := k
		line := fmt.Sprintf(" %d  %s", i+1, padRight(dkPruneLabel(k), 44)) + fmt.Sprintf("%10s", a.dkPruneCount(k))
		if k == p.kind {
			line = st.Selected.Render(padRight(line, min(w, 60)))
		} else if k == containers.PruneVolumes {
			line = st.Warn.Render(line)
		} else {
			line = st.Text.Render(line)
		}
		b.WriteString(a.z.Click(line, func(tea.Mouse, bool) tea.Cmd { p.kind, p.top = k, 0; return nil }) + "\n")
	}
	if r := p.plan.Reclaimable; len(r) > 0 {
		var parts []string
		for _, t := range []string{"Images", "Containers", "Local Volumes", "Build Cache"} {
			if v, ok := r[t]; ok {
				parts = append(parts, t+" "+v)
			}
		}
		b.WriteString(st.Muted.Render(trunc(i18n.T("Freigebbar laut system df: ")+strings.Join(parts, " · "), w)) + "\n")
	}
	b.WriteString("\n")
	items := p.plan.Items(p.kind)
	cmd := p.plan.Command(p.kind)
	if cmd == "" {
		b.WriteString(st.OK.Render(i18n.T("✓ Nichts zu entfernen.")))
		return b.String()
	}
	if p.kind == containers.PruneBuild {
		b.WriteString(st.Text.Render(fmt.Sprintf(i18n.T("Build-Cache: %s"), p.plan.BuildCache)) + "\n")
	}
	used := strings.Count(b.String(), "\n")
	room := max(2, h-used-3)
	p.top = clamp(p.top, 0, max(0, len(items)-room))
	for _, it := range items[p.top:min(len(items), p.top+room)] {
		name := it.Name
		style := st.Text
		if p.kind == containers.PruneVolumes && it.Named {
			style = st.Warn
			name += i18n.T(" (benannt)")
		}
		b.WriteString(ansi.Truncate("  "+style.Render(padRight(trunc(name, 40), 40))+"  "+st.Muted.Render(it.Info), w, "…") + "\n")
	}
	if rest := len(items) - (p.top + room); rest > 0 {
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("  … %d weitere (↓)"), rest)) + "\n")
	}
	b.WriteString("\n" + keyText(st.Muted, i18n.T("⏎ fügt ein: ")) + st.AI.Render(trunc(cmd, w-14)))
	return b.String()
}

func (a *App) updateDkPrune(msg tea.Msg) tea.Cmd {
	d := &a.dk
	p := d.prune
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			p.top -= 3
		} else if mw.Button == tea.MouseWheelDown {
			p.top += 3
		}
		p.top = max(0, p.top)
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	key := k.String()
	switch yesNo(k) { // j/y wie ⏎ (fügt nur ein), n wie Esc
	case 1:
		key = "enter"
	case -1:
		key = "esc"
	}
	switch key {
	case "esc", "q":
		d.prune, d.mode = nil, dmList
		return nil
	case "up":
		if p.kind > 0 {
			p.kind--
			p.top = 0
		}
	case "down":
		if int(p.kind) < len(dkPruneKinds)-1 {
			p.kind++
			p.top = 0
		}
	case "pgdown":
		p.top += 10
	case "pgup":
		p.top = max(0, p.top-10)
	case "enter":
		if p.busy {
			return nil
		}
		cmd := p.plan.Command(p.kind)
		if cmd == "" {
			a.flash(i18n.T("Nichts zu entfernen"))
			return nil
		}
		s := a.byID(d.sid)
		if s == nil {
			return nil
		}
		d.prune = nil
		a.leaveDocker()
		return a.insertCommand(s, cmd)
	default:
		if len(key) == 1 && key[0] >= '1' && key[0] <= byte('0'+len(dkPruneKinds)) {
			p.kind, p.top = dkPruneKinds[key[0]-'1'], 0
		}
	}
	return nil
}
