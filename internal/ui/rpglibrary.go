package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpglink"
	"github.com/db9979/sshtermy/internal/syncx"
)

// Bibliothek (Taste e bei den Welten): eigene und geholte Abenteuer spielen,
// bewerten, teilen und weiterbauen. Hinaus geht nur, was der Mensch teilt:
// die Abenteuer-Datei, sonst nichts.

// rpgLibraryMsg: etwas, das nebenher lief, ist fertig.
type rpgLibraryMsg struct {
	of     *view.Forge
	data   []byte       // geholt
	path   string       // gespeichert unter
	tales  []view.Offer // liegt in der Runde
	looked bool         // tales gilt, auch leer
	shared string       // Abenteuer liegt jetzt in der Runde
	recall string       // … liegt nicht mehr darin
	err    error
}

func rpgNewTaleID() string { return fmt.Sprintf("abenteuer-%012x", rand.Uint64()>>16) }

func (a *App) rpgLibrary() *adventure.Library {
	r := a.rpg
	if r.lib == nil {
		r.lib = adventure.ParseLibrary(r.st.Library())
	}
	return r.lib
}

func (a *App) rpgSaveLibrary() {
	data, err := json.Marshal(a.rpgLibrary())
	if err == nil {
		err = a.rpg.st.SetLibrary(data, time.Now())
	}
	if err != nil {
		a.flashErr(i18n.T("Bibliothek nicht gespeichert: ") + humanErr(err))
	}
}

// rpgOwnRuns trägt Läufe aus eigenen Abenteuern in deren Bestenliste ein. Der
// Rest gehört in die Hallen.
func (a *App) rpgOwnRuns(done []game.Report, now time.Time) []game.Report {
	var rest []game.Report
	for _, d := range done {
		if d.Module == "" {
			rest = append(rest, d)
			continue
		}
		a.rpgLibrary().Add(d.Module, adventure.Run{Hero: d.Name, Class: d.Class, Level: d.Level, Day: d.Day, Won: d.End == game.EndVictory, At: now.UTC().Truncate(time.Second)})
		a.rpgSaveLibrary()
		a.rpgShareRound()
	}
	return rest
}

func (a *App) rpgForgeList(st *save.Store) []view.ForgeItem {
	var out []view.ForgeItem
	lib := a.rpgLibrary()
	for _, it := range st.Adventures(adventure.MaxFile) {
		adv, err := adventure.Decode(it.Data)
		if err != nil || adv.ID != it.ID {
			continue
		}
		x := view.ForgeItem{A: adv, Saved: it.Saved, Book: lib.Book(it.ID)}
		x.Table = x.Book.Runs
		if rd := a.rpg.round; rd != nil {
			runs, stars, votes := rd.Table(it.ID)
			x.Table, x.Stars, x.Votes = append(runs, x.Table...), stars, votes
		}
		x.Table = adventure.Rank(x.Table)
		out = append(out, x)
	}
	return out
}

func (a *App) rpgOpenForge(id string) {
	r := a.rpg
	f := &view.Forge{List: a.rpgForgeList(r.st), Round: r.round != nil && r.round.Loc != ""}
	f.Sel = max(0, slices.IndexFunc(f.List, func(x view.ForgeItem) bool { return x.A.ID == id }))
	r.endTrial()
	r.forge, r.edit, r.worlds, r.setup, r.next, r.tales, r.create, r.pending, r.forged = f, nil, nil, nil, nil, nil, nil, nil, ""
}

// rpgForgeAgain liest die Liste neu und bleibt beim Abenteuer id.
func (a *App) rpgForgeAgain(id string) {
	f := a.rpg.forge
	f.List = a.rpgForgeList(a.rpg.st)
	if i := slices.IndexFunc(f.List, func(x view.ForgeItem) bool { return x.A.ID == id }); i >= 0 {
		f.Sel = i
	}
	f.Sel = min(f.Sel, max(0, len(f.List)-1))
}

