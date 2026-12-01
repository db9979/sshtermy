// Package safety enthält feste Regeln, die gefährliche Befehle erkennen.
//
// Grundsatz (übernommen aus dem Fernzugang-Assistenten von speech-on-dgx-spark):
// Ob ein Befehl gefährlich ist, entscheiden diese Regeln, nie das Sprachmodell.
// Ein Treffer färbt den Vorschlag rot und verlangt eine zweite, ausdrückliche
// Bestätigung. Das Modell kann das weder abschalten noch "herunterstufen".
package safety

import (
	"regexp"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Finding: eine Regel, die zutrifft.
type Finding struct {
	Reason string
}

type rule struct {
	rx     *regexp.Regexp
	reason string
}

func r(p, reason string) rule { return rule{regexp.MustCompile(`(?i)` + p), reason} }

// Die Gründe stehen deutsch in den Regeln und werden bei Check übersetzt.

var unixRules = []rule{
	r(`\brm\s+(-[A-Za-z-]+\s+)*-[A-Za-z]*[rRf]|\brm\s+(\S+\s+)*--(recursive|force)\b`, "löscht Dateien"),
	r(`\bfind\b[^|;&]*\s(-delete\b|-exec(dir)?\s+(sudo\s+)?rm\b)`, "löscht Dateien"),
	r(`\|\s*(sudo\s+)?(ba|z|da|k)?sh(\s+-s?)?\s*($|[;&|])|\bbase64\s+(-d|--decode)\b[^;&]*\|\s*(sudo\s+)?\S*sh\b`, "führt unbekannten Text als Skript aus"),
	r(`\bdd\s`, "schreibt roh auf ein Gerät"),
	r(`\b(mkfs|wipefs|fdisk|sfdisk|parted|shred)\b`, "Datenträger formatieren oder löschen"),
	r(`\b(chmod|chown)\s+(\S+\s+)*-[A-Za-z]*R[A-Za-z]*\s+(\S+\s+)*/(\s|\*|$)`, "Rechte des ganzen Systems ändern"),
	r(`\b(curl|wget)\b[^|;&]*\|\s*(sudo\s+)?(ba|z|da|k)?sh\b`, "führt ein Skript aus dem Netz aus"),
	r(`>\s*/dev/(sd|hd|vd|xvd|nvme|mmcblk|disk)`, "überschreibt einen Datenträger"),
	r(`\b(shutdown|reboot|poweroff|halt)\b|\binit\s+[06]\b`, "fährt den Server herunter oder neu"),
	r(`\b(ip6?tables|nft)\s+(\S+\s+)*(-F\b|--flush\b|flush\b)|\bufw\s+(disable|reset)\b`, "leert oder deaktiviert die Firewall"),
	r(`(^|[^/.\w-])(userdel|deluser|passwd|chpasswd|usermod)\b`, "ändert Benutzer oder Passwörter"),
	r(`:\(\)\s*\{`, "Fork-Bombe"),
	r(`\bgit\s+(reset\s+--hard|clean\s+-[A-Za-z]*f|push\s+(\S+\s+)*(-f\b|--force\b))`, "verwirft Änderungen"),
	r(`\b(apt|apt-get|dnf|yum|zypper|pacman)\s+(\S+\s+)*(remove|purge|autoremove|erase|-R)\b`, "entfernt Pakete"),
	r(`\b(docker|podman)\s+(system|volume|image|container|network|builder)\s+prune\b|\b(docker|podman)\s+rm\s+-f|\b(docker|podman)\s+volume\s+rm\b`, "löscht Docker-Daten"),
	r(`\bmv\s+(\S+\s+)+/dev/null\b|>\s*/etc/(passwd|shadow|sudoers|ssh/sshd_config)\b`, "überschreibt Systemdateien"),
	r(`\bsystemctl\s+(stop|disable|mask)\s+(ssh|sshd)\b`, "sperrt dich aus (SSH-Dienst)"),
	r(`\bcrontab\s+-r\b`, "löscht alle Cron-Jobs"),
	// Seit der Prüfung 2026-11-10: was als root ohne sudo sonst durchrutschte
	r(`(^|[;&|(]|\$\(|\b(sudo|xargs|exec|then|do|nohup|env|time)\s)\s*(\S*/)?rm\s[^|;&]*\s(-[A-Za-z]*[rRf]|--recursive|--force)\b|-exec(dir)?\s+(sudo\s+)?\S*/rm\b`, "löscht Dateien"),
	r(`\b(rm|unlink|truncate|shred)\b[^|;&]*\s/(etc|boot|bin|sbin|lib|lib64|usr|var/lib)(/|\s|$)|\bcp\s+(-\S+\s+)*/dev/null\s+/|(^|[^2&>])>\s*/(etc|boot)/`, "löscht oder überschreibt Systemdateien"),
	r(`\bmv\s+(-\S+\s+)*/(etc|boot|bin|sbin|usr|lib|lib64|var|home|root)/?(\s|$)`, "verschiebt einen Systemordner"),
	r(`\bip6?tables\s+(\S+\s+)*-P\s+(INPUT|OUTPUT|FORWARD)\s+(DROP|REJECT)\b`, "Firewall sperrt dann alles (auch dich)"),
	r(`\bip\s+(link|l)\s+set\s+(dev\s+)?\S+\s+down\b|\bifdown\b|\bifconfig\s+\S+\s+down\b|\bnmcli\s+(\S+\s+)*(down|delete|off)\b|\bsystemctl\s+(stop|restart|disable|mask)\s+(\S+\s+)*(networking|network|NetworkManager|systemd-networkd)(\.service)?\b`, "nimmt das Netzwerk weg (Verbindung bricht ab)"),
	r(`\bkubectl\s+(\S+\s+)*delete\b|\bhelm\s+(uninstall|delete)\b`, "löscht Kubernetes-Objekte"),
	r(`\b(drop\s+(database|schema|table)|truncate\s+table)\b|\bdropdb\b|\bflushall\b|\bflushdb\b`, "löscht Datenbankinhalte"),
	r(`\bzfs\s+destroy\b|\bzpool\s+(destroy|labelclear)\b|\b(lvremove|vgremove|pvremove)\b`, "löscht Datenträger oder Volumes"),
	r(`\bdocker(-compose|\s+compose)\s+(\S+\s+)*down\b[^|;&]*\s(-v|--volumes)\b|\bdocker\s+volume\s+(rm|remove)\b`, "löscht Docker-Volumes"),
	r(`\brsync\b[^|;&]*\s--delete`, "löscht am Ziel, was in der Quelle fehlt"),
	// Seit 2026-11-11 (Gitea-app.ini per „docker cp /dev/stdin …“ ersetzt):
	// eine Datei im Container wird damit immer ganz ersetzt.
	r(`\b(docker|podman)\s+(container\s+)?cp\s+(-\S+\s+)*\S+\s+[A-Za-z0-9][\w.-]*:\S`, "ersetzt eine Datei im Container"),
	r(`\bkill\s+(-\S+\s+)*-1\b|\bkillall5\b`, "beendet alle Prozesse"),
}

var windowsRules = []rule{
	r(`\b(Remove-Item|ri|rm|del|erase|rd|rmdir)\b[^|;&]*\s(-Recurse\b|-r\b|/s\b)`, "löscht Ordner mit allem darin"),
	r(`\b(Format-Volume|Clear-Disk|Initialize-Disk|diskpart|cipher\s+/w)\b|\bformat\s+[A-Za-z]:`, "Datenträger formatieren oder löschen"),
	r(`\b(Stop-Computer|Restart-Computer)\b|\bshutdown(\.exe)?\s+/[srp]`, "fährt den Rechner herunter oder neu"),
	r(`\b(Remove-LocalUser|Set-LocalUser|Disable-LocalUser)\b|\bnet\s+user\b[^|;&]*(/delete|/del\b)`, "ändert Benutzer oder Passwörter"),
	r(`\b(iex|Invoke-Expression)\b[^|;&]*\b(iwr|irm|Invoke-WebRequest|Invoke-RestMethod|DownloadString)\b|\b(iwr|irm|Invoke-WebRequest|Invoke-RestMethod)\b[^;&]*\|\s*(iex|Invoke-Expression)\b`, "führt ein Skript aus dem Netz aus"),
	r(`\bSet-ExecutionPolicy\s+(Unrestricted|Bypass)\b`, "schaltet den Skriptschutz ab"),
	r(`\b(Set-NetFirewallProfile[^|;&]*-Enabled\s+(False|0)|netsh\s+advfirewall\s+set\s+\S+\s+state\s+off)\b`, "schaltet die Firewall ab"),
	r(`\b(Remove-ItemProperty|reg\s+delete)\b[^|;&]*\bHKLM\b|\bbcdedit\b`, "ändert die Systemeinstellungen tief"),
	r(`\bvssadmin\s+delete\s+shadows\b|\bwbadmin\s+delete\b`, "löscht Sicherungen"),
	r(`\b(Remove-Item|ri|rm|del|erase|rd|rmdir)\b[^|;&]*\b[A-Za-z]:\\+(Windows|Program Files|ProgramData|Users)(\\|\s|$|")`, "löscht einen Systemordner"),
	r(`\b(Stop-Service|Set-Service|Disable-Service)\b[^|;&]*\b(WinRM|sshd|TermService|LanmanServer|mpssvc)\b|\bnet\s+stop\s+(WinRM|sshd|TermService)\b`, "sperrt dich aus (Fernzugang-Dienst)"),
	r(`\b(Disable-NetAdapter|Remove-NetIPAddress|Remove-NetRoute)\b|\bnetsh\s+interface\b[^|;&]*\bdisable(d)?\b`, "nimmt das Netzwerk weg (Verbindung bricht ab)"),
	r(`\b(Uninstall-WindowsFeature|Remove-WindowsFeature|Disable-WindowsOptionalFeature)\b`, "entfernt Windows-Funktionen"),
	r(`\bClear-EventLog\b|\bwevtutil(\.exe)?\s+(cl|clear-log)\b`, "löscht Ereignisprotokolle"),
}

// networkRules: Switches, Router, Firewalls (ArubaOS, Cisco, Comware, Junos,
// FortiOS, RouterOS). Die Regeln hängen am Zeilenanfang, damit etwa
// „show reload“ oder „no shutdown“ nicht anschlagen.
var networkRules = []rule{
	r(`^\s*(do\s+)?(reload|reboot|boot(\s+system)?)\b|^\s*(execute|exec)\s+(reboot|shutdown)\b|^\s*request\s+system\s+(reboot|halt|power-off)\b|^\s*/?system\s+(reboot|shutdown)\b`, "startet das Gerät neu"),
	r(`^\s*(do\s+)?(write\s+erase|erase\b|delete\b|format\b)|^\s*reset\s+saved-configuration\b|^\s*execute\s+(factoryreset|formatlogdisk)\b|^\s*request\s+system\s+zeroize\b|^\s*/?system\s+reset-configuration\b|\bfactory[- ]?reset\b|\bzeroize\b|\brestore-default\b|^\s*set-default\s*$`, "löscht Konfiguration oder Speicher des Geräts"),
	r(`^\s*(do\s+)?copy\s+(tftp|scp|sftp|ftp|https?|usb|flash|xmodem)\S*(\s+\S+)?\s+(startup-config|running-config)\b`, "überschreibt die Gerätekonfiguration"),
	r(`^\s*shut(down)?\s*$|^\s*(int(erface)?\s+\S+\s+)?(disable|shut(down)?)\s*$`, "schaltet eine Schnittstelle ab"),
	r(`^\s*no\s+(vlan|interface|router|ip\s+route|spanning-tree|aaa|username|ip\s+address|ip\s+ssh|crypto|password|enable\s+secret)\b`, "entfernt Konfiguration (VLAN, Routing, Zugang)"),
	r(`^\s*clear\s+(config|crypto|counters\s+all|arp|ip\s+bgp\s+\*)`, "setzt Gerätezustand zurück"),
}

// Kind leitet die Regelgruppe aus dem Remote-OS-Text ab.
func Kind(osText string) string {
	if strings.Contains(strings.ToLower(osText), "windows") {
		return "windows"
	}
	return "unix"
}

// Check liefert alle zutreffenden Regeln (leer = keine bekannte Gefahr).
// Auch "sudo" allein macht einen Befehl nicht gefährlich; aber jeder
// Befehl mit sudo wird in der Oberfläche zusätzlich markiert (Elevated).
//
// Geprüft wird nicht nur die Gruppe von kind: ein falsch erkanntes Gerät
// (Switch als Server, Windows als Unix) darf keine Gefahr verstecken. Bei
// Servern gelten deshalb auch die Netzwerkregeln (am Zeilenanfang verankert,
// passen kaum auf Shell-Befehle) und die Regeln des anderen Betriebssystems.
// Nur bei Netzwerkgeräten bleiben die Shell-Regeln weg („no shutdown“).
// Mehrzeiliges wird zusätzlich Zeile für Zeile geprüft.
func Check(cmd, kind string) []Finding {
	groups := [][]rule{unixRules, windowsRules, networkRules}
	switch kind {
	case "windows":
		groups = [][]rule{windowsRules, unixRules, networkRules}
	case Network:
		groups = [][]rule{networkRules}
	}
	parts := []string{cmd}
	if strings.ContainsAny(cmd, "\r\n") {
		parts = append(parts, strings.FieldsFunc(cmd, func(r rune) bool { return r == '\n' || r == '\r' })...)
	}
	var out []Finding
	seen := map[string]bool{}
	for _, rules := range groups {
		for _, ru := range rules {
			if seen[ru.reason] {
				continue
			}
			for _, p := range parts {
				if ru.rx.MatchString(p) {
					seen[ru.reason] = true
					out = append(out, Finding{i18n.T(ru.reason)})
					break
				}
			}
		}
	}
	return withSetRules(out, cmd)
}

// Network ist die Regelgruppe für Switches und Router.
const Network = "network"

// KindFor wie Kind, kennt aber Netzwerkgeräte (Switch, Router, Firewall).
func KindFor(osText string, netDevice bool) string {
	if netDevice {
		return Network
	}
	return Kind(osText)
}

// Kinds: alle Regelgruppen (für Stellen, an denen das Zielsystem noch
// nicht feststeht, z. B. ein Runbook vor dem Verbinden).
var Kinds = []string{"unix", "windows", Network}

// Elevated: läuft der Befehl mit erhöhten Rechten? Auch hinter && ; | oder
// in $( … ), sonst liefe „cd /etc && sudo …“ im Agent-Modus ohne Rückfrage.
func Elevated(cmd string) bool {
	return elevatedRE.MatchString(cmd) || strings.Contains(strings.ToLower(cmd), "-verb runas")
}

var elevatedRE = regexp.MustCompile(`(^|[;&|({` + "`" + `]|\$\(|\b(then|do|else|exec|xargs|nohup|env|time)\s)\s*(sudo|doas|pkexec|run0|su)(\s|$)`)

// InlineCode: startet der Befehl Code, der direkt in der Zeile steht
// (python -c, perl -e, bash -c, eval …)? Darin können die Gefahrenregeln
// nicht hineinsehen; der Agent-Modus fragt in der Stufe „Normal“ deshalb nach.
func InlineCode(cmd string) bool { return inlineRE.MatchString(cmd) }

var inlineRE = regexp.MustCompile(`(?i)\b(python[0-9.]*|perl|ruby|node|nodejs|php|pwsh|powershell)(\.exe)?\s+(-\S+\s+)*-(c|e|E|r|command|encodedcommand)\b` +
	`|\b(ba|z|da|k|fi)?sh\s+(-\S+\s+)*-[a-z]*c\b|(^|[;&|(]\s*)eval\b|\|\s*(python[0-9.]*|perl|ruby|node|php)(\s+-)?\s*($|[;&|])`)
