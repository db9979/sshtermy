package rpglink

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
	"github.com/db9979/sshtermy/internal/syncx"
)

// TestTales: Abenteuer gehen über den Ordner, stören den Abgleich der Runde
// nicht, stehen dort nicht lesbar und lassen sich zurücknehmen.
func TestTales(t *testing.T) {
	a, b := pair(t)
	dir := t.TempDir()
	a.Loc, b.Loc = dir, dir
	a, b = sync(t, a), sync(t, b)
	a = sync(t, a)
	s, err := seed.Parse("eiche-zwerg-137-blitz")
	if err != nil {
		t.Fatal(err)
	}
	w, err := world.Generate(context.Background(), s.Value(), world.Small)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, id := range []string{"abenteuer-1", "abenteuer-2"} {
		adv := &adventure.Adventure{ID: id, Title: "Eisland", Author: "Mara", Land: adventure.FromWorld(s, w)}
		data, err := adv.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if err := ShareTale(ctx, a, id, data); err != nil {
			t.Fatal(err)
		}
	}
	list, err := Tales(ctx, b)
	if err != nil || len(list) != 2 || list[0].By != "Mara" || list[0].A.Title != "Eisland" {
		t.Fatalf("%+v %v", list, err)
	}
	if own, _ := Tales(ctx, a); len(own) != 0 {
		t.Error("eigene Abenteuer angeboten")
	}
	if b = sync(t, b); len(b.Friends) != 1 {
		t.Error("Abgleich gestört")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*", "*"))
	if len(files) != 4 {
		t.Fatal(files)
	}
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		if strings.Contains(string(raw)+f[len(dir):], "Eisland") || strings.Contains(f[len(dir):], "abenteuer-") {
			t.Error("steht lesbar im Ordner")
		}
	}
	// ein Abenteuer, das unter falscher Kennung liegt, zählt nicht
	st, k, _ := place(&a)
	if err := syncx.PutTale(ctx, st, k, a.Me.ID+"/abenteuer-9", list[0].Data); err != nil {
		t.Fatal(err)
	}
	if err := DropTale(ctx, a, "abenteuer-1"); err != nil {
		t.Fatal(err)
	}
	if list, _ = Tales(ctx, b); len(list) != 1 || list[0].A.ID != "abenteuer-2" {
		t.Errorf("%+v", list)
	}
	c, _ := pair(t)
	c.Loc = dir
	if list, err := Tales(ctx, c); err != nil || len(list) != 0 {
		t.Error("fremde Runde liest mit")
	}
}
