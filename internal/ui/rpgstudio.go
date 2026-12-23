package ui

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/llm"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Malstube (Strg+B): gemalte Bilder neu malen lassen, während das Spiel
// weiterläuft. Es malt dieselbe Bild-KI wie bei den Ereignisbildern. Wünsche
// und Bilder liegen nur auf diesem Rechner; das eingebaute Bild bleibt immer.

const (
	rpgStudioKeyName = "ctrl+b"
	rpgStudioDir     = "malstube"
	rpgStudioFile    = "wuensche.json"
	rpgStudioLimit   = 45 * time.Minute // die Bild-KI hat vielleicht noch anderes vor
)

type rpgStudioMsg struct {
	name string
	img  []byte
	err  error
}

func (a *App) rpgStudioRoot() string { return filepath.Join(a.rpg.st.Dir(), rpgStudioDir) }

// rpgStudioPath: Datei der Fassung n. Figuren unter frei/ brauchen den
// durchsichtigen Grund, also PNG.
func (a *App) rpgStudioPath(name string, n int) string {
	ext := ".jpg"
	if strings.HasPrefix(name, "frei/") {
		ext = ".png"
	}
	return filepath.Join(a.rpgStudioRoot(), strings.ReplaceAll(name, "/", "__")+"_"+strconv.Itoa(n)+ext)
}

// rpgLoadStudio liest die Wünsche und legt die gewählten Bilder vor die
// eingebauten.
func (a *App) rpgLoadStudio() {
	r := a.rpg
	r.wishes = map[string]*view.Wish{}
	raw, err := os.ReadFile(filepath.Join(a.rpgStudioRoot(), rpgStudioFile))
	if err == nil {
		_ = json.Unmarshal(raw, &r.wishes)
	}
	for _, name := range paint.Names() {
		w := r.wishes[name]
		if w == nil {
			if paint.Swapped(name) {
				paint.Swap(name, "")
			}
			continue
		}
		w.Takes = slices.DeleteFunc(w.Takes, func(n int) bool {
			p := a.rpgStudioPath(name, n)
			if _, err := os.Stat(p); err != nil {
				return true
			}
			paint.PutFile(view.StudioTake(name, n), p)
			return false
		})
		if !slices.Contains(w.Takes, w.Used) {
			w.Used = 0
		}
		a.rpgStudioUse(name, w.Used)
	}
	maps.DeleteFunc(r.wishes, func(n string, w *view.Wish) bool { return w == nil || !paint.Repaintable(n) })
}

func (a *App) rpgSaveStudio() {
	keep := map[string]*view.Wish{}
	for n, w := range a.rpg.wishes {
		if len(w.Reasons) > 0 || w.Text != "" || w.Want > 0 || len(w.Takes) > 0 {
			keep[n] = w
		}
	}
	raw, err := json.MarshalIndent(keep, "", " ")
	if err == nil {
		err = os.MkdirAll(a.rpgStudioRoot(), 0o700)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(a.rpgStudioRoot(), rpgStudioFile), raw, 0o600)
	}
	if err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
	}
}

// rpgStudioUse: Fassung n im Spiel zeigen, 0 = das eingebaute Bild.
func (a *App) rpgStudioUse(name string, n int) {
	switch {
	case n > 0:
		paint.Swap(name, a.rpgStudioPath(name, n))
	case paint.Swapped(name):
		paint.Swap(name, "")
	default:
		return
	}
	stills.clear()
	if strings.HasPrefix(name, "grund/") {
		gfx.SetBackdrop("", nil) // wird mit dem neuen Bild neu gesetzt
	}
}

// rpgOpenStudio: Malstube öffnen, vorn die Bilder, die eben zu sehen waren.
func (a *App) rpgOpenStudio() {
	r := a.rpg
	c := &view.Studio{Here: a.rpgPicsHere(), Wishes: r.wishes}
	if len(c.Here) == 0 {
		c.Group = 1
	}
	r.studio = c
}