func (a *App) rpgForgeKey(k tea.KeyPressMsg) tea.Cmd {
	f := a.rpg.forge
	if f.Mode == view.ForgeFetch {
		return a.rpgFetchKey(k)
	}
	if f.Mode == view.ForgeShare {
		return a.rpgShareKey(k.String())
	}
	r, key := a.rpg, k.String()
	confirm := f.Confirm
	f.Confirm, f.Msg, f.Err = false, "", ""
	it := f.Item()
	switch key {
	case "up", "k":
		f.Sel = max(0, f.Sel-1)
	case "down", "j":
		f.Sel = min(max(0, len(f.List)-1), f.Sel+1)
	case "esc", "q":
		r.forge = nil
		a.rpgOpenWorlds()
	case "n":
		r.forge = nil
		r.setup = newSetup(true)
		r.setup.Forge = true
	case "h":
		return a.rpgFetchOpen()
	}
	if it == nil {
		return nil
	}
	id := it.A.ID
	switch key {
	case "left", "right":
		d := 1
		if key == "left" {
			d = -1
		}
		if it.Book.Got {
			a.rpgLibrary().Change(id, func(b *adventure.Book) { b.Stars = min(max(b.Stars+d, 0), adventure.MaxStars) })
			a.rpgSaveLibrary()
			a.rpgShareRound()
		} else {
			it.A.TurnCover(d)
			if !a.rpgPutTale(it.A) {
				return nil
			}
		}
		a.rpgForgeAgain(id)
	case "e", "w":
		if it.Book.Got { // Fremdes bleibt, wie es ist: gebaut wird an einer Kopie
			a.rpgBranch(it.A)
			return nil
		}
		a.rpgOpenEdit(it.A)
	case "t":
		f.Mode, f.Row = view.ForgeShare, 0
	case "d":
		if !confirm {
			f.Confirm = true
			return nil
		}
		if err := r.st.DropAdventure(id); err != nil {
			f.Err = rpgErrText(err)
			return nil
		}
		a.rpgLibrary().Drop(id)
		a.rpgSaveLibrary()
		a.rpgForgeAgain("")
	case "enter", "space":
		a.rpgPlayAdventure(it.A)
	}
	return nil
}

func (a *App) rpgPutTale(adv *adventure.Adventure) bool {
	data, err := adv.Encode()
	if err == nil {
		err = a.rpg.st.PutAdventure(adv.ID, data)
	}
	if err != nil {
		a.rpg.forge.Err = i18n.T("Abenteuer nicht gespeichert: ") + err.Error()
	}
	return err == nil
}

// rpgBranch: Kopie eines fremden Abenteuers zum Weiterbauen öffnen.
func (a *App) rpgBranch(adv *adventure.Adventure) {
	b := adv.Branch(rpgNewTaleID(), a.rpgLibrary().Name, i18n.T("Unbekannt"))
	if !a.rpgPutTale(b) {
		return
	}
	a.rpgOpenEdit(b)
	a.flashOK(i18n.T("Das ist jetzt deine Fassung. Das Original bleibt in der Bibliothek."))
}

// ---------------------------------------------------------------- Teilen

func (a *App) rpgShareKey(key string) tea.Cmd {
	f := a.rpg.forge
	acts := f.Acts()
	switch key {
	case "up", "k":
		f.Row = max(0, f.Row-1)
	case "down", "j":
		f.Row = min(len(acts)-1, f.Row+1)
	case "esc", "q", "t":
		f.Mode, f.Msg, f.Err = view.ForgeList, "", ""
	case "enter", "space":
		if !f.Busy && f.Item() != nil {
			f.Msg, f.Err = "", ""
			return a.rpgShareTale(acts[min(f.Row, len(acts)-1)])
		}
	}
	return nil
}

