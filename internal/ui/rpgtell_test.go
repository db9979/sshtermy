package ui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// tellServer: KI, die reply antwortet (leer: Fehler) und alle Anfragen merkt.
func tellServer(t *testing.T, a *App, reply *string) func() []string {
	t.Helper()
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, string(body))
		s := *reply
		mu.Unlock()
		if s == "" {
			http.Error(w, "kaputt", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": s}, "finish_reason": "stop"}}})
	}))
	t.Cleanup(srv.Close)
	if err := a.st.SetLLM(domain.LLMConfig{Provider: domain.ProviderOpenAI, BaseURL: srv.URL + "/v1", Model: "m", APIKey: "sk-x", Rules: "Hausregel: Server geheim42 nie anfassen"}); err != nil {
		t.Fatal(err)
	}
	return func() []string { mu.Lock(); defer mu.Unlock(); return got }
}

func (a *App) tellRun(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("keine Anfrage")
	}
	a.update(cmd())
}

// tellNPC: in einer Siedlung jemanden ansprechen, „Eigene Frage“ wählen.
func (a *App) tellNPC(t *testing.T) bool {
	t.Helper()
	g := a.rpg.g
	for _, p := range g.W.Places {
		if g.S.Pos = (game.Point{X: p.X, Y: p.Y}); g.InSettlement() {
			break
		}
	}
	g.S.Minute = 12 * 60
	a.rpgPress(t, "enter")
	if g.S.Town == nil {
		t.Fatal("nicht im Ort")
	}
	n := g.TownPlanNow().NPCs[0]
	g.S.Town.X, g.S.Town.Y = n.X, n.Y+1
	g.S.Town.NPC, g.S.Town.Say = 0, "greet"
	for i, o := range g.TalkOptions() {
		if o == "ask" {
			g.S.Town.Sel = i
			a.rpgPress(t, "enter")
			return true
		}
	}
	return false
}

// TestRPGTellOff: anfangs aus, dann geht nichts hinaus und die Leute haben
// nur ihre festen Antworten.
func TestRPGTellOff(t *testing.T) {
	a := rpgTestApp(t)
	reply := "Ja."
	got := tellServer(t, a, &reply)
	a.rpgPress(t, "alt+r")
	for i := range view.TellCount {
		if a.rpg.tell.On[i] {
			t.Error("anfangs an: ", i)
		}
	}
	a.rpg.g.S.Hero.Pal = &game.Pal{Kind: "schild", Name: "Bero", HP: 5}
	a.rpg.g.S.World.Nemesis = &game.Nemesis{Enemy: "wolf", Name: "Narbe", Rank: 1, Kills: 1, Last: "Ilsa"}
	if a.rpgTellTick() != nil || a.tellNPC(t) || a.rpgTellTick() != nil || len(got()) != 0 {
		t.Error("ausgeschaltet und trotzdem gefragt")
	}
}

// TestRPGTellNPC: Frage tippen (auch Buchstaben, die sonst Tasten sind),
// Antwort im Gespräch; gesendet werden nur Spieldaten.
func TestRPGTellNPC(t *testing.T) {
	a := rpgTestApp(t)
	reply := "<think>hm</think>„Im **Moor** haust etwas. Geh nicht allein.\x1b[31m“"
	got := tellServer(t, a, &reply)
	host, _ := os.Hostname()
	_, _ = a.st.UpsertConnection(domain.Connection{ID: "c1", Alias: "Produktivserver", Host: "geheim42.example"})
	a.rpgPress(t, "alt+r", "I")
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Freie Gespräche") || !strings.Contains(out, "127.0.0.1") {
		t.Errorf("Schalter:\n%s", out)
	}
	a.rpgPress(t, "enter", "esc")
	if !a.rpg.tell.On[view.TellNPC] {
		t.Fatal("nicht eingeschaltet")
	}
	a.rpgTellTick()
	if !a.tellNPC(t) || !a.rpg.g.Voice.Typing {
		t.Fatal("keine eigene Frage möglich")
	}
	turn := a.rpg.g.S.Turn
	for _, c := range "Was ist im Moor?" {
		a.update(tea.KeyPressMsg{Text: string(c), Code: c})
	}
	a.update(tea.PasteMsg{Content: " Sag\nschon"})
	if v := a.rpg.g.Voice; v.Input != "Was ist im Moor? Sagschon" || a.rpg.g.S.Turn != turn {
		t.Fatalf("Eingabe %q", v.Input)
	}
	_, cmd := a.updateKeyForTest("enter")
	if !a.rpg.g.Voice.Busy {
		t.Fatal("wartet nicht")
	}
	a.tellRun(t, cmd)
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Im Moor haust etwas") {
		t.Errorf("Antwort fehlt:\n%s", out)
	}
	if s := a.rpg.g.Voice.Answer; s != "Im Moor haust etwas. Geh nicht allein." && !strings.HasPrefix(s, "Im Moor haust etwas. Geh nicht allein.") || strings.Contains(s, "\x1b") {
		t.Errorf("Antwort %q", s)
	}
	reqs := strings.Join(got(), "\n")
	for _, s := range []string{"geheim42", "Produktivserver", "Hausregel", a.st.Dir, host} {
		if s != "" && strings.Contains(reqs, s) {
			t.Errorf("%q ging an die KI", s)
		}
	}
	if !strings.Contains(reqs, "Was ist im Moor?") || !strings.Contains(reqs, "Ilsa") {
		t.Errorf("Frage fehlt: %s", reqs)
	}
	// Schalter überlebt Neustart
	a.rpg.tell = rpgTell{}
	a.rpgLoadTell()
	if !a.rpg.tell.On[view.TellNPC] {
		t.Error("Schalter vergessen")
	}
}

