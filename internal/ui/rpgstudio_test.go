package ui

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// blobPNG: roter Fleck auf hellgrauem Grund.
func blobPNG(t *testing.T) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 200, 240))
	for y := range 240 {
		for x := range 200 {
			c := color.NRGBA{200, 200, 200, 255}
			if x > 60 && x < 140 && y > 40 && y < 220 {
				c = color.NRGBA{180, 20, 20, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// studioOpen: Malstube mit offenem Bild name.
func studioOpen(t *testing.T, a *App, name string) *view.Studio {
	t.Helper()
	a.rpgPress(t, "ctrl+b")
	c := a.rpg.studio
	if c == nil {
		t.Fatal("Strg+B öffnet nichts")
	}
	for c.Group = range view.StudioGroups() {
		for i, n := range c.List() {
			if n == name {
				c.Sel = i
				a.rpgPress(t, "enter")
				if c.Open != name {
					t.Fatal("Bild geht nicht auf")
				}
				return c
			}
		}
	}
	t.Fatal(name, " fehlt in der Malstube")
	return nil
}

// TestRPGStudio: ein Wunsch wird zweimal gemalt, das neue Bild gilt im Spiel
// auch nach dem Neustart, das Original kommt zurück, und hinaus geht nur die
// Bildbeschreibung.
func TestRPGStudio(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	a := rpgTestApp(t)
	reply := "red coat"
	tellServer(t, a, &reply)
	var calls []picCall
	addr := picServer(t, &calls, blobPNG(t))
	a.rpgPress(t, "alt+r")
	const name = "frei/held/zwerg_magier"
	t.Cleanup(func() { paint.Swap(name, "") })
	c := studioOpen(t, a, name)
	a.rpgPress(t, "m")
	if c.Wish().Want != 0 || len(calls) != 0 {
		t.Fatal("malt ohne Bild-KI")
	}
	a.rpg.tell.ImageURL, a.rpg.tell.ImageModel = addr, "qwen-image-2.1"
	a.rpgPress(t, "enter") // „Soll eine Frau sein“
	for c.Row != c.Rows()-1 {
		a.rpgPress(t, "down")
	}
	a.rpgPress(t, "enter")
	for _, k := range "roter mantel" {
		a.rpgPress(t, string(k))
	}
	a.rpgPress(t, "enter")
	if c.Wish().Text != "roter mantel" {
		t.Fatalf("Wunsch: %q", c.Wish().Text)
	}
	_, cmd := a.update(keyMsg("m"))
	a.tellRun(t, cmd)
	a.tellRun(t, a.rpgPicTick())
	if len(calls) != 2 || a.rpg.painting != "" {
		t.Fatalf("Anfragen: %d", len(calls))
	}
	b := calls[0].body
	if !strings.Contains(b, "red coat") || !strings.Contains(b, " a woman,") || strings.Contains(b, "beard") || strings.Contains(b, a.rpg.g.S.Hero.Name) {
		t.Errorf("Beschreibung: %s", b)
	}
	w := c.Wish()
	if len(w.Takes) != 2 || w.Want != 0 || w.Err != "" || paint.Swapped(name) {
		t.Fatalf("nach dem Malen: %+v", w)
	}
	if x, y := paint.Size(view.StudioTake(name, 1)); x < 70 || x > 90 || y < 170 || y > 190 {
		t.Errorf("nicht freigestellt: %d × %d", x, y)
	}
	a.rpgPress(t, "right", "n")
	if !paint.Swapped(name) || w.Used == 0 {
		t.Fatal("nicht übernommen")
	}
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "im Spiel") {
		t.Errorf("Ansicht:\n%s", out)
	}
	// ausgeben
	a.rpgPress(t, "esc", "x")
	zips, _ := filepath.Glob(filepath.Join(home, "*.zip"))
	if len(zips) != 1 {
		t.Fatalf("Zip: %v, %s", zips, c.Note)
	}
	z, err := zip.OpenReader(zips[0])
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 2 || z.File[0].Name != name+".png" {
		t.Errorf("im Zip: %+v", z.File[0].Name)
	}
	// Neustart
	paint.Swap(name, "")
	a.rpgLoadStudio()
	if !paint.Swapped(name) || a.rpg.wishes[name].Text != "roter mantel" {
		t.Fatal("nach dem Neustart vergessen")
	}
	a.rpg.studio = nil
	studioOpen(t, a, name)
	a.rpgPress(t, "o")
	if paint.Swapped(name) || a.rpg.wishes[name].Used != 0 {
		t.Fatal("Original kommt nicht zurück")
	}
	// Noch einmal: die alten Fassungen weichen
	_, cmd = a.update(keyMsg("m"))
	a.tellRun(t, cmd)
	a.tellRun(t, a.rpgPicTick())
	if l := a.rpg.wishes[name].Takes; len(l) != 2 || l[0] != 3 {
		t.Errorf("Fassungen: %v", l)
	}
	if _, err := os.Stat(a.rpgStudioPath(name, 1)); err == nil {
		t.Error("alte Fassung liegt noch da")
	}
}

// TestRPGStudioBad: kein Bild als Antwort, dann steht der Fehler am Wunsch
// und das alte Bild bleibt.
func TestRPGStudioBad(t *testing.T) {
	a := rpgTestApp(t)
	var calls []picCall
	addr := picServer(t, &calls, []byte("kein bild"))
	a.rpgPress(t, "alt+r")
	a.rpg.tell.ImageURL, a.rpg.tell.ImageModel = addr, "qwen-image-2.1"
	c := studioOpen(t, a, "gegner/wolf")
	_, cmd := a.update(keyMsg("m"))
	a.tellRun(t, cmd)
	if w := c.Wish(); w.Err == "" || w.Want != 0 || len(w.Takes) != 0 || paint.Swapped("gegner/wolf") {
		t.Fatalf("%+v", w)
	}
	if a.rpgPicTick() != nil {
		t.Error("versucht es von selbst weiter")
	}
}

// TestRPGStudioSizes: Übersicht und Bild passen in jedes Fenster und jede
// Sprache, jede Gruppe ist gefüllt.
func TestRPGStudioSizes(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	t.Cleanup(func() { i18n.Set("de") })
	for _, lang := range []string{"de", "en"} {
		i18n.Set(lang)
		for _, s := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
			a.w, a.h = s[0], s[1]
			c := studioOpen(t, a, "gegner/wolf")
			for range 2 {
				for i, l := range strings.Split(a.View().Content, "\n") {
					if n := ansi.StringWidth(l); n > a.w {
						t.Fatalf("%v %s: Zeile %d ist %d breit", s, lang, i, n)
					}
				}
				a.rpgPress(t, "esc")
			}
			for g := 1; g < view.StudioGroups()-1; g++ {
				if c.Group = g; len(c.List()) == 0 {
					t.Errorf("Gruppe %d ist leer", g)
				}
			}
			a.rpg.studio = nil
		}
	}
}
