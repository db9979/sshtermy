package ui

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Compose-Datei bearbeiten (e in der Container-Zentrale)
//
// Die Datei öffnet sich im eigenen Editor dieses Rechners (wie F5 e). Beim
// Speichern geht sie nicht sofort zurück: sshTermy prüft sie erst mit
// „docker compose config“ auf dem Server (neuer Inhalt über stdin, die
// Datei bleibt unberührt), zeigt, welche Images sich ändern, und den Diff.
// Erst j schreibt sie auf den Server; u schreibt und fügt das Aktualisieren
// (pull + up -d) ein.

type dkComposeHook struct {
	proj containers.Project
	file string
	orig []byte
}

type dkReview struct {
	sid     int
	local   string
	file    string
	proj    containers.Project
	data    []byte
	sum     [32]byte
	valid   bool
	msg     string
	changes []containers.ImageChange
	diff    []string
	top     int
}

type dkCheckMsg struct {
	sid   int
	local string
	data  []byte
	sum   [32]byte
	out   string
	err   error
}

// dkRunInput: Skript mit Daten auf stdin (in Tests austauschbar).
var dkRunInput = func(cl *sshx.Client, ctx context.Context, cmd string, in []byte) (string, error) {
	if cl == nil {
		return "", errors.New(i18n.T("Keine Verbindung"))
	}
	r, err := cl.ExecInput(ctx, cmd, in)
	return string(r.Output), err
}

func (a *App) dkEditCompose(s *session, p containers.Project) tea.Cmd {
	if !p.CanBuild() {
		a.flash(i18n.T("Die Compose-Datei des Projekts ist nicht bekannt (Labels fehlen)"))
		return nil
	}
	if s.client == nil {
		return nil
	}
	if len(p.Files) == 1 {
		return a.editRemote(s, p.Files[0], &dkComposeHook{proj: p, file: p.Files[0]})
	}
	var items []pickItem
	for _, f := range p.Files {
		items = append(items, pickItem{value: f, label: path.Base(f), detail: path.Dir(f)})
	}
	pk := newPicker(fmt.Sprintf(i18n.T("Compose-Datei von %s"), p.Name), i18n.T("Datei"), items, "", func(it pickItem) tea.Cmd {
		return a.editRemote(s, it.value, &dkComposeHook{proj: p, file: it.value})
	})
	return a.openPicker(pk)
}

// dkComposeCheck: gespeicherten Inhalt prüfen (statt ihn hochzuladen).
func (a *App) dkComposeCheck(s *session, e *remoteEdit, data []byte, sum [32]byte) tea.Cmd {
	sid, local, script, cl, runIn := s.id, e.local, e.compose.proj.ConfigCheck(e.compose.file), s.client, dkRunInput
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		out, err := runIn(cl, ctx, script, data)
		return dkCheckMsg{sid: sid, local: local, data: data, sum: sum, out: out, err: err}
	}
}

func (a *App) dkCheckMsg(m dkCheckMsg) tea.Cmd {
	var e *remoteEdit
	for _, x := range a.edits {
		if x.local == m.local {
			e = x
		}
	}
	s := a.byID(m.sid)
	if e == nil || s == nil || e.compose == nil {
		return nil
	}
	e.busy = false
	rv := &dkReview{sid: m.sid, local: m.local, file: e.remote, proj: e.compose.proj, data: m.data, sum: m.sum}
	out := strings.TrimSpace(m.out)
	switch {
	case strings.HasSuffix(out, "@ok"):
		rv.valid = true
		rv.msg = strings.TrimSpace(strings.TrimSuffix(out, "@ok")) // Warnungen von compose
	case out != "":
		rv.msg = out
	case m.err != nil:
		rv.msg = m.err.Error()
	default:
		rv.msg = i18n.T("docker compose config hat nichts gemeldet")
	}
	rv.changes = containers.ImageChanges(string(e.compose.orig), string(m.data))
	rv.diff = a.diffLines(e.compose.orig, m.data)
	var cmd tea.Cmd
	if a.scr != scrDocker || a.dk.sid != s.id {
		cmd = a.openContainers(s)
	}
	a.dk.review, a.dk.mode = rv, dmReview
	return cmd
}

