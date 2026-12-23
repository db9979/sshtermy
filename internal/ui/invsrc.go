package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/audit"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/liveinv"
	"github.com/db9979/sshtermy/internal/pwsource"
	"github.com/db9979/sshtermy/internal/store"
)

// Inventar-Quellen (Import › l): Server direkt aus Proxmox, NetBox,
// Hetzner Cloud oder AWS übernehmen und aktuell halten. Eine Quelle bleibt
// eingerichtet (sources.enc, nur dieser Rechner); jeder Abruf zeigt, was
// neu, geändert oder verschwunden ist, ⏎ übernimmt die Auswahl.
// Automatik je Quelle: beim Start und dann alle 6 Stunden prüfen und
// melden, oder neue gleich anlegen und geänderte Adressen nachziehen.
// Gelöscht wird nie ohne Rückfrage.

const (
	isrcListMode = iota
	isrcReviewMode
)

type isrcItem struct {
	ch liveinv.Change
	on bool
}

type isrcState struct {
	mode   int
	sel    int
	busy   map[string]bool
	err    string
	delArm string             // d einmal gedrückt: diese Quelle löschen?
	cert   *liveinv.CertError // Zertifikat bestätigen (t)
	certID string

	// Abgleich
	src   liveinv.Source
	res   liveinv.Result
	items []isrcItem
	same  int
	rsel  int

	editID string // Formular: bearbeitete Quelle ("" = neu)
	back   screen // Esc in der Liste: zurück zum Import oder Manager
}

type isrcMsg struct {
	id   string
	res  liveinv.Result
	err  error
	auto bool
}

type isrcAutoMsg struct{}

