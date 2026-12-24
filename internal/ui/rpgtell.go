package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/llm"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// KI-Texte in Deimelis (Taste I), anfangs aus und nur auf diesem Rechner.
// Es geht nur hinaus, was view.*Prompt aus dem Spielstand schreibt. Nichts
// hier hält das Spiel auf: kommt keine Antwort, bleibt es bei festen Texten.

const (
	rpgTellFile  = "ki.json"
	rpgPalPause  = 90 * time.Second // so lange schweigt der Gefährte mindestens
	rpgFoePause  = 10 * time.Minute // bis zum nächsten Versuch nach einem Fehler
	rpgTellShort = 30 * time.Second
	rpgTellLong  = 2 * time.Minute
)

// rpgTell: Schalter und laufende Anfragen.
type rpgTell struct {
	On      [view.TellCount]bool
	busy    [view.TellCount]bool
	palSeen int
	palAt   time.Time
	foeKey  string
	foeAt   time.Time

	// Ereignisbilder (rpgpics.go)
	ImageModel string // Modell der Bild-KI
	ImageURL   string // leer: Adresse der eingestellten KI
	Painted    bool   // gemalte Ansicht statt Zeichen (Taste V)
	picSeen    uint64
	picRun     string
	picErr     string
	queue      []rpgPicJob
}

// rpgTellMsg: Antwort der KI (text leer: keine).
type rpgTellMsg struct {
	kind int
	seq  int
	q    string // Frage bzw. Name
	run  string // Saga: Lauf und Ende
	end  string
	text string
}

func (a *App) rpgTellPath() string { return filepath.Join(a.rpg.st.Dir(), rpgTellFile) }

func (a *App) rpgLoadTell() {
	r := a.rpg
	r.tell = rpgTell{}
	if raw, err := os.ReadFile(a.rpgTellPath()); err == nil {
		_ = json.Unmarshal(raw, &r.tell)
	}
}

func (a *App) rpgSaveTell() {
	raw, err := json.Marshal(a.rpg.tell)
	if err == nil {
		err = os.WriteFile(a.rpgTellPath(), raw, 0o600)
	}
	if err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
	}
}

// rpgTeller: KI für die Texte, die eingestellte oder die Offline-KI. nil:
// keine da oder ausgeschaltet.
func (a *App) rpgTeller() (*agent.Agent, func(context.Context) error) {
	none := func(context.Context) error { return nil }
	switch a.aiTier(nil) {
	case tierFull:
		c, err := llm.NewWithPrivacy(a.st.LLM(), a.st.LLM().Privacy)
		if err != nil {
			return nil, none
		}
		return &agent.Agent{C: c}, none // ohne Hausregeln: sie betreffen Server
	case tierSmall:
		ag, err := a.smallAgent()
		if err != nil {
			return nil, none
		}
		return ag, a.offlineEnsure(ag)
	}
	return nil, none
}

// rpgTellOn: Stimme kind ist eingeschaltet und eine KI ist da.
func (a *App) rpgTellOn(kind int) bool {
	return a.rpg != nil && a.rpg.tell.On[kind] && a.aiTier(nil) != tierNone
}

// rpgTellAsk: Anfrage neben dem Spiel laufen lassen.
func (a *App) rpgTellAsk(kind int, p view.Prompt, m rpgTellMsg) tea.Cmd {
	ag, ensure := a.rpgTeller()
	if ag == nil {
		return nil
	}
	a.rpg.tell.busy[kind] = true
	m.kind = kind
	limit := rpgTellShort
	if kind == view.TellSaga {
		limit = rpgTellLong
	}
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), limit)
		defer stop()
		if ensure(ctx) == nil {
			if s, err := ag.GameText(ctx, p.System, p.User, p.Tokens); err == nil {
				m.text = rpgTellClean(s, p.Limit, kind == view.TellSaga || kind == view.TellForge)
			}
		}
		return m
	}
}

// rpgTellClean: Antwort ohne Steuerzeichen, Auszeichnung und Anführung,
// am letzten ganzen Satz gekürzt.
func rpgTellClean(s string, limit int, paras bool) string {
	s = strings.NewReplacer("**", "", "__", "", "```", "", "#", "").Replace(s)
	if paras {
		s = round.CleanText(s, 2*limit)
	} else {
		s = round.Clean(s, 2*limit)
	}
	s = strings.Trim(strings.TrimSpace(s), "\"„“”»«*")
	rs := []rune(s)
	if len(rs) <= limit {
		return s
	}
	cut := string(rs[:limit])
	if i := strings.LastIndexAny(cut, ".!?"); i > len(cut)/3 {
		return cut[:i+1]
	}
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return cut + " …"
}

