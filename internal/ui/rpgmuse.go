package ui

import (
	"math/rand/v2"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Mitautor im Editor (view/author.go): Vorschläge für das offene Textfeld und
// die Worte zu einem Entwurf, den das Spiel baut. Beides läuft nebenher.

type rpgMuse struct {
	of    *adventure.Editor
	seq   int    // jüngste Anfrage nach einem Vorschlag
	field [5]int // Feld, für das gefragt wurde
	text  string // Inhalt des Felds bei der Frage
	tried []string

	drafts int // jüngster Entwurf
	draft  *rpgDraft
}

// rpgDraft: ein Entwurf, dessen Worte noch entstehen.
type rpgDraft struct {
	seq    int
	idea   string
	base   *adventure.Story // wie er eingesetzt wurde, mit festen Texten
	story  *adventure.Story // was der Mitautor schon geschrieben hat
	row    int
	missed int // Zeilen in Folge ohne Antwort
}

// rpgMuseMiss: nach so vielen Fehlern in Folge bleiben die festen Texte.
const rpgMuseMiss = 2

// rpgMuseNow bringt die Anzeige des Mitautors auf den jetzigen Stand.
func (a *App) rpgMuseNow() {
	r := a.rpg
	if r.edit == nil {
		return
	}
	if r.muse.of != r.edit {
		r.muse = rpgMuse{of: r.edit, seq: r.muse.seq + 1, drafts: r.muse.drafts + 1}
	}
	m := &r.edit.Muse
	m.On = a.rpgTellOn(view.TellForge)
	m.Done, m.All = 0, 0
	if d := r.muse.draft; d != nil {
		m.Done, m.All = d.row, d.base.Rows()
	}
	if r.edit.Field == adventure.NoField || r.edit.FieldKey() != r.muse.field {
		m.Busy, m.Failed = false, false
	}
}

// rpgMuseKey: Tab und der Einfall für einen Entwurf. false: nicht zuständig.
func (a *App) rpgMuseKey(key string) (tea.Cmd, bool) {
	e := a.rpg.edit
	a.rpgMuseNow()
	switch {
	case key == "tab" && e.Field != adventure.FieldAuthor && e.Field != adventure.FieldIdea:
		return a.rpgMuseAsk(), true
	case key == "enter" && e.Field == adventure.FieldIdea:
		idea := adventure.Line(e.Text, e.Limit())
		e.Key("esc")
		return a.rpgDraftStart(idea), true
	}
	return nil, false
}

func (a *App) rpgMuseAsk() tea.Cmd {
	r := a.rpg
	e, u := r.edit, &r.muse
	if !e.Muse.On {
		a.rpgOpenTell()
		r.tells.Sel = view.TellForge
		return nil
	}
	if k := e.FieldKey(); k != u.field {
		u.field, u.tried = k, nil
	} else if e.Muse.Busy {
		return nil
	}
	p, ok := view.FieldPrompt(e, u.tried)
	if !ok {
		return nil
	}
	u.seq++
	u.text = e.Text
	cmd := a.rpgTellAsk(view.TellForge, p, rpgTellMsg{seq: u.seq})
	e.Muse.Busy, e.Muse.Failed = cmd != nil, cmd == nil
	return cmd
}

// rpgDraftStart setzt einen Entwurf mit festen Texten ein. Ist der Mitautor
// da, schreibt er sie Zeile für Zeile neu.
func (a *App) rpgDraftStart(idea string) tea.Cmd {
	r := a.rpg
	e := r.edit
	s, err := game.Draft(e.Result(), rand.New(rand.NewPCG(rand.Uint64(), 1)))
	if err != nil {
		a.flashErr(err.Error())
		return nil
	}
	full := s.Clone()
	for i := range full.Rows() {
		full.SetLines(i, view.DraftLines(e, full, i))
	}
	e.SetStory(full)
	r.muse.draft = nil
	if !e.Muse.On {
		if e.A.Note == "" {
			e.A.Note = idea // sonst ginge der Einfall verloren
		}
		a.flashOK(i18n.T("Der Entwurf steht. Schreib ihn weiter, wie du magst."))
		return nil
	}
	r.muse.drafts++
	r.muse.draft = &rpgDraft{seq: r.muse.drafts, idea: idea, base: full.Clone(), story: s}
	return a.rpgDraftNext()
}

// rpgDraftNext fragt nach der nächsten Zeile, die noch wie im Entwurf steht.
func (a *App) rpgDraftNext() tea.Cmd {
	r := a.rpg
	d := r.muse.draft
	for ; d.row < d.base.Rows(); d.row++ {
		if r.edit.FindRow(d.base, d.row) < 0 {
			continue
		}
		cmd := a.rpgTellAsk(view.TellForge, view.RowPrompt(r.edit, d.story, d.idea, d.row), rpgTellMsg{seq: d.seq, q: "entwurf"})
		if cmd == nil { // KI inzwischen weg
			r.muse.draft = nil
		}
		return cmd
	}
	r.muse.draft = nil
	a.flashOK(i18n.T("Der Mitautor ist fertig. Lies alles einmal durch."))
	return nil
}

func (a *App) rpgMuseReady(m rpgTellMsg) tea.Cmd {
	r := a.rpg
	u := &r.muse
	if r.edit == nil || u.of != r.edit {
		return nil // Editor inzwischen zu
	}
	e := r.edit
	if m.q == "entwurf" {
		d := u.draft
		if d == nil || d.seq != m.seq {
			return nil
		}
		l := view.ParseRow(m.text)
		if l.Title == "" && l.Text == "" {
			if d.missed++; d.missed >= rpgMuseMiss {
				u.draft = nil
				a.flashErr(i18n.T("Der Mitautor ist verstummt. Die einfachen Texte bleiben stehen."))
				return nil
			}
		} else {
			d.missed = 0
			d.story.SetLines(d.row, l)
			if i := e.FindRow(d.base, d.row); i >= 0 {
				e.Reword(i, l)
			}
		}
		d.row++
		return a.rpgDraftNext()
	}
	if m.seq != u.seq || e.Field == adventure.NoField || e.FieldKey() != u.field {
		return nil
	}
	e.Muse.Busy = false
	if e.Text != u.text { // derweil weitergeschrieben, das geht vor
		return nil
	}
	text := strings.TrimSpace(m.text)
	if e.Muse.Failed = text == ""; e.Muse.Failed {
		return nil
	}
	e.Suggest(text)
	u.tried = append(u.tried, e.Text)
	return nil
}