// isrcList: alle Quellen, nach Name.
func (a *App) isrcList() []liveinv.Source {
	var out []liveinv.Source
	for _, raw := range a.st.LiveSources() {
		var s liveinv.Source
		if json.Unmarshal(raw, &s) == nil && s.ID != "" {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (a *App) isrcGet(id string) (liveinv.Source, bool) {
	for _, s := range a.isrcList() {
		if s.ID == id {
			return s, true
		}
	}
	return liveinv.Source{}, false
}

func (a *App) isrcSave(s liveinv.Source) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return a.st.SetLiveSource(s.ID, raw)
}

func isrcTitle(s liveinv.Source) string {
	if s.Name != "" && s.Name != s.Kind.Label() {
		return s.Kind.Label() + " „" + s.Name + "“"
	}
	return s.Kind.Label()
}

func (a *App) openIsrc() tea.Cmd {
	if a.scr != scrIsrc && a.scr != scrIsrcForm {
		a.isrc.back = scrManager
		if a.scr == scrImport {
			a.isrc.back = scrImport
		}
	}
	if a.isrc.busy == nil {
		a.isrc.busy = map[string]bool{}
	}
	a.isrc.mode, a.isrc.err, a.isrc.cert, a.isrc.delArm = isrcListMode, "", nil, ""
	a.isrc.sel = min(a.isrc.sel, max(0, len(a.isrcList())-1))
	a.scr = scrIsrc
	return nil
}

// isrcFetch holt eine Quelle im Hintergrund (Passwortmanager zuerst).
func (a *App) isrcFetch(s liveinv.Source, auto bool) tea.Cmd {
	if a.isrc.busy == nil {
		a.isrc.busy = map[string]bool{}
	}
	if a.isrc.busy[s.ID] {
		return nil
	}
	a.isrc.busy[s.ID] = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		sec := s.Secret
		if pwsource.Label(sec) != "" {
			v, err := pwsource.Get(ctx, sec, pwsource.Password, nil)
			if err != nil {
				return isrcMsg{id: s.ID, err: err, auto: auto}
			}
			sec = v
		}
		r, err := liveinv.Fetch(ctx, s, sec)
		return isrcMsg{id: s.ID, res: r, err: err, auto: auto}
	}
}

// isrcAutoStart: nach dem Entsperren und dann alle 6 Stunden.
func (a *App) isrcAutoStart() tea.Cmd {
	var cmds []tea.Cmd
	for _, s := range a.isrcList() {
		if s.Auto != liveinv.AutoOff {
			cmds = append(cmds, a.isrcFetch(s, true))
		}
	}
	cmds = append(cmds, tea.Tick(liveinv.AutoEvery, func(time.Time) tea.Msg { return isrcAutoMsg{} }))
	return tea.Batch(cmds...)
}

func (a *App) onIsrc(m isrcMsg) tea.Cmd {
	delete(a.isrc.busy, m.id)
	s, ok := a.isrcGet(m.id)
	if !ok {
		return nil // inzwischen gelöscht
	}
	s.Last = time.Now()
	if m.err != nil {
		s.LastErr = humanErr(m.err)
		_ = a.isrcSave(s)
		var ce *liveinv.CertError
		switch {
		case m.auto:
			a.pushToastOpen(toastWarn, isrcTitle(s)+": "+s.LastErr, a.openIsrc)
		case errors.As(m.err, &ce) && a.scr == scrIsrc:
			a.isrc.cert, a.isrc.certID = ce, s.ID
		default:
			a.isrc.err = isrcTitle(s) + ": " + s.LastErr
		}
		return nil
	}
	s.LastErr, s.LastCount = "", len(m.res.Items)+len(m.res.NoAddr)
	plan := liveinv.Plan(&s, m.res, a.st.Connections())
	if !m.auto {
		_ = a.isrcSave(s)
		a.openIsrcReview(s, m.res, plan)
		return nil
	}
	// Automatik: Verknüpfungen mit schon vorhandenen merken
	for _, c := range plan {
		if c.Op == liveinv.OpSame {
			s.Link(c.Item, c.Conn.ID)
		}
	}
	add, upd, gone := liveinv.Counts(plan)
	if s.Auto == liveinv.AutoApply {
		var sel []isrcItem
		for _, c := range plan {
			if (c.Op == liveinv.OpAdd && !c.Ignored) || c.Op == liveinv.OpUpdate {
				sel = append(sel, isrcItem{ch: c, on: true})
			}
		}
		if len(sel) > 0 {
			na, nu, _, err := a.isrcCommit(&s, sel)
			if err != nil {
				s.LastErr = humanErr(err)
				a.pushToastOpen(toastWarn, isrcTitle(s)+": "+s.LastErr, a.openIsrc)
			} else if na+nu > 0 {
				a.pushToast(toastOK, isrcTitle(s)+": "+isrcSummary(na, nu, 0))
			}
		}
		add, upd = 0, 0 // schon übernommen
	} else {
		for _, c := range plan {
			if c.Op == liveinv.OpAdd && c.Ignored {
				add-- // abgewählte zählen nicht als Neuigkeit
			}
		}
	}
	s.Forget(m.res, a.st.Connections())
	_ = a.isrcSave(s)
	if add+upd+gone > 0 {
		res, id := m.res, s.ID
		a.pushToastOpen(toastInfo, isrcTitle(s)+": "+isrcSummary(add, upd, gone)+i18n.T(" · klicken zum Abgleichen"), func() tea.Cmd {
			cur, ok := a.isrcGet(id)
			if !ok {
				return nil
			}
			if a.scr != scrIsrc {
				a.isrc.back = scrManager
			}
			a.openIsrcReview(cur, res, liveinv.Plan(&cur, res, a.st.Connections()))
			return nil
		})
	}
	return nil
}

func isrcSummary(add, upd, gone int) string {
	var p []string
	if add > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d neu"), add))
	}
	if upd > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d geändert"), upd))
	}
	if gone > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d nicht mehr da"), gone))
	}
	if len(p) == 0 {
		return i18n.T("alles aktuell")
	}
	return strings.Join(p, " · ")
}

func (a *App) openIsrcReview(s liveinv.Source, r liveinv.Result, plan []liveinv.Change) {
	l := &a.isrc
	if l.busy == nil {
		l.busy = map[string]bool{}
	}
	l.mode, l.src, l.res, l.rsel, l.err, l.same = isrcReviewMode, s, r, 0, "", 0
	l.items = nil
	for _, c := range plan {
		if c.Op == liveinv.OpSame {
			l.same++
			// verknüpfen, was es schon gab, auch wenn nichts übernommen wird
			l.src.Link(c.Item, c.Conn.ID)
			continue
		}
		on := (c.Op == liveinv.OpAdd && !c.Ignored) || c.Op == liveinv.OpUpdate
		l.items = append(l.items, isrcItem{ch: c, on: on})
	}
	a.scr = scrIsrc
}

