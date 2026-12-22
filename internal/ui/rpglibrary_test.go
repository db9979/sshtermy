package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpglink"
)

// runAll führt alles aus, was cmd anstößt, auch gebündelt.
func (a *App) runAll(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch m := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range m {
			a.runAll(c)
		}
	case rpgLibraryMsg:
		a.update(m)
	}
}

func (a *App) runKey(k string) {
	_, cmd := a.update(keyMsg(k))
	a.runAll(cmd)
}

// TestRPGLibrary: Datei und Code hin und zurück, Wertung, Weiterbauen; nichts
// Eigenes geht dabei verloren.
func TestRPGLibrary(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.Mkdir(filepath.Join(home, "Downloads"), 0o700); err != nil {
		t.Fatal(err)
	}
	a := forgeApp(t)
	a.rpg.edit.A.Title, a.rpg.edit.A.Author = "Eisland ../ä", "Mara"
	a.rpgPress(t, "esc")
	f := a.rpg.forge
	mine := f.Item().A.ID
	a.rpgPress(t, "right", "t")
	if f.Item().A.Cover == "" || f.Mode != view.ForgeShare {
		t.Fatal("Titelbild oder Teilen geht nicht")
	}
	a.runKey("enter")
	a.runKey("enter")
	files, _ := filepath.Glob(filepath.Join(home, "Downloads", "*"))
	if len(files) != 2 || filepath.Base(files[0]) != "Eisland-..-ae-2.deimelis" && filepath.Base(files[1]) != "Eisland-..-ae.deimelis" {
		t.Fatalf("%q %q", files, f.Err)
	}
	code := adventure.Code(must(f.Item().A.Encode()))
	// das eigene kommt zurück: schon da
	a.rpgPress(t, "esc")
	a.runAll(a.rpgForgePaste(`"` + files[0] + `"`))
	if len(f.List) != 1 || f.Err == "" || f.Mode != view.ForgeFetch {
		t.Fatalf("%d Abenteuer, %q", len(f.List), f.Err)
	}
	// andere Fassung des eigenen: beide bleiben
	a.rpgPress(t, "esc", "right")
	a.runAll(a.rpgForgePaste("Hier!\n" + code[:90] + "\n" + code[90:]))
	if len(f.List) != 2 || f.Item().A.ID == mine || !f.Item().Book.Got || f.Mode != view.ForgeList {
		t.Fatalf("%d Abenteuer, %q", len(f.List), f.Err)
	}
	got := f.Item().A.ID
	a.rpgPress(t, "right", "right", "right", "left")
	if a.rpgLibrary().Book(got).Stars != 2 || !strings.Contains(ansi.Strip(a.View().Content), "●●○○○") {
		t.Error("Wertung fehlt")
	}
	// weiterbauen: Kopie, der Urheber bleibt genannt
	a.rpgPress(t, "w")
	e := a.rpg.edit
	if e == nil || e.A.ID == got || len(e.A.Origins) != 1 || e.A.Origins[0] != "Mara" || e.A.Author != "Mara" {
		t.Fatalf("%+v", a.rpg.edit)
	}
	a.rpgPress(t, "esc")
	if f = a.rpg.forge; len(f.List) != 3 || f.Item().Book.Got || !strings.Contains(ansi.Strip(a.View().Content), "Nach einer Vorlage von Mara") {
		t.Error("Kopie nicht in der Bibliothek")
	}
	// Unsinn
	for _, in := range []string{"Hallo", home, code[:len(code)/2], "DEIMELIS-ABENTEUER1:"} {
		f.Err = ""
		a.runAll(a.rpgForgePaste(in))
		if f.Err == "" || len(f.List) != 3 {
			t.Errorf("%.20q angenommen", in)
		}
	}
	a.rpgPress(t, "esc", "d", "d")
	if len(f.List) != 2 || a.rpgLibrary().Book(got).Stars != 2 {
		t.Error("falsches gelöscht")
	}
	a.rpg.lib = nil // neu gestartet
	if lib := a.rpgLibrary(); lib.Book(got).Stars != 2 || lib.Name != "Mara" {
		t.Errorf("nicht gemerkt: %+v", lib)
	}
}

