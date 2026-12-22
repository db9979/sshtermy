package ui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Details eines Containers (d): docker inspect in Abschnitten. Werte von
// Variablen, deren Name nach Passwort, Token oder Schlüssel klingt, und
// Passwörter in URLs sind verdeckt; s zeigt sie. Nichts davon geht an die KI.

type dkDetail struct {
	c      containers.Container
	det    containers.Details
	err    string
	busy   bool
	reveal bool
	top    int
	seq    int
}

type dkDetailMsg struct {
	seq int
	det containers.Details
	err error
}

func (a *App) dkOpenDetail(s *session, c containers.Container) tea.Cmd {
	d := &a.dk
	if c.Runtime == "k8s" {
		a.flash(i18n.T("Details gibt es für Docker- und Podman-Container"))
		return nil
	}
	seq, cl, run := d.seq, s.client, dkRun
	d.det = &dkDetail{c: c, busy: true, seq: seq}
	d.mode = dmDetail
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		out, err := run(cl, ctx, c.InspectCmd())
		if err != nil && strings.TrimSpace(out) == "" {
			return dkDetailMsg{seq: seq, err: err}
		}
		det, perr := containers.ParseInspect(out, time.Now())
		return dkDetailMsg{seq: seq, det: det, err: perr}
	}
}

func (a *App) dkDetailKeys() [][2]string {
	rev := i18n.T("Geheimnisse zeigen")
	if a.dk.det != nil && a.dk.det.reveal {
		rev = i18n.T("Geheimnisse verdecken")
	}
	return [][2]string{{"↑↓", i18n.T("blättern")}, {"s", rev}, {"l", i18n.T("Logs")}, {"c", i18n.T("kopieren")}, {"Esc", i18n.T("zurück")}}
}

// dkDetailLines: alle Zeilen der Ansicht (ohne Farben für c).
func (a *App) dkDetailLines(w int, color bool) []string {
	st := a.s
	dt := a.dk.det
	var out []string
	keyW := 18
	for _, sec := range dt.det.Sections {
		for _, r := range sec.Rows {
			keyW = max(keyW, min(34, len([]rune(i18n.T(r[0])))))
		}
	}
	for _, sec := range dt.det.Sections {
		title := i18n.T(sec.Title)
		if color {
			out = append(out, "", st.Accent.Render(title))
		} else {
			out = append(out, "", "## "+title)
		}
		for i, r := range sec.Rows {
			v := r[1]
			secret := i < len(sec.Secret) && sec.Secret[i]
			if secret && !dt.reveal {
				v = containers.Mask(v)
			}
			k := r[0]
			if sec.Title != "Umgebung" && sec.Title != "Labels" && sec.Title != "Netze" && sec.Title != "Ports" && sec.Title != "Mounts" {
				k = i18n.T(k)
			}
			if !color {
				out = append(out, padRight(k, keyW)+"  "+v)
				continue
			}
			vs := st.Text
			if secret {
				vs = st.Warn
			}
			if sec.Title == "Health" && strings.Contains(v, "unhealthy") || (sec.Title == "Zustand" && (k == i18n.T("Fehler") || k == i18n.T("Speicher"))) {
				vs = st.Danger
			}
			out = append(out, ansi.Truncate(st.Muted.Render(padRight(trunc(k, keyW), keyW))+"  "+vs.Render(v), w, "…"))
		}
	}
	return out
}

func (a *App) viewDkDetail() string {
	st := a.s
	dt := a.dk.det
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	b.WriteString(st.Accent.Render(i18n.T("Details · ")+dt.c.Name) + st.Muted.Render(" · "+dt.c.Image) + "\n")
	switch {
	case dt.busy:
		b.WriteString(st.AI.Render(spinGlyph(time.Now()) + " " + i18n.T("Lese docker inspect …")))
		return b.String()
	case dt.err != "":
		b.WriteString(st.Danger.Render("× " + dt.err))
		return b.String()
	}
	note := i18n.T("Verdeckt: Werte, deren Name nach Passwort, Token oder Schlüssel klingt · s zeigt sie")
	if dt.reveal {
		note = i18n.T("Geheimnisse sichtbar · s verdeckt sie wieder")
	}
	b.WriteString(keyText(st.Muted, trunc(note, w)))
	lines := a.dkDetailLines(w, true)
	room := max(3, h-2)
	dt.top = clamp(dt.top, 0, max(0, len(lines)-room))
	for _, l := range lines[dt.top:min(len(lines), dt.top+room)] {
		b.WriteString("\n" + l)
	}
	return b.String()
}

func (a *App) updateDkDetail(msg tea.Msg) tea.Cmd {
	d := &a.dk
	dt := d.det
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			dt.top -= 3
		} else if mw.Button == tea.MouseWheelDown {
			dt.top += 3
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch k.String() {
	case "esc", "q", "left":
		d.det, d.mode = nil, dmList
	case "up":
		dt.top--
	case "down":
		dt.top++
	case "pgup":
		dt.top -= a.h - 8
	case "pgdown":
		dt.top += a.h - 8
	case "home":
		dt.top = 0
	case "s":
		dt.reveal = !dt.reveal
	case "l":
		if s := a.byID(d.sid); s != nil {
			for i, c := range d.res.List {
				if c.Key() == dt.c.Key() {
					d.det = nil
					return a.dkOpenLogs(s, dkRow{proj: -1, ctr: i})
				}
			}
		}
	case "c":
		if dt.busy || dt.err != "" {
			return nil
		}
		text := "# " + dt.c.Name + "\n" + strings.Join(a.dkDetailLines(1000, false), "\n") + "\n"
		a.flash(i18n.T("Details als Text kopiert"))
		return tea.SetClipboard(text)
	}
	if dt.top < 0 {
		dt.top = 0
	}
	return nil
}

func (a *App) dkDetailMsg(m dkDetailMsg) tea.Cmd {
	dt := a.dk.det
	if dt == nil || m.seq != dt.seq {
		return nil
	}
	dt.busy = false
	if m.err != nil {
		dt.err = m.err.Error()
		return nil
	}
	dt.det = m.det
	return nil
}
