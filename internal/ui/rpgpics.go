package ui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png" // Antworten der Bild-KI
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	_ "golang.org/x/image/webp" // Antworten der Bild-KI

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/llm"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Ereignisbilder in Deimelis: eine Bild-KI malt besondere Augenblicke, während
// das Spiel weiterläuft. Anfangs aus. Adresse und Modell sind frei wählbar;
// ohne eigene Adresse gilt die der eingestellten KI. Hinaus geht nur, was
// view.EventPicture und view.EventPrompt aus dem Spielstand schreiben.

const (
	rpgPicDir   = "bilder"
	rpgPicLimit = 12 * time.Minute // so lange darf ein Bild dauern
	rpgPicQueue = 3                // mehr Augenblicke warten nicht
	rpgPicKeep  = 200              // so viele Bilder bleiben auf der Platte
	rpgPicW     = 1024
	rpgPicH     = 608
)

// rpgPicJob: ein Bild, das noch zu malen ist.
type rpgPicJob struct {
	key, desc string
	tell      *view.Prompt // Sprachmodell schmückt aus, nil = nicht
}

type rpgPicMsg struct {
	key string
	img []byte // JPEG
	err error
}

type rpgPicModelsMsg struct {
	list []string
	err  error
}

func (a *App) rpgPicPath(key string) string {
	return filepath.Join(a.rpg.st.Dir(), rpgPicDir, filepath.Base(key)+".jpg")
}

// rpgLoadPics meldet die schon gemalten Bilder an.
func (a *App) rpgLoadPics() {
	list, _ := filepath.Glob(filepath.Join(a.rpg.st.Dir(), rpgPicDir, "*.jpg"))
	for _, p := range list {
		paint.PutFile("eigen/"+strings.TrimSuffix(filepath.Base(p), ".jpg"), p)
	}
}

// rpgPicConfig: Endpunkt der Bild-KI. Der Schlüssel der eingestellten KI geht
// nur an denselben Rechner.
func (a *App) rpgPicConfig() domain.LLMConfig {
	c, t := a.st.LLM(), a.rpg.tell
	c.Model, c.Fallbacks, c.Rules = t.ImageModel, nil, ""
	if t.ImageURL != "" {
		if hostPort(t.ImageURL) != hostPort(c.BaseURL) {
			c.APIKey = ""
		}
		c.Provider, c.BaseURL = domain.ProviderCompat, t.ImageURL
	}
	return c
}

func hostPort(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// rpgPicsOn: eingeschaltet und vollständig eingestellt.
func (a *App) rpgPicsOn() bool {
	if a.rpg == nil || !a.rpg.tell.On[view.TellPics] || a.rpg.tell.ImageModel == "" {
		return false
	}
	c := a.rpgPicConfig()
	return c.Privacy != llm.PrivacyOff && c.Provider != domain.ProviderAnthropic && llm.Check(c) == nil
}

// rpgPicTick (nach jeder Nachricht): neue Augenblicke vormerken, eins malen.
func (a *App) rpgPicTick() tea.Cmd {
	r := a.rpg
	if r == nil || r.g == nil {
		return nil
	}
	g, t := r.g, &r.tell
	if g.NeedsHero() {
		t.picSeen = 0
	} else {
		h := &g.S.Hero
		n := len(h.Life)
		seen := uint64(0)
		if n > 0 {
			seen = h.Life[n-1].Turn + 1
		}
		if t.picSeen == 0 || t.picRun != h.Run { // beim Laden nichts nachholen
			t.picSeen, t.picRun = max(seen, 1), h.Run
		}
		if seen > t.picSeen {
			for _, e := range h.Life {
				if e.Turn+1 <= t.picSeen {
					continue
				}
				if d, ok := view.EventPicture(g, e); ok && a.rpgPicsOn() {
					p := view.EventPrompt(g, d)
					a.rpgPicAdd(rpgPicJob{key: view.EventPicKey(h.Run, e), desc: d, tell: &p})
				}
			}
			t.picSeen = seen
		}
	}
	return a.rpgPicNext()
}

func (a *App) rpgPicAdd(j rpgPicJob) {
	t := &a.rpg.tell
	if paint.Has("eigen/"+j.key) || slices.ContainsFunc(t.queue, func(x rpgPicJob) bool { return x.key == j.key }) {
		return
	}
	t.queue = append(t.queue, j)
	if len(t.queue) > rpgPicQueue {
		t.queue = t.queue[len(t.queue)-rpgPicQueue:]
	}
}

func (a *App) rpgPicNext() tea.Cmd {
	t := &a.rpg.tell
	if t.busy[view.TellPics] || len(t.queue) == 0 {
		return nil
	}
	if !a.rpgPicsOn() || a.lock != nil {
		t.queue = nil
		return nil
	}
	j := t.queue[0]
	t.queue = t.queue[1:]
	t.busy[view.TellPics] = true
	cfg := a.rpgPicConfig()
	ag, ensure := a.rpgTeller()
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), rpgPicLimit)
		defer stop()
		desc := j.desc
		if ag != nil && j.tell != nil && ensure(ctx) == nil {
			tc, end := context.WithTimeout(ctx, rpgTellShort)
			if s, err := ag.GameText(tc, j.tell.System, j.tell.User, j.tell.Tokens); err == nil {
				if s = rpgTellClean(s, j.tell.Limit, false); len(s) > 40 {
					desc = view.EventStyled(s)
				}
			}
			end()
		}
		raw, err := llm.Image(ctx, cfg, desc, rpgPicW, rpgPicH)
		if err == nil {
			raw, err = rpgPicClean(raw)
		}
		return rpgPicMsg{key: j.key, img: raw, err: err}
	}
}

