package tunnels

import (
	"errors"
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Stage: wie weit abgeschaltet wird.
type Stage int

const (
	Stop       Stage = iota // nur beenden (läuft gerade nicht mehr)
	Disable                 // beenden und nicht wieder starten (Dienst/Cron/Container)
	Quarantine              // zusätzlich sperren (systemd mask, Konfiguration umbenennen)
)

// StageText: Stufe lesbar.
func StageText(s Stage) string {
	switch s {
	case Stop:
		return i18n.T("nur beenden")
	case Disable:
		return i18n.T("beenden und deaktivieren")
	case Quarantine:
		return i18n.T("deaktivieren und sperren (Quarantäne)")
	}
	return "?"
}

// Action: was auf dem Server passiert, mit Rückweg.
type Action struct {
	Stage   Stage    `json:"stage"`
	Steps   []string `json:"steps"`          // Befehle, wie sie laufen (zur Anzeige)
	Undo    []string `json:"undo,omitempty"` // Rückweg, leer = keiner
	Note    string   `json:"note,omitempty"` // Hinweis (z. B. kommt per Cron wieder)
	Windows bool     `json:"windows,omitempty"`
}

// Script: Schritte als ein Skript (bricht beim ersten Fehler ab).
func (a Action) Script() string { return joinScript(a.Steps, a.Windows) }

// UndoScript: Rückweg als ein Skript.
func (a Action) UndoScript() string { return joinScript(a.Undo, a.Windows) }

func joinScript(steps []string, win bool) string {
	if win {
		return "$ErrorActionPreference = 'Stop'\n" + strings.Join(steps, "\n") + "\n"
	}
	return "set -e\n" + strings.Join(steps, "\n") + "\n"
}

// ErrLifeline: sshTermy ist darüber verbunden.
var ErrLifeline = errors.New("lifeline")

// Plan: Befehle, um einen Tunnel in der Stufe abzuschalten. stamp kommt in
// den Namen von Sicherungskopien.
func Plan(r Rated, st Stage, stamp string, windows bool) (Action, error) {
	if r.Lifeline {
		return Action{}, ErrLifeline
	}
	t := r.Tunnel
	if windows || t.Start.How == "service" || t.Start.How == "task" {
		return planWindows(t, st)
	}
	a := Action{Stage: st}
	kill := func() {
		if t.PID > 0 {
			a.Steps = append(a.Steps, fmt.Sprintf("kill %d", t.PID))
		}
	}
	switch t.Start.How {
	case "systemd":
		u := sq(t.Start.Unit)
		switch st {
		case Stop:
			a.Steps = append(a.Steps, "systemctl stop "+u)
			a.Undo = append(a.Undo, "systemctl start "+u)
			if t.Start.Persistent() {
				a.Note = i18n.T("Der Dienst startet beim nächsten Neustart wieder.")
			}
		case Disable:
			a.Steps = append(a.Steps, "systemctl disable --now "+u)
			a.Undo = append(a.Undo, "systemctl enable --now "+u)
		case Quarantine:
			a.Steps = append(a.Steps, "systemctl disable --now "+u, "systemctl mask "+u)
			a.Undo = append(a.Undo, "systemctl unmask "+u, "systemctl enable --now "+u)
		}
	case "user-systemd":
		u := sq(t.Start.Unit)
		run := "sudo -u " + sq(t.User) + " XDG_RUNTIME_DIR=/run/user/$(id -u " + sq(t.User) + ") systemctl --user "
		switch st {
		case Stop:
			a.Steps = append(a.Steps, run+"stop "+u)
			a.Undo = append(a.Undo, run+"start "+u)
		case Disable:
			a.Steps = append(a.Steps, run+"disable --now "+u)
			a.Undo = append(a.Undo, run+"enable --now "+u)
		case Quarantine:
			a.Steps = append(a.Steps, run+"disable --now "+u, run+"mask "+u)
			a.Undo = append(a.Undo, run+"unmask "+u, run+"enable --now "+u)
		}
	case "docker":
		id := sq(orStr(t.Start.ID, t.Start.Container))
		old := t.Start.Restart
		if old == "" {
			old = "no"
		}
		switch st {
		case Stop:
			a.Steps = append(a.Steps, "docker stop "+id)
			a.Undo = append(a.Undo, "docker start "+id)
			if old != "no" {
				a.Note = fmt.Sprintf(i18n.T("Neustart-Regel „%s“: Docker startet den Container beim nächsten Neustart wieder."), old)
			}
		default:
			a.Steps = append(a.Steps, "docker update --restart=no "+id, "docker stop "+id)
			a.Undo = append(a.Undo, "docker update --restart="+sq(old)+" "+id, "docker start "+id)
		}
	case "cron":
		switch {
		case st == Stop || t.Start.File == "" || t.Start.Line == "":
			kill()
			if st == Stop {
				a.Note = i18n.T("Cron startet den Tunnel wieder; „deaktivieren“ kommentiert die Zeile aus.")
			} else {
				a.Note = i18n.T("Cron-Zeile nicht gefunden: nur beendet.")
			}
		default:
			a.Steps = append(a.Steps, cronComment(t.Start.File, t.Start.Line, stamp))
			a.Undo = append(a.Undo, cronUncomment(t.Start.File, t.Start.Line))
			kill()
		}
	default: // von Hand gestartet, ssh -R von außen, Reverse-Shell
		if t.PID == 0 {
			if t.Tool == "WireGuard" && t.Target != "" {
				a.Steps = append(a.Steps, "wg-quick down "+sq(t.Target))
				a.Undo = append(a.Undo, "wg-quick up "+sq(t.Target))
				break
			}
			return Action{}, errors.New(i18n.T("kein laufender Prozess, nichts zu beenden"))
		}
		kill()
		switch {
		case t.Kind == KindInbound:
			a.Note = i18n.T("Beendet die SSH-Sitzung, die den Port geöffnet hat.")
		case st != Stop:
			a.Note = i18n.T("Läuft nicht als Dienst: Beenden reicht, er kommt nicht von selbst wieder.")
		default:
			a.Note = i18n.T("Ohne Rückweg: von Hand gestartet, die Befehlszeile steht im Protokoll.")
		}
	}
	if st == Quarantine && t.Config != "" && !strings.ContainsAny(t.Config, "$`") {
		c := sq(t.Config)
		bak := sq(t.Config + ".sshtermy-aus")
		a.Steps = append(a.Steps, "if [ -e "+c+" ]; then mv "+c+" "+bak+"; fi")
		a.Undo = append([]string{"if [ -e " + bak + " ]; then mv " + bak + " " + c + "; fi"}, a.Undo...)
	}
	if len(a.Steps) == 0 {
		return Action{}, errors.New(i18n.T("nichts abzuschalten"))
	}
	return a, nil
}

func planWindows(t Tunnel, st Stage) (Action, error) {
	a := Action{Stage: st, Windows: true}
	switch t.Start.How {
	case "service":
		n := psq(t.Start.Unit)
		mode := t.Start.Enabled
		switch strings.ToLower(mode) {
		case "auto", "automatic":
			mode = "Automatic"
		case "manual":
			mode = "Manual"
		default:
			mode = "Automatic"
		}
		if st == Stop {
			a.Steps = append(a.Steps, "Stop-Service -Name "+n+" -Force")
			a.Undo = append(a.Undo, "Start-Service -Name "+n)
			if t.Start.Persistent() {
				a.Note = i18n.T("Der Dienst startet beim nächsten Neustart wieder.")
			}
		} else {
			a.Steps = append(a.Steps, "Stop-Service -Name "+n+" -Force", "Set-Service -Name "+n+" -StartupType Disabled")
			a.Undo = append(a.Undo, "Set-Service -Name "+n+" -StartupType "+mode, "Start-Service -Name "+n)
		}
	case "task":
		n := psq(t.Start.Task)
		if t.PID > 0 {
			a.Steps = append(a.Steps, fmt.Sprintf("Stop-Process -Id %d -Force", t.PID))
		}
		if st != Stop {
			a.Steps = append(a.Steps, "Get-ScheduledTask | Where-Object { ($_.TaskPath + $_.TaskName) -eq "+n+" } | Disable-ScheduledTask | Out-Null")
			a.Undo = append(a.Undo, "Get-ScheduledTask | Where-Object { ($_.TaskPath + $_.TaskName) -eq "+n+" } | Enable-ScheduledTask | Out-Null")
		} else {
			a.Note = i18n.T("Die geplante Aufgabe startet den Tunnel wieder; „deaktivieren“ schaltet sie ab.")
		}
	default:
		if t.PID == 0 {
			return Action{}, errors.New(i18n.T("kein laufender Prozess, nichts zu beenden"))
		}
		a.Steps = append(a.Steps, fmt.Sprintf("Stop-Process -Id %d -Force", t.PID))
		a.Note = i18n.T("Ohne Rückweg: von Hand gestartet, die Befehlszeile steht im Protokoll.")
	}
	if len(a.Steps) == 0 {
		return Action{}, errors.New(i18n.T("nichts abzuschalten"))
	}
	return a, nil
}

// cronComment: genau diese Zeile mit „#sshtermy-aus# “ auskommentieren
// (Sicherungskopie daneben). Die Zeile geht als Umgebungsvariable an awk,
// damit keine Sonderzeichen stören.
func cronComment(file, line, stamp string) string {
	f := sq(file)
	return "L=" + sq(line) + " && export L && cp -p " + f + " " + sq(file+".sshtermy-"+stamp) +
		" && awk 'BEGIN{l=ENVIRON[\"L\"]} $0==l{print \"#sshtermy-aus# \" $0; next} {print}' " + f + " > " + f + ".tmp.$$" +
		" && cat " + f + ".tmp.$$ > " + f + " && rm -f " + f + ".tmp.$$ && touch \"$(dirname " + f + ")\""
}

func cronUncomment(file, line string) string {
	f := sq(file)
	return "L=" + sq(line) + " && export L && awk 'BEGIN{l=ENVIRON[\"L\"]} $0==\"#sshtermy-aus# \" l{print l; next} {print}' " + f + " > " + f + ".tmp.$$" +
		" && cat " + f + ".tmp.$$ > " + f + " && rm -f " + f + ".tmp.$$ && touch \"$(dirname " + f + ")\""
}

// sq: für sh in einfache Anführungszeichen.
func sq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// psq: für PowerShell in einfache Anführungszeichen.
func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