// isrcCommit legt an, ändert und löscht nach Auswahl und pflegt die
// Verknüpfungen in s. Abgewählte neue Server merkt sich s als abgewählt.
func (a *App) isrcCommit(s *liveinv.Source, items []isrcItem) (added, updated, deleted int, err error) {
	var adds []domain.Connection
	var addItems []liveinv.Item
	var gone, goneKeys []string
	for _, it := range items {
		c := it.ch
		switch c.Op {
		case liveinv.OpAdd:
			if !it.on {
				s.Ignore(c.Item)
				continue
			}
			conn := c.Conn
			conn.ID = store.NewID()
			adds = append(adds, conn)
			addItems = append(addItems, c.Item)
		case liveinv.OpUpdate:
			if it.on {
				if _, err := a.st.UpsertConnection(c.Conn); err != nil {
					return added, updated, 0, errors.New(c.Conn.Alias + ": " + humanErr(err))
				}
				updated++
			}
			s.Link(c.Item, c.Conn.ID) // abgelehnt: nicht noch einmal vorschlagen
		case liveinv.OpGone:
			if it.on && !a.connected(c.Conn.ID) {
				gone = append(gone, c.Conn.ID)
				goneKeys = append(goneKeys, c.Item.Key)
			}
		}
	}
	if len(adds) > 0 {
		out, err := a.st.AddConnections(adds)
		if err != nil {
			return 0, updated, 0, err
		}
		for i, c := range out {
			s.Link(addItems[i], c.ID)
		}
		added = len(out)
		a.expandTo(s.FolderName())
	}
	if len(gone) > 0 {
		a.bulkDelete(gone)
		for _, k := range goneKeys {
			s.Unlink(k)
		}
		deleted = len(gone)
	}
	if added+updated+deleted > 0 {
		a.auditAdd(audit.EvSettings, "", fmt.Sprintf("Inventar %s: %d neu, %d geändert, %d gelöscht", isrcTitle(*s), added, updated, deleted))
	}
	return added, updated, deleted, nil
}

// ---------------------------------------------------------------- Tasten

func (a *App) isrcKeys() [][2]string {
	l := &a.isrc
	if l.mode == isrcReviewMode {
		n := 0
		for _, it := range l.items {
			if it.on {
				n++
			}
		}
		return [][2]string{{"⏎", fmt.Sprintf(i18n.T("%d übernehmen"), n)}, {"Space", i18n.T("an/aus")}, {"a", i18n.T("alle/keine")}, {"Esc", i18n.T("zurück")}}
	}
	if l.cert != nil {
		return [][2]string{{"t", i18n.T("Zertifikat vertrauen")}, {"Esc", i18n.T("abbrechen")}}
	}
	if len(a.isrcList()) == 0 {
		return [][2]string{{"n", i18n.T("neue Quelle")}, {"Esc", i18n.T("zurück")}}
	}
	return [][2]string{{"⏎", i18n.T("abgleichen")}, {"n", i18n.T("neue Quelle")}, {"e", i18n.T("bearbeiten")}, {"d", i18n.T("löschen")}, {"Esc", i18n.T("zurück")}}
}

