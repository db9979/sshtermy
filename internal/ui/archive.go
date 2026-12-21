package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/sessionlog"
	"github.com/db9979/sshtermy/internal/store"
	"github.com/db9979/sshtermy/internal/syncx"
)

// Sync-Archiv (zuschaltbar im Sync-Assistenten): Config-Sicherungen und
// Sitzungsprotokolle laufen nach dem normalen Abgleich im selben
// Hintergrund-Schritt mit (syncx/archive.go).

// archiveRunning: Protokolle laufender Sitzungen noch nicht hochladen.
const archiveRunning = 24 * time.Hour

// archiveDayOptions: Auswahl der Aufbewahrung im Assistenten.
var archiveDayOptions = []int{30, 90, 365}

func archiveDaysLabel(d int) string { return fmt.Sprintf(i18n.T("%d Tage"), d) }

type archiveStats struct {
	backups, logs, goals, casts, uploaded, dropped int
	err                                            error
}

// archiveCastMax: größere Aufnahmen bleiben lokal (Sync-Ordner klein halten).
const archiveCastMax = 20 << 20

// archiveLocal sammelt die Einträge dieses Rechners.
func archiveLocal(st *store.Store, book *sessionlog.Book, now time.Time, cfg domain.SyncConfig) []syncx.LocalItem {
	var out []syncx.LocalItem
	if cfg.ArchiveGoals {
		for _, g := range st.AllGoalRuns() {
			if g.State == "" || g.At.IsZero() {
				continue
			}
			out = append(out, syncx.LocalItem{Kind: syncx.KindGoal, ID: g.ID, Taken: g.At,
				Load: func() ([]byte, error) { return json.Marshal(g) }})
		}
	}
	if cfg.ArchiveCasts {
		out = append(out, archiveCasts()...)
	}
	for _, conn := range st.BackupConns() {
		for _, b := range st.Backups(conn) {
			id := b.ID
			out = append(out, syncx.LocalItem{Kind: syncx.KindBackup, ID: conn + "/" + id, Taken: b.Taken,
				Load: func() ([]byte, error) {
					cfg, err := st.LoadBackup(conn, id)
					return []byte(cfg), err
				}})
		}
	}
	if book != nil {
		logs, _, _ := book.List()
		for _, l := range logs {
			if l.Ended.IsZero() && now.Sub(l.Started) < archiveRunning {
				continue // Sitzung läuft (oder lief eben noch)
			}
			out = append(out, syncx.LocalItem{Kind: syncx.KindLog, ID: l.ID, Taken: l.Started,
				Load: func() ([]byte, error) { return json.Marshal(l) }})
		}
	}
	return out
}

// runArchive gleicht das Archiv ab und legt Neues lokal ab (läuft im Hintergrund).
func runArchive(ctx context.Context, b syncx.Backend, k *syncx.Key, st *store.Store, book *sessionlog.Book, deleted map[string]time.Time, cfg domain.SyncConfig) archiveStats {
	var as archiveStats
	ar, ok := b.(syncx.Archiver)
	if !ok {
		return as
	}
	now := time.Now().UTC()
	kinds := []string{syncx.KindBackup, syncx.KindLog}
	if cfg.ArchiveGoals {
		kinds = append(kinds, syncx.KindGoal)
	}
	if cfg.ArchiveCasts {
		kinds = append(kinds, syncx.KindCast)
	}
	res, err := syncx.SyncArchiveKinds(ctx, ar.Archive(), k, archiveLocal(st, book, now, cfg), deleted, cfg.ArchiveDays, deviceName(), now, kinds)
	as.uploaded = res.Uploaded
	if err != nil {
		as.err = err
	}
	for _, it := range res.Got {
		switch it.Kind {
		case syncx.KindBackup:
			conn, id, ok := strings.Cut(it.ID, "/")
			if !ok {
				continue
			}
			if added, err := st.ImportBackup(conn, id, string(it.Data)); err == nil && added {
				as.backups++
			}
		case syncx.KindLog:
			if book == nil {
				continue
			}
			var l sessionlog.Log
			if json.Unmarshal(it.Data, &l) != nil || l.ID != it.ID || book.Has(l.ID) {
				continue
			}
			if l.Device == "" {
				l.Device = it.Device
			}
			if book.Save(&l) == nil {
				as.logs++
			}
		case syncx.KindGoal:
			var g domain.GoalRun
			if json.Unmarshal(it.Data, &g) != nil || g.ID != it.ID {
				continue
			}
			if added, err := st.ImportGoalRun(g); err == nil && added {
				as.goals++
			}
		case syncx.KindCast:
			if importCast(it.ID, it.Data, it.Taken) {
				as.casts++
			}
		}
	}
	for _, it := range res.Drop {
		switch it.Kind {
		case syncx.KindBackup:
			if conn, id, ok := strings.Cut(it.ID, "/"); ok && st.DeleteBackup(conn, id) == nil {
				as.dropped++
			}
		case syncx.KindLog:
			if book != nil && book.Delete(it.ID) == nil {
				as.dropped++
			}
		}
	}
	return as
}

// archiveNote: Meldung nach dem Abgleich (leer = nichts Neues).
func archiveNote(as archiveStats) string {
	var parts []string
	if as.backups > 0 {
		parts = append(parts, fmt.Sprintf(i18n.T("%d Sicherungen"), as.backups))
	}
	if as.logs > 0 {
		parts = append(parts, fmt.Sprintf(i18n.T("%d Protokolle"), as.logs))
	}
	if as.goals > 0 {
		parts = append(parts, fmt.Sprintf(i18n.T("%d Ziele"), as.goals))
	}
	if as.casts > 0 {
		parts = append(parts, fmt.Sprintf(i18n.T("%d Aufnahmen"), as.casts))
	}
	if len(parts) == 0 {
		return ""
	}
	return i18n.T("Sync-Archiv: neu von anderen Rechnern: ") + strings.Join(parts, ", ")
}

// archiveCasts: Aufnahmen von sshTermy im Download-Ordner (sshtermy-*.cast).
func archiveCasts() []syncx.LocalItem {
	var out []syncx.LocalItem
	matches, _ := filepath.Glob(filepath.Join(exportDir(), "sshtermy-*.cast"))
	for _, p := range matches {
		st, err := os.Stat(p)
		if err != nil || st.IsDir() || st.Size() > archiveCastMax {
			continue
		}
		out = append(out, syncx.LocalItem{Kind: syncx.KindCast, ID: filepath.Base(p), Taken: st.ModTime(),
			Load: func() ([]byte, error) { return os.ReadFile(p) }})
	}
	return out
}

// importCast legt eine Aufnahme von einem anderen Rechner in den
// Download-Ordner (nie überschreiben, nur Namen wie von sshTermy).
func importCast(name string, data []byte, taken time.Time) bool {
	if filepath.Base(name) != name || !strings.HasPrefix(name, "sshtermy-") || !strings.HasSuffix(name, ".cast") || len(data) > archiveCastMax {
		return false
	}
	p := filepath.Join(exportDir(), name)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return false // gibt es schon (oder Ordner fehlt)
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(p)
		return false
	}
	// Zeit wie beim Original: sonst ergäbe sich hier ein anderer Archivname
	// und die Aufnahme ginge ein zweites Mal hoch.
	_ = os.Chtimes(p, taken, taken)
	return true
}