// TestRPGLibraryRuns: Läufe aus eigenen Abenteuern stehen in deren
// Bestenliste und nie in den Hallen.
func TestRPGLibraryRuns(t *testing.T) {
	a := forgeApp(t)
	a.rpgPress(t, "esc")
	id := a.rpg.forge.Item().A.ID
	halls := len(rpgHalls(a.rpg.st))
	a.rpgPress(t, "enter", "enter", "enter")
	g := a.rpg.g
	if g == nil || g.S.Module == nil {
		t.Fatal("Abenteuer läuft nicht")
	}
	g.S.HallPending = []game.Report{{Name: "Ilsa", Class: "magier", Level: 7, Day: 21, End: game.EndVictory, Module: id}}
	a.rpgAfterTurn()
	b := a.rpgLibrary().Book(id)
	if b.Won != 1 || len(b.Runs) != 1 || b.Runs[0].Hero != "Ilsa" || len(rpgHalls(a.rpg.st)) != halls || len(g.S.HallPending) != 0 {
		t.Fatalf("%+v", b)
	}
	a.rpgOpenForge(id)
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "Bestenliste") || !strings.Contains(v, "Ilsa") || !strings.Contains(v, "Sieg an Tag 21") {
		t.Errorf("Bestenliste fehlt:\n%s", v)
	}
}

// TestRPGLibraryRound: ein Mitspieler findet, holt und bewertet, was in der
// Runde liegt.
func TestRPGLibraryRound(t *testing.T) {
	dir := t.TempDir()
	a := forgeApp(t)
	a.rpgPress(t, "esc", "t", "down", "down")
	a.runKey("enter")
	if a.rpg.forge.Err == "" {
		t.Error("ohne Runde geteilt")
	}
	rd, err := rpglink.New("", "Mara")
	if err != nil {
		t.Fatal(err)
	}
	rd.Loc = dir
	b := rpgTestApp(t)
	b.rpgPress(t, "alt+r", ".")
	rb, _ := rpglink.New(rd.Code, "Jonas")
	rb.Loc = dir
	a.rpg.round, b.rpg.round = rd, rb
	abgleich := func() {
		for _, x := range []*App{a, b, a, b} {
			out, err := rpglink.Sync(t.Context(), *x.rpg.round, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			x.rpg.round.Adopt(out)
		}
	}
	abgleich()
	id := a.rpg.forge.Item().A.ID
	a.rpgOpenForge(id)
	a.rpgPress(t, "t", "down", "down")
	a.runKey("enter")
	if f := a.rpg.forge; f.Err != "" || !f.Item().Book.Shared || len(f.Acts()) != 4 {
		t.Fatalf("nicht geteilt: %q", f.Err)
	}
	b.rpgOpenForge("")
	b.runKey("h")
	f := b.rpg.forge
	if len(f.Offers) != 1 || f.Offers[0].By != "Mara" {
		t.Fatalf("%+v %q", f.Offers, f.Err)
	}
	b.rpgPress(t, "down", "enter")
	if !f.Offers[0].Have || len(f.List) != 1 || f.List[0].Book.From != "Mara" {
		t.Fatalf("nicht geholt: %q", f.Err)
	}
	b.rpgPress(t, "esc", "right", "right", "right", "right")
	b.rpgLibrary().Add(id, adventure.Run{Hero: "Bero", Level: 5, Day: 9, Won: true, At: time.Now()})
	b.rpgShareRound()
	abgleich()
	a.rpgOpenForge(id)
	if x := a.rpg.forge.Item(); x.Votes != 1 || x.Stars != 4 || len(x.Table) != 1 || x.Table[0].Player != "Jonas" {
		t.Errorf("Wertung kommt nicht an: %+v", x)
	}
	a.rpgPress(t, "t", "down", "down", "down")
	a.runKey("enter")
	b.runKey("h")
	if len(f.Offers) != 0 || a.rpg.forge.Item().Book.Shared {
		t.Error("nicht zurückgenommen")
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