func (a *App) rpgShareTale(act view.ForgeAct) tea.Cmd {
	r := a.rpg
	f, adv := r.forge, r.forge.Item().A
	if w, err := adv.Land.World(); act != view.ActRecall && err == nil {
		list, _ := adventure.CheckWorld(context.Background(), w, adv.Story, adv.Cast)
		if slices.ContainsFunc(list, func(x adventure.Finding) bool { return x.Stops }) {
			f.Err = i18n.T("Diese Welt lässt sich noch nicht spielen. Öffne sie mit e und sieh dir die Prüfung an.")
			return nil
		}
	}
	data, err := adv.Encode()
	if err != nil {
		f.Err = err.Error()
		return nil
	}
	id := adv.ID
	switch act {
	case view.ActFile:
		name := strings.Trim(unsafeName.ReplaceAllString(strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "Ä", "Ae", "Ö", "Oe", "Ü", "Ue", "ß", "ss").Replace(adv.Title), "-"), "-.")
		if name == "" {
			name = "abenteuer"
		}
		f.Busy = true
		return func() tea.Msg {
			p, err := writeNew(exportDir(), name, save.AdventureExt, data)
			return rpgLibraryMsg{of: f, path: p, err: err}
		}
	case view.ActCode:
		s := adventure.Code(data)
		if len(s) > adventure.MaxCode {
			f.Err = fmt.Sprintf(i18n.T("Als Code wären das %d Zeichen, zu viel für einen Chat. Nimm die Datei."), len(s))
			return nil
		}
		f.Msg = fmt.Sprintf(i18n.T("Code kopiert (%d Zeichen). Jetzt im Chat einfügen."), len(s))
		go func() { _ = clipWrite(s) }()
		return tea.SetClipboard(s)
	}
	if !f.Round || r.round == nil {
		f.Err = i18n.T("Du bist noch in keiner Runde mit Ordner.")
		return nil
	}
	f.Busy = true
	rd := *r.round
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), rpgRoundLimit)
		defer stop()
		if act == view.ActRecall {
			return rpgLibraryMsg{of: f, recall: id, err: rpglink.DropTale(ctx, rd, id)}
		}
		return rpgLibraryMsg{of: f, shared: id, err: rpglink.ShareTale(ctx, rd, id, data)}
	}
}

// writeNew schreibt name+ext nach dir, ohne je etwas zu überschreiben.
func writeNew(dir, name, ext string, data []byte) (string, error) {
	for i := 1; i < 1000; i++ {
		p := filepath.Join(dir, name+ext)
		if i > 1 {
			p = filepath.Join(dir, fmt.Sprintf("%s-%d%s", name, i, ext))
		}
		fh, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = fh.Write(data)
		return p, errors.Join(err, fh.Close())
	}
	return "", os.ErrExist
}

// ---------------------------------------------------------------- Holen

func (a *App) rpgFetchOpen() tea.Cmd {
	r := a.rpg
	f := r.forge
	f.Mode, f.Row, f.Input, f.Msg, f.Err, f.Offers = view.ForgeFetch, 0, "", "", "", nil
	if !f.Round || r.round == nil {
		return nil
	}
	f.Busy = true
	rd := *r.round
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), rpgRoundLimit)
		defer stop()
		m := rpgLibraryMsg{of: f, looked: true}
		tales, err := rpglink.Tales(ctx, rd)
		m.err = err
		for _, t := range tales {
			m.tales = append(m.tales, view.Offer{A: t.A, By: t.By, Data: t.Data})
		}
		return m
	}
}

func (a *App) rpgFetchKey(k tea.KeyPressMsg) tea.Cmd {
	f := a.rpg.forge
	switch key := k.String(); key {
	case "esc":
		f.Mode, f.Msg, f.Err, f.Busy = view.ForgeList, "", "", false
	case "up":
		f.Row = max(0, f.Row-1)
	case "down":
		f.Row = min(len(f.Offers), f.Row+1)
	case "enter":
		f.Msg, f.Err = "", ""
		if f.Row > 0 {
			o := f.Offers[f.Row-1]
			a.rpgAdopt(o.Data, o.By)
			return nil
		}
		return a.rpgFetch(f.Input)
	case "backspace":
		if r := []rune(f.Input); len(r) > 0 {
			f.Input = string(r[:len(r)-1])
		}
	case "ctrl+u":
		f.Input = ""
	default:
		if k.Text != "" {
			f.Row = 0
			f.Input += k.Text
		}
	}
	return nil
}

// rpgForgePaste: Code eingefügt oder Datei ins Fenster gezogen, in jeder
// Ansicht der Bibliothek.
func (a *App) rpgForgePaste(s string) tea.Cmd {
	f := a.rpg.forge
	if len(s) > 3*adventure.MaxFile {
		f.Err = rpgTaleErr(adventure.ErrFile)
		return nil
	}
	var look tea.Cmd
	if f.Mode != view.ForgeFetch {
		look = a.rpgFetchOpen()
	}
	f.Row, f.Input, f.Msg, f.Err = 0, strings.TrimSpace(s), "", ""
	return tea.Batch(look, a.rpgFetch(f.Input))
}