func (a *App) updateIsrc(msg tea.Msg) tea.Cmd {
	l := &a.isrc
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	key := k.String()
	if l.mode == isrcReviewMode {
		switch key {
		case "esc", "q":
			l.mode = isrcListMode
			_ = a.isrcSave(l.src) // Verknüpfungen mit Vorhandenen bleiben
		case "up", "k":
			l.rsel = max(0, l.rsel-1)
		case "down", "j":
			l.rsel = min(len(l.items)-1, l.rsel+1)
		case "space", " ", "x":
			if l.rsel < len(l.items) {
				l.items[l.rsel].on = !l.items[l.rsel].on
			}
		case "a":
			n := 0
			for _, it := range l.items {
				if it.on {
					n++
				}
			}
			for i := range l.items {
				l.items[i].on = n < len(l.items)
			}
		case "enter":
			s := l.src
			na, nu, nd, err := a.isrcCommit(&s, l.items)
			s.Forget(l.res, a.st.Connections())
			if serr := a.isrcSave(s); err == nil {
				err = serr
			}
			if err != nil {
				l.err = humanErr(err)
				return nil
			}
			l.mode = isrcListMode
			a.flashOK(isrcTitle(s) + ": " + isrcSummary(na, nu, nd))
		}
		return nil
	}
	srcs := a.isrcList()
	if l.cert != nil {
		switch key {
		case "t", "j", "y":
			if s, ok := a.isrcGet(l.certID); ok {
				s.Pin = l.cert.Fingerprint
				l.cert = nil
				if err := a.isrcSave(s); err != nil {
					l.err = humanErr(err)
					return nil
				}
				return a.isrcFetch(s, false)
			}
			l.cert = nil
		case "esc", "n", "q":
			l.cert = nil
		}
		return nil
	}
	if key != "d" && key != "delete" {
		l.delArm = ""
	}
	switch key {
	case "esc", "q":
		a.scr = l.back
	case "up", "k":
		l.sel = max(0, l.sel-1)
	case "down", "j":
		l.sel = min(len(srcs)-1, l.sel+1)
	case "n", "+":
		return a.openIsrcForm(nil)
	case "e":
		if l.sel < len(srcs) {
			s := srcs[l.sel]
			return a.openIsrcForm(&s)
		}
	case "d", "delete":
		if l.sel >= len(srcs) {
			return nil
		}
		s := srcs[l.sel]
		if l.delArm != s.ID {
			l.delArm = s.ID
			return nil
		}
		l.delArm = ""
		if err := a.st.SetLiveSource(s.ID, nil); err != nil {
			l.err = humanErr(err)
			return nil
		}
		l.sel = max(0, min(l.sel, len(srcs)-2))
		a.flash(fmt.Sprintf(i18n.T("%s entfernt, die Verbindungen bleiben"), isrcTitle(s)))
	case "enter", "r":
		if l.sel < len(srcs) {
			l.err = ""
			return a.isrcFetch(srcs[l.sel], false)
		}
	}
	return nil
}

// ---------------------------------------------------------------- Formular

var isrcAutoOpts = []string{"aus", "beim Start prüfen und melden", "beim Start neue übernehmen"}

func isrcAutoLabel(x liveinv.Auto) string {
	switch x {
	case liveinv.AutoCheck:
		return isrcAutoOpts[1]
	case liveinv.AutoApply:
		return isrcAutoOpts[2]
	}
	return isrcAutoOpts[0]
}

