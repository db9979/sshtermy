package rpglink

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/syncx"
)

var t0 = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func shade(id string, min int) game.Shade {
	return game.Shade{ID: id, Name: "Ilsa", Race: "elf", Class: "magier", Level: 4, End: game.EndDeath, Cause: "kampf", Day: 3, At: t0.Add(time.Duration(min) * time.Minute)}
}

func pair(t *testing.T) (round.Round, round.Round) {
	t.Helper()
	a, err := New("", "Mara")
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(strings.ToLower(strings.ReplaceAll(a.Code, "-", " ")), "Jonas")
	if err != nil || b.Key != a.Key || b.Me.ID == a.Me.ID {
		t.Fatal("Beitritt", err)
	}
	return *a, *b
}

func sync(t *testing.T, r round.Round) round.Round {
	t.Helper()
	out, err := Sync(context.Background(), r, t0)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func parcel(id, to string) round.Parcel {
	return round.Parcel{ID: id, To: to, Item: game.Item{Base: "langschwert", Rar: content.RarUncommon, Lvl: 3}, At: t0}
}

// TestFolder: Geister, Steine, Pakete und Tagesläufe gehen über den Ordner,
// ein geöffnetes Paket kommt nie zweimal, und nichts Lesbares liegt dort.
func TestFolder(t *testing.T) {
	a, b := pair(t)
	dir := t.TempDir()
	a.Loc, b.Loc = dir, dir
	a.Me.At = t0
	a.Me.Shades = []game.Shade{shade("s1", 1)}
	a.Me.Notes = []game.Note{{ID: "n1", Text: "Hier wohnt ein Bär", At: t0}}
	a.Me.Parcels = []round.Parcel{parcel("p1", b.Me.ID)}
	a.Me.Daily = []round.Result{{Date: "2026-12-22", Score: 700, End: game.EndDaily, Day: 6, Level: 6, At: t0}}
	a = sync(t, a)
	b = sync(t, b)
	if len(b.Friends) != 1 || b.Friends[0].Name != "Mara" || len(b.Shades()) != 1 || b.Shades()[0].Player != "Mara" || len(b.Notes()) != 1 {
		t.Fatalf("b sieht: %+v", b.Friends)
	}
	if rs := game.DailyRanks(b.Reports(), "2026-12-22"); len(rs) != 1 || rs[0].Score != 700 || rs[0].Player != "Mara" {
		t.Errorf("Bestenliste %+v", rs)
	}
	in := b.Incoming()
	if len(in) != 1 || in[0].From != "Mara" {
		t.Fatalf("Paket %+v", in)
	}
	b.Me.Got, b.Me.Read, b.Me.At = append(b.Me.Got, in[0].ID), []string{"s1", "n1"}, t0.Add(time.Minute)
	b = sync(t, b)
	if len(b.Incoming()) != 0 || len(b.Shades()) != 0 || len(b.Notes()) != 0 {
		t.Error("Erledigtes kommt wieder")
	}
	a = sync(t, a)
	if len(a.Me.Parcels) != 0 || a.Readers("n1") != 1 {
		t.Errorf("Quittung fehlt: %+v", a.Me.Parcels)
	}
	a = sync(t, a)
	files, _ := filepath.Glob(filepath.Join(dir, "*", "*"))
	if len(files) != 2 {
		t.Fatal(files)
	}
	before, _ := os.Stat(files[0])
	a = sync(t, a)
	b = sync(t, b)
	if after, _ := os.Stat(files[0]); !after.ModTime().Equal(before.ModTime()) {
		t.Error("ohne Änderung neu geschrieben")
	}
	host, _ := os.Hostname() // sehr kurze Namen („vm“) stehen zufällig im Geheimtext
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		for _, s := range []string{"Mara", "Jonas", "Ilsa", "Bär", host} {
			if len(s) > 2 && strings.Contains(string(raw)+f[len(dir):], s) {
				t.Errorf("%q steht lesbar im Ordner", s)
			}
		}
	}
	// fremde Runde und Müll im selben Ordner stören nicht
	c, d := pair(t)
	c.Loc = dir
	_ = d
	_ = os.WriteFile(filepath.Join(filepath.Dir(files[0]), "d-20000101-0123456789abcdef01234567"+filepath.Ext(files[0])), []byte("kaputt"), 0o600)
	if c = sync(t, c); len(c.Friends) != 0 {
		t.Error("fremde Runde gelesen")
	}
	if b = sync(t, b); len(b.Friends) != 1 {
		t.Error("fremde Runde stört")
	}
	// zweiter Rechner derselben Person
	a2, _ := New(a.Code, "mara ")
	a2.Loc = dir
	if got := sync(t, *a2); got.Me.ID != a.Me.ID || len(got.Me.Shades) != 1 || len(got.Friends) != 1 {
		t.Errorf("zweiter Rechner: %+v", got.Me)
	}
}