// rpgPicClean öffnet die Antwort als Bild und schreibt sie neu, damit nichts
// anderes auf die Platte kommt.
func rpgPicClean(raw []byte) ([]byte, error) {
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
	flat := image.NewRGBA(img.Bounds())
	draw.Draw(flat, flat.Bounds(), image.Black, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), img, img.Bounds().Min, draw.Over)
	var out bytes.Buffer
	err = jpeg.Encode(&out, flat, &jpeg.Options{Quality: 88})
	return out.Bytes(), err
}

func (a *App) rpgPicReady(m rpgPicMsg) {
	r := a.rpg
	if r == nil {
		return
	}
	r.tell.busy[view.TellPics] = false
	r.tell.picErr = ""
	if m.err != nil {
		r.tell.picErr = humanErr(m.err) // steht im Fenster „KI-Texte“, stört nicht
		r.tell.queue = nil
		return
	}
	p := a.rpgPicPath(m.key)
	err := os.MkdirAll(filepath.Dir(p), 0o700)
	if err == nil {
		err = os.WriteFile(p, m.img, 0o600)
	}
	if err != nil {
		r.tell.picErr = humanErr(err)
		return
	}
	paint.PutFile("eigen/"+m.key, p)
	a.rpgPicPrune()
	if r.active {
		if strings.HasSuffix(m.key, "-ende") {
			a.pushToast(toastOK, i18n.T("Ein neues Bild vom Ende deines Helden hängt in den Hallen (H, dann S)"))
		} else {
			a.pushToast(toastOK, i18n.T("Ein neues Bild hängt in deinem Lebenslauf (L)"))
		}
		a.rpgSubmit()
	}
}

// rpgPicPrune: die ältesten Bilder weichen.
func (a *App) rpgPicPrune() {
	list, _ := filepath.Glob(filepath.Join(a.rpg.st.Dir(), rpgPicDir, "*.jpg"))
	if len(list) <= rpgPicKeep {
		return
	}
	age := map[string]time.Time{}
	for _, p := range list {
		if fi, err := os.Stat(p); err == nil {
			age[p] = fi.ModTime()
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return age[list[i]].Before(age[list[j]]) })
	for _, p := range list[:len(list)-rpgPicKeep] {
		if os.Remove(p) == nil {
			paint.Put("eigen/"+strings.TrimSuffix(filepath.Base(p), ".jpg"), nil)
		}
	}
}

// rpgPicDeath: Bild zum Ende eines Laufs vormerken.
func (a *App) rpgPicDeath(d game.Report) {
	if a.rpgPicsOn() && d.End == game.EndDeath && d.Run != "" {
		a.rpgPicAdd(rpgPicJob{key: view.DeathPicKey(d.Run), desc: view.DeathPicture(d)})
	}
}

// ---------------------------------------------------------------- Einstellen

// rpgImageLike: Namen, an denen man Bildmodelle erkennt.
var rpgImageLike = regexp.MustCompile(`(?i)image|flux|stable-?diffusion|sdxl|sd3|dall|imagen|z-?image|hidream|kolors|banana|bild`)

// rpgPicModels fragt die Modelle des Endpunkts ab.
func (a *App) rpgPicModels() tea.Cmd {
	cfg := a.rpgPicConfig()
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		list, err := llm.Models(ctx, cfg)
		var pics []string
		for _, m := range list {
			if rpgImageLike.MatchString(m) {
				pics = append(pics, m)
			}
		}
		if len(pics) > 0 {
			list = pics
		}
		return rpgPicModelsMsg{list: list, err: err}
	}
}

// rpgPicModelsReady wählt das nächste Modell der Liste.
func (a *App) rpgPicModelsReady(m rpgPicModelsMsg) {
	r := a.rpg
	if r == nil {
		return
	}
	t := &r.tell
	t.picErr = ""
	if m.err != nil {
		t.picErr = humanErr(m.err)
		return
	}
	if len(m.list) == 0 {
		t.picErr = i18n.T("Dort gibt es kein Modell.")
		return
	}
	t.ImageModel = m.list[(slices.Index(m.list, t.ImageModel)+1)%len(m.list)]
	a.rpgSaveTell()
}

// rpgPicKey: Tasten im Fenster „KI-Texte“ für die Bild-KI.
func (a *App) rpgPicKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	r := a.rpg
	d, t := r.tells, &r.tell
	if d.Typing {
		switch k.String() {
		case "esc":
			d.Typing = false
		case "enter":
			d.Typing = false
			u := strings.TrimRight(strings.TrimSpace(d.Input), "/")
			if u != "" && !strings.Contains(u, "://") {
				u = "http://" + u
			}
			if u != t.ImageURL {
				t.ImageURL, t.ImageModel = u, ""
				a.rpgSaveTell()
				return a.rpgPicModels(), true
			}
		case "backspace":
			if rs := []rune(d.Input); len(rs) > 0 {
				d.Input = string(rs[:len(rs)-1])
			}
		case "ctrl+u":
			d.Input = ""
		default:
			a.rpgPicType(k.Text)
		}
		return nil, true
	}
	if d.Sel != view.TellPics {
		return nil, false
	}
	switch k.String() {
	case "m":
		return a.rpgPicModels(), true
	case "a":
		d.Typing, d.Input = true, t.ImageURL
		return nil, true
	case "enter", "space":
		t.On[view.TellPics] = !t.On[view.TellPics]
		a.rpgSaveTell()
		if t.On[view.TellPics] && t.ImageModel == "" {
			return a.rpgPicModels(), true
		}
		return nil, true
	}
	return nil, false
}

// rpgPicType: Text in das Adressfeld.
func (a *App) rpgPicType(s string) {
	d := a.rpg.tells
	for _, c := range s {
		if c > ' ' && c != 0x7f && len(d.Input) < 200 {
			d.Input += string(c)
		}
	}
}