func (a *App) openIsrcForm(src *liveinv.Source) tea.Cmd {
	s := liveinv.Source{Kind: liveinv.Proxmox, Auto: liveinv.AutoCheck}
	title := i18n.T("Neue Inventar-Quelle")
	a.isrc.editID = ""
	if src != nil {
		s, title, a.isrc.editID = *src, i18n.T("Inventar-Quelle bearbeiten"), src.ID
	}
	var kinds []string
	for _, k := range liveinv.Kinds {
		kinds = append(kinds, k.Label())
	}
	f := &form{title: title}
	kind := func(f *form) liveinv.Kind { return liveinv.KindOf(f.sel("kind")) }
	not := func(ks ...liveinv.Kind) func(f *form) bool {
		return func(f *form) bool {
			for _, k := range ks {
				if kind(f) == k {
					return false
				}
			}
			return true
		}
	}
	f.choice("kind", i18n.T("Art"), kinds, s.Kind.Label(), i18n.T("←/→ wechselt"))
	f.text("name", i18n.T("Name"), s.Name, i18n.T("z. B. „Labor“ oder „Kunde A“"))
	f.text("url", i18n.T("Adresse"), s.URL, i18n.T("Proxmox: https://pve.firma.de:8006 · NetBox: https://netbox.firma.de")).hidden = not(liveinv.Proxmox, liveinv.NetBox)
	f.text("pvetoken", i18n.T("Token-ID"), s.TokenID, i18n.T("benutzer@pve!name · Rolle PVEAuditor reicht, Adressen der VMs brauchen VM.Monitor bzw. VM.GuestAgent.Audit")).hidden = not(liveinv.Proxmox)
	f.text("awskey", "Access Key ID", s.TokenID, i18n.T("leer = AWS_ACCESS_KEY_ID bzw. ~/.aws/credentials · Recht ec2:DescribeInstances")).hidden = not(liveinv.AWS)
	f.secret("secret", i18n.T("Token / Secret"), s.Secret, i18n.T("nur Leserechte nötig · auch Verweis auf Passwortmanager: op://…, bw:…, pass:… · bleibt verschlüsselt auf diesem Rechner"))
	f.text("regions", i18n.T("Regionen"), s.Regions, i18n.T("z. B. eu-central-1, us-east-1")).hidden = not(liveinv.AWS)
	f.text("profile", i18n.T("Profil"), s.Profile, i18n.T("Profil in ~/.aws/credentials, leer = AWS_PROFILE bzw. default")).hidden = not(liveinv.AWS)
	f.text("folder", i18n.T("Ordner"), s.Folder, i18n.T("leer = Name der Quelle · Unterordner je Knoten, Standort bzw. Region"))
	f.text("user", i18n.T("Benutzer"), s.User, i18n.T("leer = root (Proxmox, Hetzner), ec2-user/ubuntu (AWS), sonst dein Name · Windows: Administrator"))
	f.text("filter", i18n.T("Filter"), s.Filter, i18n.T("Wörter in Name, Tags, Rolle (-wort schließt aus) · NetBox: site=fra1 tag=prod geht an die API"))
	f.toggle("private", i18n.T("Private Adresse"), s.Private, i18n.T("private IP vor der öffentlichen (z. B. über VPN oder Jump-Host)")).hidden = not(liveinv.Hetzner, liveinv.AWS)
	f.toggle("stopped", i18n.T("Auch ausgeschaltete"), s.Stopped, i18n.T("auch gestoppte bzw. offline gemeldete Server übernehmen"))
	f.choice("auto", i18n.T("Automatisch"), isrcAutoOpts, isrcAutoLabel(s.Auto), i18n.T("danach alle 6 Stunden, solange sshTermy läuft · gelöscht wird nie ohne Rückfrage"))
	a.form, a.scr = f, scrIsrcForm
	return f.setFocus(0)
}

func (a *App) updateIsrcForm(msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		a.form = nil
		a.scr = scrIsrc
		return nil
	}
	submit, cmd := a.form.update(msg)
	if !submit {
		return cmd
	}
	f := a.form
	s := liveinv.Source{ID: a.isrc.editID}
	if old, ok := a.isrcGet(a.isrc.editID); ok {
		s = old
	}
	s.Kind = liveinv.KindOf(f.sel("kind"))
	s.Name = f.str("name")
	addr := f.str("url")
	if s.Kind == liveinv.Hetzner || s.Kind == liveinv.AWS {
		addr = ""
	}
	if addr != s.URL {
		s.Pin = "" // anderer Server: Zertifikat neu bestätigen
	}
	s.URL, s.Secret, s.Folder, s.User, s.Filter = addr, strings.TrimSpace(f.raw("secret")), f.str("folder"), f.str("user"), f.str("filter")
	s.Regions, s.Profile, s.TokenID = "", "", ""
	switch s.Kind {
	case liveinv.Proxmox:
		s.TokenID = f.str("pvetoken")
	case liveinv.AWS:
		s.TokenID, s.Regions, s.Profile = f.str("awskey"), f.str("regions"), f.str("profile")
	}
	s.Private = f.flag("private") && (s.Kind == liveinv.Hetzner || s.Kind == liveinv.AWS)
	s.Stopped = f.flag("stopped")
	switch f.sel("auto") {
	case isrcAutoOpts[1]:
		s.Auto = liveinv.AutoCheck
	case isrcAutoOpts[2]:
		s.Auto = liveinv.AutoApply
	default:
		s.Auto = liveinv.AutoOff
	}
	if s.Name == "" {
		s.Name = s.Kind.Label()
	}
	if err := s.Check(); err != nil {
		f.err = err.Error()
		return nil
	}
	if pwsource.Label(s.Secret) != "" {
		if err := pwsource.Valid(s.Secret); err != nil {
			f.err = err.Error()
			return nil
		}
	}
	if s.ID == "" {
		s.ID = store.NewID()
	}
	if err := a.isrcSave(s); err != nil {
		f.err = humanErr(err)
		return nil
	}
	a.form = nil
	a.openIsrc()
	for i, x := range a.isrcList() {
		if x.ID == s.ID {
			a.isrc.sel = i
		}
	}
	return a.isrcFetch(s, false) // gleich abrufen: zeigt, ob der Zugang stimmt
}