func TestBottle(t *testing.T) {
	a, b := pair(t)
	for i := range 12 {
		a.Me.Shades = append(a.Me.Shades, shade("s"+string(rune('a'+i)), i))
	}
	a.Me.Notes = []game.Note{{ID: "n1", Text: "Grüße aus dem Unland", At: t0}}
	a.Me.Parcels = []round.Parcel{parcel("p1", b.Me.ID)}
	s, err := Bottle(&a)
	if err != nil || len(s) > 2000 {
		t.Fatalf("%d Zeichen, %v", len(s), err)
	}
	t.Logf("Flaschenpost: %d Zeichen", len(s))
	broken := "Hallo!\n> " + s[:200] + "\n" + s[200:]
	if who, err := Uncork(&b, broken); err != nil || who != "Mara" || len(b.Shades()) != 3 || len(b.Incoming()) != 1 {
		t.Fatalf("%q %v", who, err)
	}
	c, _ := pair(t)
	other := "A" // steht dort zufällig schon ein A, muss es etwas anderes sein
	if s[50] == 'A' {
		other = "B"
	}
	for _, x := range []string{"", "Hallo", s[:len(s)-4], s[:50] + other + s[51:]} {
		if _, err := Uncork(&b, x); err == nil {
			t.Errorf("%.20q angenommen", x)
		}
	}
	if _, err := Uncork(&c, s); err == nil {
		t.Error("fremde Runde öffnet die Flasche")
	}
}

// TestHostile: eine Datei eines böswilligen Mitspielers schadet nicht.
func TestHostile(t *testing.T) {
	a, b := pair(t)
	dir := t.TempDir()
	b.Loc = dir
	bad := round.Member{ID: a.Me.ID, Name: "\x1b[31mMara\u202e\n\n\n" + strings.Repeat("x", 500), Trophies: 1 << 30, At: t0}
	bad.Shades = []game.Shade{{ID: "x", Name: "\x07Bö\x1b]0;x\x07", Race: "elf", Class: "magier", Level: 3}, {ID: "y", Name: "z", Race: "gott", Class: "magier", Level: 3}, {ID: "z", Name: "z", Race: "elf", Class: "magier", Level: 999}}
	bad.Notes = []game.Note{{ID: "n", Text: strings.Repeat("ä\u0301", 4000)}}
	it := game.Item{Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 3}
	bad.Parcels = []round.Parcel{{ID: "p", To: b.Me.ID, Item: it}, {ID: "q", To: b.Me.ID, Item: game.Item{Base: "gibtsnicht"}}}
	bad.Daily = []round.Result{{Date: "../../x", Score: 5}, {Date: "2026-12-22", Score: 1 << 40}}
	for range 5000 {
		bad.Got = append(bad.Got, "g")
	}
	data, _ := json.Marshal(bad)
	k, _ := syncx.ParseKey(a.Key)
	st, _ := Open(dir)
	if err := syncx.PutGame(context.Background(), st, k, a.Me.ID, data, ""); err != nil {
		t.Fatal(err)
	}
	b = sync(t, b)
	if len(b.Friends) != 1 {
		t.Fatal("Mitspieler fehlt")
	}
	f := b.Friends[0]
	if strings.ContainsAny(f.Name, "\x1b\n\u202e") || len([]rune(f.Name)) > round.NameLen || len(f.Shades) != 1 || strings.ContainsAny(f.Shades[0].Name, "\x1b\x07") {
		t.Errorf("Namen: %q %+v", f.Name, f.Shades)
	}
	if len([]rune(f.Notes[0].Text)) > round.TextLen || len(f.Parcels) != 0 || len(f.Daily) != 1 || f.Daily[0].Score > 99999 || len(f.Got) > 200 || f.Trophies > 999 {
		t.Errorf("Grenzen: %+v", f)
	}
}

func TestCode(t *testing.T) {
	for _, bad := range []string{"", "K7QF", "K7QF-3MWA-9XTC-R2HO", "K7QF-3MWA-9XTC-R2HDD"} {
		if _, err := round.NormCode(bad); err == nil {
			t.Errorf("%q angenommen", bad)
		}
	}
	if a, b := round.NewCode(), round.NewCode(); a == b {
		t.Error("gleicher Code")
	}
	if got := HideLoc("https://ich:geheim@nas.example/dav/"); strings.Contains(got, "geheim") || !strings.Contains(got, "ich@") {
		t.Error(got)
	}
}