// rpgPicsHere: gemalte Bilder des letzten Bildschirms und die Figuren auf
// Karte und Kampffeld.
func (a *App) rpgPicsHere() []string {
	var out []string
	add := func(n string) {
		if paint.Repaintable(n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, s := range stills.shown() {
		add(s.Painting())
	}
	if g := a.rpg.g; g != nil && !g.NeedsHero() {
		h := &g.S.Hero
		if b := g.S.Battle; b != nil {
			for _, e := range b.Units {
				add("gegner/" + content.Kind(e.Enemy))
				add("frei/gegner/" + content.Kind(e.Enemy))
			}
		}
		add("held/" + h.Race + "_" + h.Class)
		add("frei/held/" + h.Race + "_" + h.Class)
		add("grund/" + g.Scenery())
	}
	return out
}

func (a *App) rpgStudioReady() bool {
	if a.rpg == nil || a.rpg.tell.ImageModel == "" {
		return false
	}
	c := a.rpgPicConfig()
	return c.Privacy != llm.PrivacyOff && c.Provider != domain.ProviderAnthropic && llm.Check(c) == nil
}

func (a *App) rpgStudioView() *view.Studio {
	r := a.rpg
	c, pc := r.studio, a.rpgPicConfig()
	c.Ready, c.Own = a.rpgStudioReady(), llm.IsOwnEndpoint(pc.BaseURL, pc.OwnHosts)
	c.Where, c.Busy = r.tell.ImageModel+" · "+hostOf(llm.BaseURL(pc)), r.painting
	return c
}

func (a *App) rpgStudioKey(k tea.KeyPressMsg) tea.Cmd {
	c := a.rpg.studio
	key := k.String()
	c.Note = ""
	if !c.Typing && len([]rune(k.Text)) > 1 {
		return nil // Eingefügtes gehört nur ins Textfeld
	}
	if c.Open == "" {
		n := len(c.List())
		switch key {
		case "esc", "q", rpgStudioKeyName:
			a.rpg.studio = nil
		case "left", "h":
			c.Sel = max(0, c.Sel-1)
		case "right", "l":
			c.Sel = min(max(0, n-1), c.Sel+1)
		case "up", "k":
			if c.Sel >= c.Cols {
				c.Sel -= c.Cols
			}
		case "down", "j":
			if c.Sel+c.Cols < n {
				c.Sel += c.Cols
			}
		case "pgdown":
			c.Sel = min(max(0, n-1), c.Sel+3*c.Cols)
		case "pgup":
			c.Sel = max(0, c.Sel-3*c.Cols)
		case "tab":
			c.Group, c.Sel = cycle(c.Group, 1, view.StudioGroups()), 0
		case "shift+tab":
			c.Group, c.Sel = cycle(c.Group, -1, view.StudioGroups()), 0
		case "x":
			a.rpgStudioExport()
		case "enter", "space":
			if c.Sel < n {
				c.Open, c.Row = c.List()[c.Sel], 0
				c.Take = len(c.Wish().Takes)
			}
		}
		return nil
	}
	w := c.Wish()
	if c.Typing {
		switch key {
		case "esc", "enter":
			c.Typing = false
			w.Text = strings.TrimSpace(w.Text)
			a.rpgSaveStudio()
		case "backspace":
			if rs := []rune(w.Text); len(rs) > 0 {
				w.Text = string(rs[:len(rs)-1])
			}
		case "ctrl+u":
			w.Text = ""
		default:
			for _, ch := range k.Text {
				if ch >= ' ' && ch != 0x7f && len([]rune(w.Text)) < view.StudioTextMax {
					w.Text += string(ch)
				}
			}
		}
		return nil
	}
	ids := view.StudioReasons(c.Open)
	switch key {
	case "esc", "q":
		c.Open = ""
	case rpgStudioKeyName:
		a.rpg.studio = nil
	case "up", "k":
		c.Row = cycle(c.Row, -1, c.Rows())
	case "down", "j", "tab":
		c.Row = cycle(c.Row, 1, c.Rows())
	case "left", "h":
		c.Take = max(0, c.Take-1)
	case "right", "l":
		c.Take = min(min(len(w.Takes), view.StudioTakes), c.Take+1)
	case "enter", "space":
		if c.Row < len(ids) {
			w.Toggle(ids[c.Row])
			a.rpgSaveStudio()
		} else {
			c.Typing = true
		}
	case "m":
		if !a.rpgStudioReady() || w.Want > 0 {
			return nil
		}
		w.Want, w.Err = view.StudioTakes, ""
		a.rpgSaveStudio()
		return a.rpgPicNext()
	case "n":
		a.rpgStudioTake(c.Open, c.Take)
	case "o":
		c.Take = 0
		a.rpgStudioTake(c.Open, 0)
	}
	return nil
}

// rpgStudioPick: Klick auf Reiter, Bild, Fassung oder Zeile.
func (a *App) rpgStudioPick(tab, i int) tea.Cmd {
	c := a.rpg.studio
	switch {
	case c.Typing:
	case tab >= view.StudioGroupTab:
		c.Group, c.Sel = tab-view.StudioGroupTab, 0
	case tab == view.StudioTakeTab:
		c.Take = i
	case c.Open == "":
		if c.Sel == i {
			return a.pressKey("Enter")
		}
		c.Sel = i
	default:
		c.Row = i
		return a.pressKey("Enter")
	}
	return nil
}

// rpgStudioTake: angesehene Fassung i ins Spiel übernehmen.
func (a *App) rpgStudioTake(name string, i int) {
	w := a.rpg.studio.Wish()
	n := 0
	if i > 0 {
		shown := w.Takes[max(0, len(w.Takes)-view.StudioTakes):]
		if i > len(shown) {
			return
		}
		n = shown[i-1]
	}
	w.Used = n
	a.rpgStudioUse(name, n)
	a.rpgSaveStudio()
	a.rpg.studio.Note = i18n.T("Übernommen, das Bild gilt ab sofort im ganzen Spiel.")
	if n == 0 {
		a.rpg.studio.Note = i18n.T("Das Original ist wieder im Spiel.")
	}
}

// rpgStudioNext malt die nächste gewünschte Fassung.
func (a *App) rpgStudioNext() tea.Cmd {
	r := a.rpg
	if r.painting != "" || r.tell.busy[view.TellPics] || a.lock != nil || !a.rpgStudioReady() {
		return nil
	}
	name := ""
	for _, n := range slices.Sorted(maps.Keys(r.wishes)) {
		if r.wishes[n].Want > 0 {
			name = n
			break
		}
	}
	if name == "" {
		return nil
	}
	w := *r.wishes[name]
	w.Reasons = slices.Clone(w.Reasons)
	r.painting, r.tell.busy[view.TellPics] = name, true
	cfg := a.rpgPicConfig()
	ag, ensure := a.rpgTeller()
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), rpgStudioLimit)
		defer stop()
		text := w.Text
		if text != "" && ag != nil && ensure(ctx) == nil {
			tc, end := context.WithTimeout(ctx, rpgTellShort)
			p := view.StudioTranslate(text)
			if s, err := ag.GameText(tc, p.System, p.User, p.Tokens); err == nil {
				if s = rpgTellClean(s, p.Limit, false); s != "" {
					text = s
				}
			}
			end()
		}
		desc, pw, ph := view.StudioPrompt(name, w, text)
		raw, err := llm.Image(ctx, cfg, desc, pw, ph)
		if err == nil {
			raw, err = rpgStudioClean(name, raw)
		}
		return rpgStudioMsg{name: name, img: raw, err: err}
	}
}