// rpgFetch holt ein Abenteuer aus einem Code oder einer Datei.
func (a *App) rpgFetch(in string) tea.Cmd {
	f := a.rpg.forge
	in = strings.TrimSpace(in)
	if in == "" {
		return nil
	}
	if data, ok := adventure.FromCode(in); ok {
		a.rpgAdopt(data, "")
		return nil
	}
	p := syncx.ExpandHome(strings.Trim(in, `"'`))
	return func() tea.Msg {
		data, err := readTale(p)
		return rpgLibraryMsg{of: f, data: data, err: err}
	}
}

func readTale(p string) ([]byte, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > adventure.MaxFile {
		return nil, adventure.ErrFile
	}
	return os.ReadFile(p)
}

func rpgTaleErr(err error) string {
	switch {
	case errors.Is(err, adventure.ErrNewer):
		return i18n.T("Dieses Abenteuer stammt aus einer neueren Version. Aktualisiere sshTermy, dann klappt es.")
	case errors.Is(err, adventure.ErrFile):
		return i18n.T("Das ist kein Abenteuer, oder es ist unvollständig kopiert.")
	case errors.Is(err, os.ErrNotExist):
		return i18n.T("Das ist weder ein Code noch eine Datei auf diesem Rechner.")
	}
	return humanErr(err)
}

// rpgAdopt nimmt ein fremdes Abenteuer in die Bibliothek auf. Eigenes wird
// nie überschrieben.
func (a *App) rpgAdopt(data []byte, by string) {
	r := a.rpg
	f := r.forge
	adv, err := adventure.Decode(data)
	if err != nil {
		f.Err = rpgTaleErr(err)
		return
	}
	lib := a.rpgLibrary()
	if i := slices.IndexFunc(f.List, func(x view.ForgeItem) bool { return x.A.ID == adv.ID }); i >= 0 {
		switch {
		case sameTale(f.List[i].A, adv):
			f.Err = i18n.T("Dieses Abenteuer hast du schon.")
			return
		case !f.List[i].Book.Got:
			adv.ID = rpgNewTaleID() // andere Fassung von etwas Eigenem
		}
	}
	if !a.rpgPutTale(adv) {
		return
	}
	lib.Change(adv.ID, func(b *adventure.Book) { b.Got, b.From = true, adventure.Line(by, adventure.MaxName) })
	a.rpgSaveLibrary()
	a.rpgForgeAgain(adv.ID)
	a.rpgOffersHave()
	f.Input = ""
	f.Msg = fmt.Sprintf(i18n.T("%s ist in deiner Bibliothek."), adv.Title)
	if f.Row == 0 { // Code oder Datei: gleich zeigen
		f.Mode = view.ForgeList
	}
}

func sameTale(a, b *adventure.Adventure) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

func (a *App) rpgOffersHave() {
	f := a.rpg.forge
	for i := range f.Offers {
		o := &f.Offers[i]
		o.Have = slices.ContainsFunc(f.List, func(x view.ForgeItem) bool { return x.A.ID == o.A.ID && sameTale(x.A, o.A) })
	}
}

func (a *App) rpgLibraryMsg(m rpgLibraryMsg) {
	r := a.rpg
	if r == nil {
		return
	}
	if m.err == nil && (m.shared != "" || m.recall != "") { // gilt auch, wenn die Bibliothek zu ist
		a.rpgLibrary().Change(m.shared+m.recall, func(b *adventure.Book) { b.Shared = m.shared != "" })
		a.rpgSaveLibrary()
	}
	f := r.forge
	if f == nil || f != m.of {
		return
	}
	if m.data == nil {
		f.Busy = false
	}
	switch {
	case m.err != nil && (m.looked || m.shared != "" || m.recall != ""):
		f.Err = i18n.T("Die Runde ist nicht erreichbar: ") + humanErr(m.err)
	case m.err != nil:
		f.Err = rpgTaleErr(m.err)
	case m.looked:
		f.Offers = m.tales
		a.rpgOffersHave()
	case m.data != nil:
		a.rpgAdopt(m.data, "")
	case m.path != "":
		f.Msg = i18n.T("Gespeichert: ") + m.path
	case m.shared != "":
		a.rpgForgeAgain(m.shared)
		f.Msg = i18n.T("Liegt in der Runde. Deine Mitspieler finden es unter „Holen“.")
	case m.recall != "":
		a.rpgForgeAgain(m.recall)
		f.Row = 0
		f.Msg = i18n.T("Liegt nicht mehr in der Runde.")
	}
}
