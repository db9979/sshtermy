package ui

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/db9979/sshtermy/internal/i18n"
)

// humanErr macht aus einem Go-/SFTP-/Netzfehler einen Satz, den man ohne
// Programmierkenntnis versteht, mit kurzem Hinweis, was man tun kann.
// Der Originaltext bleibt in Klammern dahinter (für Fehlerberichte). Nicht
// erkannte Fehler bleiben unverändert: viele sind schon Klartext.
// Vorbild: explainConnErr in connerr.go (dort für Verbindungsfehler).
func humanErr(err error) string {
	if err == nil {
		return ""
	}
	raw := strings.TrimSpace(err.Error())
	msg := humanErrText(err)
	if msg == "" {
		return raw
	}
	return msg + " (" + raw + ")"
}

// humanErrText: nur der Klartext ("" = nicht erkannt).
func humanErrText(err error) string {
	m := strings.ToLower(err.Error())
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(m, s) {
				return true
			}
		}
		return false
	}
	var ne net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, syscall.ENOSPC) || has("no space left", "disk quota exceeded", "quota exceeded"):
		return i18n.T("Kein Platz mehr auf dem Datenträger. Platz schaffen und noch einmal versuchen.")
	case errors.Is(err, syscall.EROFS) || has("read-only file system"):
		return i18n.T("Das Dateisystem ist schreibgeschützt. Anderen Ordner wählen.")
	case errors.Is(err, syscall.ENOTEMPTY) || has("directory not empty"):
		return i18n.T("Der Ordner ist nicht leer. Erst den Inhalt löschen oder verschieben.")
	case errors.Is(err, fs.ErrPermission) || has("permission denied", "operation not permitted", "access is denied", "zugriff verweigert"):
		return i18n.T("Keine Berechtigung. Rechte prüfen oder mit sudo arbeiten.")
	case errors.Is(err, fs.ErrNotExist) || has("no such file", "file does not exist", "cannot find the file", "cannot find the path"):
		return i18n.T("Datei oder Ordner gibt es nicht (mehr). Ansicht neu laden und Pfad prüfen.")
	case errors.Is(err, fs.ErrExist) || has("file exists", "already exists"):
		return i18n.T("Das gibt es dort schon. Anderen Namen wählen.")
	case errors.Is(err, syscall.ECONNREFUSED) || has("connection refused", "actively refused"):
		return i18n.T("Die Gegenstelle nimmt keine Verbindung an. Läuft der Dienst, stimmt der Port?")
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) ||
		(errors.As(err, &ne) && ne.Timeout()) || has("i/o timeout", "timed out", "deadline exceeded"):
		return i18n.T("Keine Antwort (Zeitüberschreitung). Netz, VPN oder Firewall prüfen und neu versuchen.")
	case has("no such host", "name or service not known", "nodename nor servname"):
		return i18n.T("Name nicht gefunden. Tippfehler oder nur im VPN erreichbar?")
	case has("network is unreachable", "no route to host", "host is unreachable"):
		return i18n.T("Netz nicht erreichbar. VPN, WLAN oder Kabel prüfen.")
	case errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) ||
		has("connection reset", "broken pipe", "connection lost", "use of closed network connection"):
		return i18n.T("Die Verbindung ist abgerissen. Neu verbinden und noch einmal versuchen.")
	case has("is a directory"):
		return i18n.T("Das ist ein Ordner, keine Datei.")
	case has("not a directory"):
		return i18n.T("Das ist eine Datei, kein Ordner.")
	}
	return ""
}