// ---------------------------------------------------------------- Ansicht

func (a *App) viewIsrc() string {
	if a.isrc.mode == isrcReviewMode {
		return a.viewIsrcReview()
	}
	s := a.s
	l := &a.isrc
	w := min(110, a.w-2)
	var b strings.Builder
	b.WriteString(s.screenHead(titleIconAs("↓", "import"), i18n.T("Server live aus Inventaren"), "Proxmox · NetBox · Hetzner · AWS") + "\n\n")
	srcs := a.isrcList()
	if len(srcs) == 0 {
		b.WriteString(keyText(s.Muted, wrapIndent(i18n.T("Noch keine Quelle. n = neue Quelle: Proxmox VE (VMs, Container, Knoten), NetBox (Geräte und VMs), Hetzner Cloud oder AWS EC2. sshTermy liest nur, legt die Server als Verbindungen an und hält sie auf Wunsch aktuell."), w-2, " ")) + "\n")
		return b.String()
	}
	for i, src := range srcs {
		stTxt, stStyle := i18n.T("noch nie abgerufen"), s.Muted
		switch {
		case l.busy[src.ID]:
			stTxt, stStyle = i18n.T("wird abgerufen …"), s.Accent
		case src.LastErr != "":
			stTxt, stStyle = "× "+trunc(src.LastErr, 60), s.Danger
		case !src.Last.IsZero():
			stTxt, stStyle = "✓ "+ago(src.Last)+" · "+fmt.Sprintf(i18n.T("%d Server"), src.LastCount), s.OK
		}
		where := src.URL
		if src.Kind == liveinv.AWS {
			where = src.Regions
		}
		auto := ""
		if src.Auto != liveinv.AutoOff {
			auto = " · " + i18n.T("automatisch")
		}
		head := fmt.Sprintf(" %-14s %-20s %-30s ", src.Kind.Label(), trunc(src.Name, 20), trunc(where, 30))
		line := s.Text.Render(head) + stStyle.Render(stTxt) + s.Muted.Render(auto)
		if i == l.sel {
			line = s.Selected.Width(w - 1).Render(trunc(head+stTxt+auto, w-2))
		}
		i := i
		line = a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			l.sel = i
			if double {
				return a.isrcFetch(srcs[i], false)
			}
			return nil
		})
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	if l.delArm != "" {
		b.WriteString(" " + s.Warn.Render(i18n.T("Noch einmal d: Quelle entfernen (die Verbindungen bleiben)")) + "\n")
	}
	if l.cert != nil {
		b.WriteString(" " + s.Warn.Render(fmt.Sprintf(i18n.T("Das Zertifikat von %s ist nicht vertrauenswürdig (meist selbst signiert)."), l.cert.Subject)) + "\n")
		b.WriteString(" " + s.Muted.Render("SHA-256 "+isrcFP(l.cert.Fingerprint)) + "\n")
		b.WriteString(keyText(s.Muted, wrapIndent(i18n.T("Mit dem Fingerabdruck im Browser bzw. in Proxmox (Knoten › System › Zertifikate) vergleichen. t = vertrauen und abrufen, Esc = abbrechen. Ändert sich das Zertifikat später, fragt sshTermy wieder."), w-2, " ")) + "\n")
	}
	if l.err != "" {
		b.WriteString(" " + s.Danger.Render(trunc(l.err, w-2)) + "\n")
	}
	b.WriteString(s.Muted.Render(wrapIndent(i18n.T("Zugangsdaten bleiben verschlüsselt auf diesem Rechner (nicht im Sync). Die angelegten Verbindungen gehen wie alle anderen mit dem Sync."), w-2, " ")))
	return b.String()
}