// rpgTellTick (nach jeder Nachricht): Gefährte und Erzfeind.
func (a *App) rpgTellTick() tea.Cmd {
	r := a.rpg
	if r == nil {
		return nil
	}
	if c := r.sagaCmd; c != nil {
		r.sagaCmd = nil
		return c
	}
	if r.g == nil || !r.active || a.lock != nil {
		return nil
	}
	g, t := r.g, &r.tell
	if on := a.rpgTellOn(view.TellNPC); g.Voice.On != on {
		g.Voice = game.Voice{On: on}
		if v := g.S.Town; v != nil {
			v.Sel = 0
		}
	}
	if g.NeedsHero() || g.S.Battle != nil {
		return nil
	}
	h := &g.S.Hero
	if h.Pal != nil && t.On[view.TellPal] && !t.busy[view.TellPal] {
		seen := len(h.Life)<<20 + int(h.Stats.Kills) + 1
		if t.palSeen == 0 {
			t.palSeen = seen // beim Laden schweigt er
		}
		if seen != t.palSeen && time.Since(t.palAt) > rpgPalPause && a.rpgTellOn(view.TellPal) {
			t.palSeen, t.palAt = seen, time.Now()
			if p, ok := view.PalPrompt(g); ok {
				return a.rpgTellAsk(view.TellPal, p, rpgTellMsg{q: h.Pal.Name})
			}
		}
	}
	if n := g.S.World.Nemesis; n != nil && n.Taunt == "" && t.On[view.TellFoe] && !t.busy[view.TellFoe] {
		key := fmt.Sprint(g.S.ID, n.Name, n.Kills, n.Met, n.Day)
		if (key != t.foeKey || time.Since(t.foeAt) > rpgFoePause) && a.rpgTellOn(view.TellFoe) {
			t.foeKey, t.foeAt = key, time.Now()
			if p, ok := view.FoePrompt(g); ok {
				return a.rpgTellAsk(view.TellFoe, p, rpgTellMsg{q: n.Name})
			}
		}
	}
	return nil
}

// rpgTellReady: Antwort einsetzen.
func (a *App) rpgTellReady(m rpgTellMsg) tea.Cmd {
	r := a.rpg
	if r == nil {
		return nil
	}
	r.tell.busy[m.kind] = false
	switch {
	case m.kind == view.TellForge:
		return a.rpgMuseReady(m)
	case m.kind == view.TellSaga:
		a.rpgSagaReady(m)
	case r.g == nil:
	case m.kind == view.TellNPC:
		r.g.Answered(m.seq, m.q, m.text)
	case m.kind == view.TellPal:
		r.g.PalSay(m.q, m.text)
		if r.active {
			a.rpgSubmit()
		}
	case m.kind == view.TellFoe:
		r.g.SetTaunt(m.q, m.text)
		if r.active {
			a.rpgSubmit()
		}
	}
	return nil
}

// ---------------------------------------------------------------- Freie Frage

func (a *App) rpgAskKey(k tea.KeyPressMsg) tea.Cmd {
	g := a.rpg.g
	v := &g.Voice
	switch k.String() {
	case "esc":
		v.Typing, v.Input = false, ""
	case "enter":
		v.Input = round.Clean(v.Input, game.AskLen)
		p, ok := view.NPCPrompt(g, v.Input)
		if !ok {
			return nil
		}
		q, seq, ok := g.Asked()
		if !ok {
			return nil
		}
		cmd := a.rpgTellAsk(view.TellNPC, p, rpgTellMsg{q: q, seq: seq})
		if cmd == nil {
			g.Answered(seq, q, "")
		}
		return cmd
	case "backspace":
		if rs := []rune(v.Input); len(rs) > 0 {
			v.Input = string(rs[:len(rs)-1])
		}
	case "ctrl+u":
		v.Input = ""
	default:
		a.rpgAskType(k.Text)
	}
	return nil
}

func (a *App) rpgAskType(s string) {
	v := &a.rpg.g.Voice
	for _, c := range s {
		if len([]rune(v.Input)) >= game.AskLen {
			return
		}
		if c >= ' ' && c != 0x7f {
			v.Input += string(c)
		}
	}
}

// ---------------------------------------------------------------- Saga

// rpgSagaStart: Saga zu Bericht d schreiben lassen (nil: geht nicht).
func (a *App) rpgSagaStart(d game.Report) tea.Cmd {
	if a.rpg.tell.busy[view.TellSaga] {
		return nil
	}
	return a.rpgTellAsk(view.TellSaga, view.SagaPrompt(a.rpg.g, d), rpgTellMsg{q: d.Name, run: d.Run, end: d.End})
}

