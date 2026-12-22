package ui

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

type picCall struct{ path, auth, body string }

// picServer: Bild-KI mit zwei Modellen; pic ist die Antwort.
func picServer(t *testing.T, calls *[]picCall, pic []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*calls = append(*calls, picCall{r.URL.Path, r.Header.Get("Authorization"), string(body)})
		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			_, _ = io.WriteString(w, `{"data":[{"id":"plauder-7b"},{"id":"qwen-image-2.1"},{"id":"flux-klein"}]}`)
		case strings.HasSuffix(r.URL.Path, "/images/generations"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]string{"b64_json": base64.StdEncoding.EncodeToString(pic)}}})
		default:
			http.Error(w, "nein", http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/v1"
}

func somePNG(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 160, 96))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestRPGPics: Adresse eintippen, Modell wählen, ein Sieg wird gemalt und
// hängt im Lebenslauf; der Schlüssel der Text-KI bleibt zu Hause.
func TestRPGPics(t *testing.T) {
	a := rpgTestApp(t)
	reply := ""
	tellServer(t, a, &reply)
	var calls []picCall
	addr := picServer(t, &calls, somePNG(t))
	a.rpgPress(t, "alt+r")
	life := func(turn uint64) {
		h := &a.rpg.g.S.Hero
		h.Life = append(h.Life, game.Entry{Turn: turn, Minute: a.rpg.g.S.Minute, Kind: game.EvBossDown, Arg: "rattenkoenig", Arg2: "Gruft"})
	}
	a.rpgPicTick()
	life(a.rpg.g.S.Turn + 5)
	if a.rpgPicTick() != nil || len(calls) != 0 {
		t.Fatal("ausgeschaltet und trotzdem gemalt")
	}
	a.rpgPress(t, "I")
	for range view.TellPics {
		a.rpgPress(t, "down")
	}
	a.rpgPress(t, "a")
	a.update(tea.PasteMsg{Content: strings.TrimPrefix(addr, "http://") + "\n"})
	cmd, _ := a.rpgPicKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	a.tellRun(t, cmd)
	if m := a.rpg.tell.ImageModel; m != "flux-klein" || a.rpg.tell.ImageURL != addr {
		t.Fatalf("Modell %q, Adresse %q", m, a.rpg.tell.ImageURL)
	}
	cmd, _ = a.rpgPicKey(tea.KeyPressMsg{Text: "m", Code: 'm'})
	a.tellRun(t, cmd)
	if m := a.rpg.tell.ImageModel; m != "qwen-image-2.1" {
		t.Fatalf("anderes Modell: %q", m)
	}
	a.rpgPress(t, "enter")
	if out := ansi.Strip(a.View().Content); !a.rpg.tell.On[view.TellPics] || !strings.Contains(out, "qwen-image-2.1") {
		t.Fatalf("nicht an:\n%s", out)
	}
	a.rpgPress(t, "esc")
	calls = nil
	life(a.rpg.g.S.Turn + 9)
	h := &a.rpg.g.S.Hero
	key := view.EventPicKey(h.Run, h.Life[len(h.Life)-1])
	t.Cleanup(func() { paint.Put("eigen/"+key, nil) })
	a.tellRun(t, a.rpgPicTick())
	if len(calls) != 1 || calls[0].auth != "" || !strings.Contains(calls[0].body, "giant") && !strings.Contains(calls[0].body, "rat king") {
		t.Fatalf("Anfragen: %+v", calls)
	}
	if strings.Contains(calls[0].body, h.Name) {
		t.Error("Name des Helden steht in der Beschreibung")
	}
	if !paint.Has("eigen/"+key) || a.rpg.tell.busy[view.TellPics] {
		t.Fatal("Bild fehlt: ", a.rpg.tell.picErr)
	}
	if _, err := os.Stat(a.rpgPicPath(key)); err != nil {
		t.Error(err)
	}
	if a.rpgPicTick() != nil {
		t.Error("malt dasselbe noch einmal")
	}
	a.rpgPress(t, "L")
	if out := a.View().Content; !strings.Contains(ansi.Strip(out), "Lebenslauf") {
		t.Error("kein Lebenslauf")
	}
}

// TestRPGPicBad: was kein Bild ist, kommt nicht auf die Platte, und der
// Datenschutz-Schalter „keine KI“ gilt auch hier.
func TestRPGPicBad(t *testing.T) {
	a := rpgTestApp(t)
	var calls []picCall
	addr := picServer(t, &calls, []byte("#!/bin/sh\nrm -rf /"))
	a.rpgPress(t, "alt+r")
	tl := &a.rpg.tell
	tl.ImageURL, tl.ImageModel, tl.On[view.TellPics] = addr, "x", true
	a.rpgPicDeath(game.Report{Run: "r1", End: game.EndDeath, Race: "elf", Class: "magier"})
	a.tellRun(t, a.rpgPicNext())
	if paint.Has("eigen/r1-ende") || tl.picErr == "" {
		t.Error("Unsinn angenommen")
	}
	if err := a.st.SetLLM(domain.LLMConfig{Privacy: "aus"}); err != nil {
		t.Fatal(err)
	}
	a.rpgPicDeath(game.Report{Run: "r2", End: game.EndDeath})
	if a.rpgPicNext() != nil {
		t.Error("malt trotz „keine KI“")
	}
}