// TestRPGTellBroken: antwortet die KI nicht, bleibt ein fester Text, und
// eine späte Antwort landet nicht im nächsten Gespräch.
func TestRPGTellBroken(t *testing.T) {
	a := rpgTestApp(t)
	reply := ""
	tellServer(t, a, &reply)
	a.rpgPress(t, "alt+r")
	a.rpg.tell.On = [view.TellCount]bool{true, true, true, true}
	a.rpgTellTick()
	a.tellNPC(t)
	a.rpgAskType("Hallo?")
	_, cmd := a.updateKeyForTest("enter")
	a.tellRun(t, cmd)
	if out := view.SayText(a.rpg.g); !strings.Contains(out, "keine Antwort") {
		t.Errorf("fester Text fehlt: %q", out)
	}
	_, seq, _ := func() (string, int, bool) {
		a.rpg.g.Voice.Typing, a.rpg.g.Voice.Input = true, "Und?"
		return a.rpg.g.Asked()
	}()
	a.rpg.g.Voice = game.Voice{On: true}
	a.rpgTellReady(rpgTellMsg{kind: view.TellNPC, seq: seq, q: "Und?", text: "zu spät"})
	if a.rpg.g.Voice.Answer != "" {
		t.Error("späte Antwort eingesetzt")
	}
}

// TestRPGTellVoices: Gefährte, Erzfeind und Saga.
func TestRPGTellVoices(t *testing.T) {
	a := rpgTestApp(t)
	reply := "Das war knapp."
	tellServer(t, a, &reply)
	a.rpgPress(t, "alt+r")
	a.rpg.tell.On = [view.TellCount]bool{false, true, true, true}
	g := a.rpg.g
	g.S.Hero.Pal = &game.Pal{Kind: "schild", Name: "Bero", HP: 5}
	if a.rpgTellTick() != nil {
		t.Error("redet beim Laden")
	}
	g.S.Hero.Stats.Kills++
	a.tellRun(t, a.rpgTellTick())
	if e := g.S.Log[len(g.S.Log)-1]; e.Kind != game.EvPalSay || e.Arg2 != "Das war knapp." {
		t.Errorf("Gefährte: %+v", e)
	}
	g.S.Hero.Stats.Kills++
	if a.rpgTellTick() != nil {
		t.Error("Gefährte redet ohne Pause")
	}
	g.S.World.Nemesis = &game.Nemesis{Enemy: "wolf", Name: "Narbe", Rank: 1, Kills: 1, Last: "Ilsa"}
	a.tellRun(t, a.rpgTellTick())
	if g.S.World.Nemesis.Taunt != "Das war knapp." {
		t.Error("Erzfeind schweigt")
	}
	// Saga: beendeter Lauf, Hallen, Bildschirm
	reply = "Es war einmal.\n\nUnd dann nicht mehr."
	d := game.Report{Run: "r1", End: game.EndRetire, Name: "Ilsa", Race: "mensch", Class: "krieger", Level: 4, Day: 9, At: time.Now()}
	if err := rpgToHalls(a.rpg.st, []game.Report{d}); err != nil {
		t.Fatal(err)
	}
	a.tellRun(t, a.rpgSagaStart(d))
	a.rpgPress(t, "H", "S")
	if a.rpg.saga == nil || a.rpg.saga.R.Saga != "Es war einmal.\n\nUnd dann nicht mehr." {
		t.Fatalf("Saga: %+v", a.rpg.saga)
	}
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Und dann nicht mehr.") {
		t.Errorf("Ansicht:\n%s", out)
	}
	a.rpgPress(t, "esc")
	if a.rpg.saga != nil || a.rpg.halls == nil {
		t.Error("Esc führt nicht zurück in die Hallen")
	}
}

func TestRPGTellClean(t *testing.T) {
	long := strings.Repeat("Ein Satz mit Salz. ", 60)
	if s := rpgTellClean(long, 100, false); len([]rune(s)) > 100 || !strings.HasSuffix(s, ".") {
		t.Errorf("%q", s)
	}
	if s := rpgTellClean("## Titel\nText", 100, false); strings.Contains(s, "#") || strings.Contains(s, "\n") {
		t.Errorf("%q", s)
	}
}

func (a *App) updateKeyForTest(key string) (tea.Model, tea.Cmd) { return a.update(keyMsg(key)) }