// isrcFP: Fingerabdruck in Zweiergruppen mit Doppelpunkten, groß.
func isrcFP(fp string) string {
	fp = strings.ToUpper(fp)
	var p []string
	for i := 0; i+2 <= len(fp); i += 2 {
		p = append(p, fp[i:i+2])
	}
	return strings.Join(p, ":")
}

func (a *App) viewIsrcReview() string {
	s := a.s
	l := &a.isrc
	w := min(110, a.w-2)
	var b strings.Builder
	add, upd, gone := 0, 0, 0
	for _, it := range l.items {
		switch it.ch.Op {
		case liveinv.OpAdd:
			if !it.ch.Ignored {
				add++
			}
		case liveinv.OpUpdate:
			upd++
		case liveinv.OpGone:
			gone++
		}
	}
	b.WriteString(s.screenHead(titleIconAs("↓", "import"), isrcTitle(l.src), isrcSummary(add, upd, gone)) + "\n\n")
	info := []string{fmt.Sprintf(i18n.T("%d Server in der Quelle"), len(l.res.Items)+len(l.res.NoAddr))}
	if l.same > 0 {
		info = append(info, fmt.Sprintf(i18n.T("%d schon als Verbindung da"), l.same))
	}
	b.WriteString(" " + s.Muted.Render(strings.Join(info, " · ")) + "\n")
	if n := len(l.res.NoAddr); n > 0 {
		var names []string
		for _, it := range l.res.NoAddr {
			names = append(names, it.Name)
		}
		hint := fmt.Sprintf(i18n.T("%d ohne Adresse (bei Proxmox fehlt meist der Gast-Agent, bei NetBox die primäre IP): "), n)
		b.WriteString(s.Warn.Render(wrapIndent(hint+strings.Join(names, ", "), w-2, " ")) + "\n")
	}
	for _, x := range l.res.Warn {
		b.WriteString(" " + s.Warn.Render(trunc(x, w-2)) + "\n")
	}
	b.WriteString("\n")
	if l.err != "" {
		b.WriteString(" " + s.Danger.Render(l.err) + "\n\n")
	}
	if len(l.items) == 0 {
		b.WriteString(" " + s.OK.Render(i18n.T("Alles aktuell: nichts Neues, nichts geändert.")) + "\n")
		return b.String()
	}
	head := lipgloss.Height(b.String())
	rows := max(3, a.h-2-head-3)
	start := 0
	if l.rsel >= rows {
		start = l.rsel - rows + 1
	}
	for i := start; i < len(l.items) && i < start+rows; i++ {
		it := l.items[i]
		c := it.ch
		box := "[ ]"
		if it.on {
			box = "[x]"
		}
		var tag string
		st := s.Text
		switch c.Op {
		case liveinv.OpAdd:
			tag = i18n.T("neu")
			if c.Ignored {
				tag = i18n.T("abgewählt")
				st = s.Muted
			}
		case liveinv.OpUpdate:
			tag = i18n.T("geändert")
		case liveinv.OpGone:
			tag = i18n.T("weg → löschen")
			st = s.Warn
		}
		target := c.Conn.Username + "@" + c.Conn.Host
		if c.Op == liveinv.OpUpdate {
			target = c.Why
		}
		extra := c.Conn.Group
		if c.Conn.Protocol == domain.ProtoWinRM {
			extra += " · PowerShell"
		} else if c.Conn.Device == domain.DeviceNetwork {
			extra += i18n.T(" · Netzwerkgerät")
		}
		line := trunc(fmt.Sprintf(" %s %-14s %-24s %-34s %s", box, tag, trunc(c.Item.Name, 24), trunc(target, 34), extra), w-2)
		if i == l.rsel {
			line = s.Selected.Width(w - 1).Render(line)
		} else {
			line = st.Render(line)
		}
		i := i
		line = a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			l.rsel = i
			l.items[i].on = !l.items[i].on
			return nil
		})
		b.WriteString(line + "\n")
	}
	if gone > 0 {
		b.WriteString("\n" + s.Muted.Render(i18n.T(" Löschen ist abgewählt; gelöschte Verbindungen lassen sich mit Strg+Z zurückholen.")))
	}
	return b.String()
}