func (a *App) rpgSagaReady(m rpgTellMsg) {
	r := a.rpg
	sc := r.saga
	if sc != nil && (sc.R.Run != m.run || sc.R.End != m.end) {
		sc = nil
	}
	if sc != nil {
		sc.Busy = false
	}
	if m.text == "" {
		if sc != nil {
			sc.Err = i18n.T("Der Erzähler hat den Faden verloren. Versuch es später noch einmal.")
		}
		return
	}
	err := r.st.UpdateHalls(time.Now().UTC(), func(old []byte) ([]byte, bool) {
		var list []game.Report
		_ = json.Unmarshal(old, &list)
		hit := false
		for i := range list {
			if list[i].Run == m.run && list[i].End == m.end {
				list[i].Saga, hit = m.text, true
			}
		}
		data, err := json.Marshal(list)
		return data, hit && err == nil
	})
	if err != nil {
		a.flashErr(rpgErrText(err))
	}
	if r.g != nil && r.g.S.Death != nil && r.g.S.Death.Run == m.run && r.g.S.Death.End == m.end {
		r.g.S.Death.Saga = m.text
		if r.active {
			a.rpgSubmit()
		}
	}
	if r.halls != nil {
		r.halls.List = rpgHalls(r.st)
	}
	if sc != nil {
		sc.R.Saga = m.text
	} else if r.active {
		a.pushToast(toastOK, fmt.Sprintf(i18n.T("Die Saga von %s steht in den Hallen (H, dann S)"), m.q))
	}
	a.rpgShareRound()
}

// rpgOpenSaga: Saga lesen; fehlt sie, darf die KI sie schreiben.
func (a *App) rpgOpenSaga(d game.Report) {
	r := a.rpg
	r.saga = &view.Saga{R: d, Busy: d.Saga == "" && r.tell.busy[view.TellSaga], Can: d.Daily == "" && d.Player == "" && a.rpgTellOn(view.TellSaga)}
}

func (a *App) rpgSagaKey(key string) tea.Cmd {
	r := a.rpg
	d := r.saga
	switch key {
	case "esc", "q", "S":
		r.saga = nil
	case "up", "k":
		d.Top = max(0, d.Top-1)
	case "down", "j":
		d.Top = min(d.Top+1, d.MaxTop(a.w))
	case "enter", "space":
		if d.R.Saga != "" {
			r.saga = nil
			return nil
		}
		if d.Can && !d.Busy {
			cmd := a.rpgSagaStart(d.R)
			d.Busy, d.Err = cmd != nil, ""
			return cmd
		}
	}
	return nil
}

// ---------------------------------------------------------------- Schalter

func (a *App) rpgOpenTell() {
	a.rpg.tells = &view.Tell{}
}

func (a *App) rpgTellView() view.Tell {
	d := *a.rpg.tells
	t := &a.rpg.tell
	d.On, d.Model, d.PicErr, d.PicBusy = t.On, t.ImageModel, t.picErr, t.busy[view.TellPics]
	pc := a.rpgPicConfig()
	d.PicWhere, d.PicOwn = hostOf(llm.BaseURL(pc)), llm.IsOwnEndpoint(pc.BaseURL, pc.OwnHosts)
	if pc.BaseURL == "" || pc.Provider == domain.ProviderAnthropic {
		d.PicWhere = ""
	}
	switch a.aiTier(nil) {
	case tierFull:
		cfg := a.st.LLM()
		if c, err := llm.NewWithPrivacy(cfg, cfg.Privacy); err == nil {
			d.Ready, d.Own, d.Where = true, c.AllOwn(), cfg.Model+" · "+hostOf(llm.BaseURL(cfg))
		}
	case tierSmall:
		d.Ready, d.Own, d.Where = true, true, i18n.T("Offline-KI auf diesem Rechner")
	}
	return d
}

func (a *App) rpgTellKey(k tea.KeyPressMsg) tea.Cmd {
	r := a.rpg
	d := r.tells
	if cmd, ok := a.rpgPicKey(k); ok {
		return cmd
	}
	key := k.String()
	switch key {
	case "esc", "q", "I":
		r.tells = nil
	case "up", "k":
		d.Sel = max(0, d.Sel-1)
	case "down", "j":
		d.Sel = min(view.TellCount-1, d.Sel+1)
	case "enter", "space":
		r.tell.On[d.Sel] = !r.tell.On[d.Sel]
		a.rpgSaveTell()
	}
	return nil
}
