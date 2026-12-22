package rpglink

import (
	"context"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/syncx"
)

// Eigene Abenteuer in der Runde: je Abenteuer eine verschlüsselte Datei neben
// den Dateien der Mitspieler. Geholt wird nur, wenn jemand nachsieht.

// maxTales: so viele Abenteuer liest dieser Rechner aus einer Ablage.
const maxTales = 60

// Tale: ein Abenteuer, das in der Runde liegt.
type Tale struct {
	By   string // Mitspieler (leer: ich)
	A    *adventure.Adventure
	Data []byte
}

func taleID(r *round.Round, id string) string { return r.Me.ID + "/" + id }

// ShareTale legt ein Abenteuer in die Runde oder ersetzt die alte Fassung.
func ShareTale(ctx context.Context, r round.Round, id string, data []byte) error {
	st, k, err := place(&r)
	if err != nil {
		return err
	}
	return syncx.PutTale(ctx, st, k, taleID(&r, id), data)
}

// DropTale nimmt es wieder heraus.
func DropTale(ctx context.Context, r round.Round, id string) error {
	st, k, err := place(&r)
	if err != nil {
		return err
	}
	return st.Remove(ctx, syncx.TaleName(k, taleID(&r, id)))
}

// Tales: was die anderen hineingelegt haben. Unlesbares wird übergangen.
func Tales(ctx context.Context, r round.Round) ([]Tale, error) {
	st, k, err := place(&r)
	if err != nil {
		return nil, err
	}
	items, err := syncx.Tales(ctx, st, k, maxTales, adventure.MaxFile)
	if err != nil {
		return nil, err
	}
	var out []Tale
	for _, it := range items {
		who, id, ok := strings.Cut(it.ID, "/")
		if !ok || who == r.Me.ID {
			continue
		}
		f, known := r.Friend(who)
		if !known {
			continue
		}
		if a, err := adventure.Decode(it.Data); err == nil && a.ID == id {
			out = append(out, Tale{By: f.Name, A: a, Data: it.Data})
		}
	}
	return out, nil
}

func place(r *round.Round) (syncx.ArchiveStore, *syncx.Key, error) {
	st, err := Open(r.Loc)
	if err != nil {
		return nil, nil, err
	}
	k, err := syncx.ParseKey(r.Key)
	return st, k, err
}