func (a *App) dkReviewKeys() [][2]string {
	rv := a.dk.review
	if rv != nil && rv.valid {
		return [][2]string{{"j", i18n.T("speichern")}, {"u", i18n.T("speichern + aktualisieren")}, {"e", i18n.T("weiter bearbeiten")}, {"↑↓", i18n.T("blättern")}, {"Esc", i18n.T("verwerfen")}}
	}
	return [][2]string{{"e", i18n.T("weiter bearbeiten")}, {"↑↓", i18n.T("blättern")}, {"Esc", i18n.T("verwerfen")}}
}

func (a *App) viewDkReview() string {
	st := a.s
	rv := a.dk.review
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	b.WriteString(st.Accent.Render(i18n.T("Compose-Datei prüfen · ")+rv.proj.Name) + st.Muted.Render(" · "+rv.file) + "\n")
	if rv.valid {
		b.WriteString(st.OK.Render(i18n.T("✓ gültig (docker compose config)")) + "\n")
	} else {
		b.WriteString(st.Danger.Render(i18n.T("× ungültig, wird so nicht gespeichert")) + "\n")
	}
	var lines []string
	if rv.msg != "" {
		for _, l := range strings.Split(rv.msg, "\n") {
			style := st.Warn
			if !rv.valid {
				style = st.Danger
			}
			lines = append(lines, style.Render(trunc(l, w)))
		}
		lines = append(lines, "")
	}
	if len(rv.changes) > 0 {
		lines = append(lines, st.Accent.Render(i18n.T("Images")))
		for _, c := range rv.changes {
			from, to := orDefault(c.From, i18n.T("(neu)")), orDefault(c.To, i18n.T("(entfernt)"))
			lines = append(lines, "  "+st.Text.Render(padRight(c.Service, 16))+" "+st.Muted.Render(from)+st.Muted.Render(" → ")+st.AI.Render(to))
		}
		lines = append(lines, "")
	}
	lines = append(lines, st.Accent.Render(i18n.T("Änderungen")))
	for _, l := range rv.diff {
		lines = append(lines, ansi.Truncate(l, w, "…"))
	}
	room := max(3, h-2)
	rv.top = clamp(rv.top, 0, max(0, len(lines)-room))
	b.WriteString(strings.Join(lines[rv.top:min(len(lines), rv.top+room)], "\n"))
	return b.String()
}

func (a *App) updateDkReview(msg tea.Msg) tea.Cmd {
	d := &a.dk
	rv := d.review
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			rv.top = max(0, rv.top-3)
		} else if mw.Button == tea.MouseWheelDown {
			rv.top += 3
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	s := a.byID(rv.sid)
	switch k.String() {
	case "esc", "q", "n":
		d.review, d.mode = nil, dmList
		a.flash(i18n.T("Nicht gespeichert · die Änderungen bleiben im Editor"))
	case "up":
		rv.top = max(0, rv.top-1)
	case "down":
		rv.top++
	case "pgup":
		rv.top = max(0, rv.top-(a.h-8))
	case "pgdown":
		rv.top += a.h - 8
	case "e":
		return a.launchEditor(rv.local)
	case "j", "y", "u":
		if !rv.valid || s == nil {
			return nil
		}
		save := a.dkSaveCompose(s, rv)
		d.review, d.mode = nil, dmList
		if k.String() != "u" {
			return save
		}
		cmd := rv.proj.UpdateCmd()
		a.leaveDocker()
		return tea.Batch(save, a.insertCommand(s, cmd))
	}
	return nil
}

// dkSaveCompose: geprüften Inhalt zurückschreiben (wie editTick).
func (a *App) dkSaveCompose(s *session, rv *dkReview) tea.Cmd {
	for _, e := range a.edits {
		if e.local != rv.local {
			continue
		}
		e.busy = true
		if e.sudo && s.sudo != nil && s.sudoFor == s.client && s.editFSFor() != nil {
			return a.editSudoSave(s, e, rv.data, rv.sum)
		}
		fs, c, sid, remote, local, data, sum := s.editFSFor(), s.client, s.id, e.remote, e.local, rv.data, rv.sum
		return func() tea.Msg {
			var opened *sshx.RemoteFS
			if fs == nil {
				r, err := c.OpenSFTP()
				if err != nil {
					return editSavedMsg{sid: sid, local: local, sum: sum, err: err}
				}
				fs, opened = r, r
			}
			return editSavedMsg{sid, opened, local, sum, uploadEdited(fs, remote, data)}
		}
	}
	a.flashErr(i18n.T("Die Bearbeitung ist nicht mehr offen"))
	return nil
}