// rpgStudioClean öffnet die Antwort als Bild, richtet sie her und schreibt sie
// neu, damit nichts anderes auf die Platte kommt.
func rpgStudioClean(name string, raw []byte) ([]byte, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if c.Width < 16 || c.Height < 16 || c.Width > 4096 || c.Height > 4096 {
		return nil, errors.New(i18n.T("Die Bild-KI hat kein Bild geschickt"))
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	fin, ok := paint.Finish(name, img)
	if !ok {
		return nil, errors.New(i18n.T("Die Figur ließ sich nicht vom Hintergrund trennen. Male es noch einmal."))
	}
	var out bytes.Buffer
	if strings.HasPrefix(name, "frei/") {
		err = png.Encode(&out, fin)
	} else {
		err = jpeg.Encode(&out, fin, &jpeg.Options{Quality: 92})
	}
	return out.Bytes(), err
}

// rpgStudioDone: eine Fassung ist da. Ältere, die nicht im Spiel sind, weichen.
func (a *App) rpgStudioDone(m rpgStudioMsg) {
	r := a.rpg
	if r == nil {
		return
	}
	r.painting, r.tell.busy[view.TellPics] = "", false
	w := r.wishes[m.name]
	if w == nil {
		return
	}
	err := m.err
	if err == nil {
		err = os.MkdirAll(a.rpgStudioRoot(), 0o700)
	}
	if err == nil {
		err = os.WriteFile(a.rpgStudioPath(m.name, w.Last+1), m.img, 0o600)
	}
	if err != nil {
		w.Want, w.Err = 0, humanErr(err)
		a.rpgSaveStudio()
		return
	}
	w.Last++
	w.Takes = append(w.Takes, w.Last)
	w.Want = max(0, w.Want-1)
	paint.PutFile(view.StudioTake(m.name, w.Last), a.rpgStudioPath(m.name, w.Last))
	if old := len(w.Takes) - view.StudioTakes; old > 0 {
		kept := w.Takes[:0:0]
		for i, n := range w.Takes {
			if i >= old || n == w.Used {
				kept = append(kept, n)
				continue
			}
			_ = os.Remove(a.rpgStudioPath(m.name, n))
			paint.Put(view.StudioTake(m.name, n), nil)
		}
		w.Takes = kept
	}
	if w.Want == 0 && r.active {
		a.pushToast(toastOK, i18n.T("Neue Fassungen zum Vergleichen: ")+view.StudioLabel(m.name)+i18n.T(" (Strg+B)"))
	}
	a.rpgSaveStudio()
}

// rpgStudioExport: alle übernommenen Bilder samt Wünschen als Zip-Datei.
func (a *App) rpgStudioExport() {
	r := a.rpg
	fail := func(err error) { a.flashErr(i18n.T("Nicht ausgegeben: ") + humanErr(err)) }
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	n := 0
	for _, name := range slices.Sorted(maps.Keys(r.wishes)) {
		w := r.wishes[name]
		if w.Used == 0 {
			continue
		}
		p := a.rpgStudioPath(name, w.Used)
		raw, err := os.ReadFile(p)
		if err != nil {
			fail(err)
			return
		}
		f, err := z.Create(name + filepath.Ext(p))
		if err == nil {
			_, err = f.Write(raw)
		}
		if err != nil {
			fail(err)
			return
		}
		n++
	}
	if n == 0 {
		r.studio.Note = i18n.T("Noch kein Bild ersetzt, es gibt nichts auszugeben.")
		return
	}
	raw, err := json.MarshalIndent(r.wishes, "", " ")
	if err == nil {
		var f io.Writer
		if f, err = z.Create(rpgStudioFile); err == nil {
			_, err = f.Write(raw)
		}
	}
	if err == nil {
		err = z.Close()
	}
	p := filepath.Join(exportDir(), "deimelis-bilder-"+time.Now().Format("2006-01-02-1504")+".zip")
	if err == nil {
		err = os.WriteFile(p, buf.Bytes(), 0o600)
	}
	if err != nil {
		fail(err)
		return
	}
	r.studio.Note = i18n.T("Ausgegeben: ") + p
}
