// Package domain enthält die reinen Datenmodelle von sshtermy. Kein Paket hier
// kennt SSH, HTTP, Krypto oder die Oberfläche (Clean Architecture: innerster Ring).
//
// Geheimnisse (Passwörter, Private Keys, Passphrasen, API-Keys) stehen nur in
// Feldern vom Typ Secret. Der gesamte Store wird beim Speichern als Ganzes mit
// AES-256-GCM verschlüsselt (siehe internal/vault); Secret sorgt zusätzlich dafür,
// dass ein Geheimnis nie versehentlich in Logs oder Fehlermeldungen landet.
package domain

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Secret ist ein Geheimnis im Klartext, nur im Arbeitsspeicher. String() und
// GoString() geben nie den Inhalt aus, nur ob er gesetzt ist.
type Secret string

func (s Secret) String() string {
	if s == "" {
		return ""
	}
	return "••••••"
}
func (s Secret) GoString() string { return `domain.Secret("••••••")` }

// Reveal gibt den Klartext zurück. Bewusst ein eigener Name, damit jede Stelle,
// die ein Geheimnis wirklich braucht, im Code leicht zu finden ist.
func (s Secret) Reveal() string { return string(s) }
func (s Secret) IsSet() bool    { return s != "" }

// AuthMethod: wie sich sshtermy am Server anmeldet.
type AuthMethod string

const (
	AuthPassword AuthMethod = "password" // Passwort (verschlüsselt im Store)
	AuthKeyFile  AuthMethod = "keyfile"  // Private Key, als Pfad oder eingebettet (verschlüsselt)
	AuthAgent    AuthMethod = "agent"    // ssh-agent / Windows OpenSSH-Agent / Pageant-kompatibel
	// AuthAuto: wie das ssh-Kommando: erst Agent und Standard-Keys
	// (~/.ssh/id_*), dann Passwort-Abfrage. Für Schnellverbindungen.
	AuthAuto AuthMethod = "auto"
	// AuthKerberos: Anmeldung mit dem Kerberos-Ticket der Firmen-Domäne
	// (gssapi-with-mic): Windows mit Domänen-Konto, sonst nach kinit.
	AuthKerberos AuthMethod = "kerberos"
	// AuthFolder: Anmeldung des Ordners nehmen (Folder.Creds, creds.go).
	// Hat kein Ordner darüber eine, gilt AuthAuto.
	AuthFolder AuthMethod = "folder"
)

// DeviceKind: was am anderen Ende hängt. Netzwerkgeräte (Switches, Router,
// Firewalls) vertragen oft nur einen einzigen Kanal und keine Exec-Befehle;
// sshtermy verzichtet dort auf die unsichtbare Systemabfrage.
type DeviceKind string

const (
	DeviceAuto    DeviceKind = ""        // am Server-Banner erkennen, im Zweifel ausprobieren
	DeviceServer  DeviceKind = "server"  // Linux/macOS/Windows mit normaler Shell
	DeviceNetwork DeviceKind = "network" // Switch/Router (Aruba, Cisco, MikroTik …)
)

// Connection ist ein gespeichertes SSH-Ziel.
type Connection struct {
	ID       string     `json:"id"`
	Alias    string     `json:"alias"`
	Host     string     `json:"host"`
	Port     int        `json:"port"`
	Username string     `json:"username"`
	Auth     AuthMethod `json:"auth"`
	Group    string     `json:"group,omitempty"` // Ordner, verschachtelt mit „ / “, z. B. "Produktion / Web"
	Tags     []string   `json:"tags,omitempty"`
	Order    float64    `json:"order,omitempty"` // Reihenfolge im Ordner (0 = alphabetisch)
	// Note: eigene Notiz zur Verbindung (Ansprechpartner, Wartungsfenster,
	// Standort). Nur für Menschen: Sie geht nie an die KI (dafür gibt es die
	// KI-Notizen im Systemprofil) und nicht in ein Team-Paket.
	Note string `json:"note,omitempty"`
	// Facts: im Steckbrief bestätigte Angaben (Zweck der Maschine, einer
	// Freigabe, eines Skripts …), Schlüssel wie brief.Open.Key, z. B.
	// "purpose", "share:daten", "cron:/root/backup.sh". Geht mit dem Sync,
	// nicht ins Team-Paket.
	Facts map[string]string `json:"facts,omitempty"`
	// Tasks: offene Arbeiten an dieser Verbindung (domain/tasks.go).
	Tasks []Task `json:"tasks,omitempty"`
	// StartCmd: Befehl, den sshTermy nach dem Anmelden einmal sichtbar am
	// Prompt eintippt (z. B. „cd /srv/app“). Nicht zusammen mit einer festen
	// Sitzung. Gefährliche Befehle lehnt das Formular ab; aus einem
	// Team-Paket wird er nie übernommen.
	StartCmd string `json:"start_cmd,omitempty"`
	// AllowCmds: Befehlsmuster, die der Agent auf dieser Verbindung immer
	// ohne Rückfrage ausführen darf („Immer erlauben“, z. B.
	// „systemctl status *“). Gefahr, Geheimnisse und Netzwerkgeräte fragen
	// trotzdem; aus einem Team-Paket wird nichts übernommen.
	AllowCmds []string `json:"allow_cmds,omitempty"`
	// FileMarks: gemerkte Server-Ordner im Dateien-Fenster (F5, Taste m),
	// erscheinen unter „Orte“ (g).
	FileMarks []string `json:"file_marks,omitempty"`
	// MAC: Hardware-Adresse für Wake-on-LAN (aa:bb:cc:dd:ee:ff). Leer =
	// sshTermy merkt sie sich beim Verbinden selbst, wenn es sie findet.
	MAC string `json:"mac,omitempty"`
	// GuardOff: Schutz für dieses System aus (Test-/Laborrechner). Standard
	// ist an: Jede Verbindung gilt als produktiv (Gefahren-Check beim Tippen,
	// Agent fragt bei Änderungen). Nur einzeln im Formular abschaltbar.
	GuardOff bool `json:"guard_off,omitempty"`

	Password      Secret `json:"password,omitempty"`       // AuthPassword
	KeyPath       string `json:"key_path,omitempty"`       // AuthKeyFile: Datei auf der Platte …
	KeyPEM        Secret `json:"key_pem,omitempty"`        // … oder eingebettet im Store
	KeyPassphrase Secret `json:"key_passphrase,omitempty"` // optional für verschlüsselte Keys
	// KeyAuto: KeyPEM hat der Schalter „Schlüsseldateien mitnehmen“
	// (Settings.EmbedKeys) aus KeyPath eingebettet. Der Pfad bleibt; wo die
	// Datei lesbar ist, gilt sie, sonst der eingebettete Key. Schaltet man
	// EmbedKeys ab, fallen solche Keys wieder aus dem Store.
	KeyAuto bool `json:"key_auto,omitempty"`

	// Keychain: Passwort bzw. Key-Passphrase liegen nicht im Store, sondern
	// im Schlüsselbund des Betriebssystems (macOS-Schlüsselbund, Windows-
	// Anmeldeinformationsverwaltung). Jeder Rechner hat seinen eigenen
	// Eintrag; der Sync überträgt nur diesen Schalter. Fehlt der Eintrag,
	// fragt sshTermy beim Verbinden und legt die Antwort dort ab.
	Keychain bool `json:"keychain,omitempty"`
	// PassSource / OTPSource: Passwort bzw. 2FA-Code aus einem
	// Passwortmanager holen (pwsource-Schreibweise, z. B. "op://Tresor/web/password",
	// "bw:web-01"). Gespeichert wird nur der Verweis, nie das Geheimnis.
	PassSource string `json:"pass_source,omitempty"`
	OTPSource  string `json:"otp_source,omitempty"`

	JumpHostID string `json:"jump_host_id,omitempty"` // ProxyJump über eine andere Connection
	// RelayID/RelaySystem: über einen Vermittler (eigener sshtermy
	// vermittler oder Speech on DGX Spark) zum sshd eines Systems, das selbst
	// die Verbindung zum Vermittler hält (Anker). Host ist dann nur Anzeige.
	RelayID     string   `json:"relay_id,omitempty"`
	RelaySystem string   `json:"relay_system,omitempty"`
	TunnelIDs   []string `json:"tunnel_ids,omitempty"`  // Tunnel, die mit dieser Verbindung starten
	KeepAlive   int      `json:"keepalive_s,omitempty"` // Sekunden, 0 = Standard (30)

	// ForwardAgent: den lokalen SSH-Agent an den Server weiterreichen (wie
	// ssh -A). Dort funktionieren dann git, ssh und scp mit den eigenen
	// Keys, ohne sie auf den Server zu kopieren. Nur für vertraute Server.
	ForwardAgent bool `json:"forward_agent,omitempty"`
	// ForwardX11: grafische Programme vom Server auf dem lokalen X-Server
	// zeigen (wie ssh -X). Braucht lokal einen X-Server (Linux-Desktop,
	// XQuartz, VcXsrv/X410/WSLg).
	ForwardX11 bool `json:"forward_x11,omitempty"`
	// CertPath: SSH-Zertifikat zum Key (von einer CA signiert, *-cert.pub).
	// Leer = neben dem Keyfile suchen (<key>-cert.pub, wie OpenSSH).
	CertPath string     `json:"cert_path,omitempty"`
	Device   DeviceKind `json:"device,omitempty"` // Server oder Netzwerkgerät, leer = automatisch

	WatchLink string `json:"-"` // ProtoWatch: Link zum Zusehen (nur im Speicher)

	// Persist: beim Verbinden immer in dieselbe tmux-/screen-Sitzung
	// ("auto", "tmux", "screen"; leer = aus). PersistName: Sitzungsname,
	// leer = "sshtermy". PersistView: nur zuschauen (tmux attach -r), z. B.
	// um einer laufenden Sitzung von einem zweiten Rechner aus zu folgen.
	Persist     string `json:"persist,omitempty"`
	PersistName string `json:"persist_name,omitempty"`
	PersistView bool   `json:"persist_view,omitempty"`

	// Profile: was für ein System dahinter steckt (automatisch erkannt,
	// vom Nutzer ergänzbar). Geht in jeden KI-Prompt, damit Befehle im
	// richtigen Dialekt kommen. Liegt wie alles andere verschlüsselt im Store.
	Profile *SystemProfile `json:"profile,omitempty"`

	// Color: Akzentfarbe in Tab, Statuszeile und Liste ("red", "green" …).
	// Leer = automatisch aus Ordner/Tags/Alias (prod → rot, test → grün,
	// labor → blau), "none" = keine Farbe.
	Color string `json:"color,omitempty"`

	// Theme: eigenes Farbschema für diese Verbindung (Name aus den Themes),
	// leer = wie der Ordner bzw. wie überall. Gilt, solange ihr Tab vorn ist.
	Theme string `json:"theme,omitempty"`

	// QuickCmds: Schnellbefehle (⇧F1 …). Leer = Vorbelegung je Gerätetyp.
	QuickCmds []string `json:"quick_cmds,omitempty"`
	// QuickTeamChanged: Schnellbefehle kamen geändert aus dem Team; der erste
	// Druck zeigt den Befehl nur an, erst der zweite führt ihn aus.
	QuickTeamChanged bool `json:"quick_team_changed,omitempty"`

	// Protocol: SSH (leer), Telnet oder serielle Konsole (USB-Konsolenkabel).
	// Bei Telnet und seriell meldet sshTermy sich selbst an, wenn Benutzer
	// und Passwort hinterlegt sind (Auth/Keyfile/Jump-Host gelten nur für SSH).
	Protocol   Protocol `json:"protocol,omitempty"`
	SerialPort string   `json:"serial_port,omitempty"` // COM3, /dev/ttyUSB0 … leer = automatisch (einziges USB-Kabel)
	Baud       int      `json:"baud,omitempty"`        // 0 = 9600
	Frame      string   `json:"frame,omitempty"`       // Datenbits, Parität, Stoppbits, leer = "8N1"

	// Lokale Shell (Protocol "local"): Programm samt Argumenten, leer = Standard
	// des jeweiligen Rechners (Windows: PowerShell, macOS/Linux: Login-Shell),
	// damit der Eintrag nach dem Sync auf jedem Rechner passt. LocalDir: Startordner.
	LocalShell string `json:"local_shell,omitempty"`
	LocalDir   string `json:"local_dir,omitempty"`
	// ByOS: Shell, Startordner und Schnittstelle je Betriebssystem
	// ("darwin", "windows", "linux" → Werte). Gehen mit dem Sync, gelten vor
	// den Werten oben und nach den Werten nur dieses Rechners (Data.ConnHere).
	ByOS map[string]ConnHere `json:"by_os,omitempty"`

	// PowerShell über WinRM (Protocol "winrm", wie Enter-PSSession):
	// WinRMHTTPS = Port 5986 mit TLS statt 5985 (dort verschlüsselt NTLM die
	// Nachrichten), WinRMInsecure = Zertifikat nicht prüfen (selbst
	// signiert), WinRMAuth = "" Negotiate/NTLM, "kerberos" oder "basic" (nur HTTPS).
	WinRMHTTPS    bool   `json:"winrm_https,omitempty"`
	WinRMInsecure bool   `json:"winrm_insecure,omitempty"`
	WinRMAuth     string `json:"winrm_auth,omitempty"`

	// Desktop: Remotedesktop dieser Verbindung (Desktop öffnen, Alt+D):
	// „rdp“, „vnc“, mit Port „vnc:5901“, „direkt“ ohne SSH-Tunnel, „aus“.
	// Leer = automatisch (Windows → RDP 3389, sonst VNC 5900, über SSH getunnelt).
	Desktop string `json:"desktop,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at,omitempty"` // letzte Änderung (Sync: neuere gewinnt)
	LastUsed  time.Time `json:"last_used,omitempty"`
}

// DefaultPersistName: Sitzungsname, wenn bei „Feste Sitzung“ keiner steht.
const DefaultPersistName = "sshtermy"

// PersistSession: Name der festen Sitzung (leer, wenn aus).
func (c Connection) PersistSession() string {
	if c.Persist == "" {
		return ""
	}
	if c.PersistName != "" {
		return c.PersistName
	}
	return DefaultPersistName
}

// Rev ist der Zeitstempel, nach dem der Sync entscheidet (alte Einträge ohne
// UpdatedAt zählen mit ihrem Anlagedatum).
func (c Connection) Rev() time.Time {
	if c.UpdatedAt.IsZero() {
		return c.CreatedAt
	}
	return c.UpdatedAt
}

// Protocol: wie sshTermy die Gegenstelle erreicht.
type Protocol string

const (
	ProtoSSH    Protocol = ""       // Standard
	ProtoTelnet Protocol = "telnet" // unverschlüsselt, für ältere Switches
	ProtoSerial Protocol = "serial" // serielle Konsole (USB-Konsolenkabel)
	ProtoLocal  Protocol = "local"  // Shell auf diesem Rechner (PTY / ConPTY)
	ProtoWinRM  Protocol = "winrm"  // PowerShell-Fernzugriff (WinRM, wie Enter-PSSession)
	ProtoWatch  Protocol = "watch"  // geteilte Sitzung ansehen (Link, nie gespeichert)
)

// Raw: kein SSH, also keine Exec-Abfragen, kein SFTP und keine Tunnel.
func (p Protocol) Raw() bool {
	return p == ProtoTelnet || p == ProtoSerial || p == ProtoLocal || p == ProtoWatch || p == ProtoWinRM
}

// NoHost: Verbindung ohne Host-Angabe (Konsolenkabel, lokale Shell).
func (p Protocol) NoHost() bool { return p == ProtoSerial || p == ProtoLocal || p == ProtoWatch }

// Device: Gegenstelle ist ein Gerät mit eigener Anmeldung (Telnet, Konsole).
func (p Protocol) Device() bool { return p == ProtoTelnet || p == ProtoSerial }

// DefaultBaud: übliche Geschwindigkeit von Switch-Konsolen (Aruba, Cisco, HPE).
const DefaultBaud = 9600

// SerialBaud und SerialFrame liefern die Einstellung samt Standardwert.
func (c Connection) SerialBaud() int {
	if c.Baud <= 0 {
		return DefaultBaud
	}
	return c.Baud
}
func (c Connection) SerialFrame() string {
	if c.Frame == "" {
		return "8N1"
	}
	return c.Frame
}

// DefaultPort: 22 für SSH, 23 für Telnet, 5985/5986 für WinRM.
func (c Connection) DefaultPort() int {
	switch c.Protocol {
	case ProtoTelnet:
		return 23
	case ProtoWinRM:
		if c.WinRMHTTPS {
			return 5986
		}
		return 5985
	}
	return 22
}

// Target: Anzeige des Ziels, z. B. „admin@10.0.0.1:22“ oder bei seriellen
// Verbindungen „COM3 · 9600 8N1“.
func (c Connection) Target() string {
	if c.Protocol == ProtoLocal {
		return c.Addr()
	}
	a := c.ShowAddr()
	if c.Protocol != ProtoSerial && c.Username != "" {
		a = c.Username + "@" + a
	}
	switch c.Protocol {
	case ProtoTelnet:
		a = "telnet://" + a
	case ProtoWinRM:
		a = "PowerShell " + a
	}
	return a
}

// Addr liefert host:port (IPv6 korrekt geklammert), bei seriellen
// Verbindungen Schnittstelle und Geschwindigkeit.
func (c Connection) Addr() string {
	if c.ViaRelay() {
		// Name, unter dem known_hosts den Host-Key merkt (kein echter Host)
		return c.RelaySystem + "." + c.RelayID + ".vermittler:22"
	}
	if c.Protocol == ProtoSerial {
		port := c.SerialPort
		if port == "" {
			port = "USB"
		}
		return fmt.Sprintf("%s · %d %s", port, c.SerialBaud(), c.SerialFrame())
	}
	if c.Protocol == ProtoLocal {
		sh := strings.TrimSpace(c.LocalShell)
		if sh == "" {
			sh = i18n.T("Standard-Shell")
		}
		return i18n.T("lokal") + " · " + sh
	}
	p := c.Port
	if p == 0 {
		p = c.DefaultPort()
	}
	if len(c.Host) > 0 && c.Host[0] != '[' && containsColon(c.Host) {
		return fmt.Sprintf("[%s]:%d", c.Host, p)
	}
	return fmt.Sprintf("%s:%d", c.Host, p)
}

// ShowAddr: Adresse für die Anzeige. Über einen Vermittler der Name des
// Systems mit „↔“ statt des internen Namens für known_hosts.
func (c Connection) ShowAddr() string {
	if c.ViaRelay() {
		return c.Host + " ↔"
	}
	return c.Addr()
}

// ViaRelay: Verbindung läuft über einen Vermittler.
func (c Connection) ViaRelay() bool {
	return c.RelayID != "" && c.RelaySystem != "" && !c.Protocol.Raw()
}

func containsColon(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return true
		}
	}
	return false
}

// TunnelKind entspricht den OpenSSH-Schaltern -L, -R und -D.
type TunnelKind string

const (
	TunnelLocal   TunnelKind = "local"   // -L local_port:remote_host:remote_port
	TunnelRemote  TunnelKind = "remote"  // -R remote_port:local_host:local_port
	TunnelDynamic TunnelKind = "dynamic" // -D port (SOCKS5)
)

// Tunnel beschreibt ein Port-Forwarding. Für "Web-Service"-Profile (One-Click)
// sind WebScheme/WebPath gesetzt: dann zeigt sshtermy nach dem Start die lokale
// URL an und kann sie im Browser öffnen.
type Tunnel struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	ConnectionID string     `json:"connection_id"`
	Kind         TunnelKind `json:"kind"`

	BindHost string `json:"bind_host,omitempty"` // Standard 127.0.0.1 (nie 0.0.0.0 ohne Absicht)
	BindPort int    `json:"bind_port"`           // 0 = freien Port wählen (nur local/dynamic)

	TargetHost string `json:"target_host,omitempty"` // local: Ziel am Server; remote: Ziel lokal
	TargetPort int    `json:"target_port,omitempty"`

	WebScheme string `json:"web_scheme,omitempty"` // "http" | "https" → One-Click Web Service
	WebPath   string `json:"web_path,omitempty"`   // z. B. "/admin"
	AutoOpen  bool   `json:"auto_open,omitempty"`  // Browser nach Start öffnen
	AutoStart bool   `json:"auto_start,omitempty"` // mit der Verbindung starten

	UpdatedAt time.Time `json:"updated_at,omitempty"` // letzte Änderung (Sync)
}

// Spec gibt die OpenSSH-Schreibweise zurück, z. B. "-L 8080:localhost:80".
func (t Tunnel) Spec() string {
	switch t.Kind {
	case TunnelLocal:
		return fmt.Sprintf("-L %d:%s:%d", t.BindPort, t.TargetHost, t.TargetPort)
	case TunnelRemote:
		return fmt.Sprintf("-R %d:%s:%d", t.BindPort, t.TargetHost, t.TargetPort)
	case TunnelDynamic:
		return fmt.Sprintf("-D %d", t.BindPort)
	}
	return "?"
}

// IsWebService: Tunnel mit lokal erreichbarer URL.
func (t Tunnel) IsWebService() bool {
	return t.WebScheme != "" && (t.Kind == TunnelLocal)
}

// LLMProvider: welche Art von KI-Dienst hinter einem Endpunkt steckt.
type LLMProvider string

const (
	// ProviderCompat: jeder OpenAI-kompatible Server (Spark mit vLLM/SGLang,
	// LiteLLM, LocalAI, LM Studio …). Leer, damit alte Stores so bleiben.
	ProviderCompat    LLMProvider = ""
	ProviderOllama    LLMProvider = "ollama"
	ProviderOpenAI    LLMProvider = "openai"
	ProviderAnthropic LLMProvider = "anthropic" // Claude (Messages-API)
)

// Providers: Reihenfolge in der Auswahl.
var Providers = []LLMProvider{ProviderCompat, ProviderOllama, ProviderOpenAI, ProviderAnthropic}

// DefaultBaseURL: Adresse, die beim Wählen des Anbieters vorbelegt wird.
func (p LLMProvider) DefaultBaseURL() string {
	switch p {
	case ProviderOllama:
		return "http://localhost:11434/v1"
	case ProviderOpenAI:
		return "https://api.openai.com/v1"
	case ProviderAnthropic:
		return "https://api.anthropic.com/v1"
	}
	return ""
}

// DefaultModel: Modell, das beim Wählen des Anbieters vorbelegt wird.
func (p LLMProvider) DefaultModel() string {
	switch p {
	case ProviderOllama:
		return "qwen3:8b" // Denken lässt sich abschalten, läuft mit 8 GB RAM
	case ProviderOpenAI:
		return "gpt-5-mini"
	case ProviderAnthropic:
		return "claude-haiku-5-5"
	}
	return ""
}

// NeedsKey: Cloud-Dienste brauchen immer einen API-Key.
func (p LLMProvider) NeedsKey() bool { return p == ProviderOpenAI || p == ProviderAnthropic }

// Label: Name in der Oberfläche (deutsch, wird beim Anzeigen übersetzt).
func (p LLMProvider) Label() string {
	switch p {
	case ProviderOllama:
		return "Ollama"
	case ProviderOpenAI:
		return "OpenAI"
	case ProviderAnthropic:
		return "Claude"
	}
	return "Spark / kompatibel"
}

// LLMBackup ist ein Ersatz-Anbieter, der einspringt, wenn der eigentliche
// Endpunkt nicht antwortet.
type LLMBackup struct {
	Provider LLMProvider `json:"provider,omitempty"`
	BaseURL  string      `json:"base_url,omitempty"`
	APIKey   Secret      `json:"api_key,omitempty"`
	Model    string      `json:"model,omitempty"`
}

// LLMConfig: der eigentliche KI-Endpunkt (Standard: OpenAI-kompatibel, z. B.
// der Spark mit vLLM) plus Ersatz-Anbieter in fester Reihenfolge.
type LLMConfig struct {
	Provider LLMProvider `json:"provider,omitempty"`
	BaseURL  string      `json:"base_url"` // z. B. http://dgx-spark:8000/v1
	APIKey   Secret      `json:"api_key,omitempty"`
	Model    string      `json:"model"`
	// FastModel: optional ein zweites, kleines Modell am selben Endpunkt für
	// die kurzen, häufigen Aufgaben (Ghost-Text, Folgebefehle, Begleiter).
	// Leer = alles mit Model.
	FastModel   string  `json:"fast_model,omitempty"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	TimeoutSec  int     `json:"timeout_s"`

	// Feineinstellungen der Assistenz
	SuggestEnabled bool `json:"suggest_enabled"` // Ghost-Text beim Tippen
	SuggestDelayMS int  `json:"suggest_delay_ms"`
	ContextLines   int  `json:"context_lines"`  // letzte N Zeilen des Terminals
	SendScreen     bool `json:"send_screen"`    // Bildschirm überhaupt mitschicken
	GoalStepsMin   int  `json:"goal_steps_min"` // Ratenlimit Ziel-Modus pro Minute
	AllowInsecure  bool `json:"allow_insecure"` // http:// zu Nicht-Localhost erlauben

	// Privacy: "" alle Anbieter, "lokal" nur Endpunkte im eigenen Netz,
	// "aus" keine KI. Verbindungen können per Tag strenger sein
	// (ki-lokal / ki-aus), nie lockerer.
	Privacy string `json:"privacy,omitempty"`
	// OwnHosts: eigene KI-Server, die auch außerhalb des eigenen Netzes
	// stehen (z. B. https://llm.firma.de per API). Sie zählen wie lokale
	// Endpunkte („nur eigene KI“, Filter-Schalter des Begleiters). Ein
	// Eintrag gilt für den Namen selbst und alle Unternamen.
	OwnHosts []string `json:"own_hosts,omitempty"`

	// Rules: Hausregeln des Admins, an jeden Systemprompt angehängt (z. B.
	// „bei uns Debian 12, nie reboot vorschlagen“). Ordner können eigene
	// dazulegen (Folder.AIRules).
	Rules string `json:"rules,omitempty"`

	// Fallbacks: der Reihe nach, wenn der Endpunkt oben nicht antwortet.
	Fallbacks []LLMBackup `json:"fallbacks,omitempty"`

	// PriceIn/PriceOut: Preis je 1 Mio. Tokens (Eingabe/Ausgabe) für die
	// Kostenschätzung im KI-Status. 0 = keine Kosten zeigen (eigener Server).
	PriceIn  float64 `json:"price_in,omitempty"`
	PriceOut float64 `json:"price_out,omitempty"`
}

// Chain: der Endpunkt und alle eingerichteten Ersatz-Anbieter, jeweils als
// vollständige Einstellung (Tokens, Temperatur, Timeout vom Hauptendpunkt).
func (c LLMConfig) Chain() []LLMConfig {
	main := c
	main.Fallbacks = nil
	out := []LLMConfig{main}
	for _, b := range c.Fallbacks {
		if b.Model == "" && b.BaseURL == "" {
			continue
		}
		e := main
		e.Provider, e.BaseURL, e.APIKey, e.Model = b.Provider, b.BaseURL, b.APIKey, b.Model
		if e.BaseURL == "" {
			e.BaseURL = b.Provider.DefaultBaseURL()
		}
		e.AllowInsecure = false
		e.PriceIn, e.PriceOut = 0, 0 // Preis gilt nur für den Hauptendpunkt
		out = append(out, e)
	}
	return out
}

// DefaultLLM: sinnvolle Standardwerte (lokales Modell, nichts verlässt das Netz).
func DefaultLLM() LLMConfig {
	return LLMConfig{
		BaseURL: "http://localhost:11434/v1", Model: "qwen3:8b",
		MaxTokens: 400, Temperature: 0.2, TimeoutSec: 60,
		SuggestEnabled: true, SuggestDelayMS: 450, ContextLines: 80, SendScreen: true,
		GoalStepsMin: 6,
	}
}

// Settings: Oberflächen-Einstellungen.
type Settings struct {
	Theme    string `json:"theme"`     // Name aus ui.Themes (z. B. "nacht", "polar", "papier") oder "eigene"
	UseDPAPI bool   `json:"use_dpapi"` // Windows: Store-Schlüssel zusätzlich per DPAPI
	// UpdateWaitH: Updates erst anbieten, wenn sie so viele Stunden
	// veröffentlicht sind (Kanal „stabil“). 0 = sofort.
	UpdateWaitH  int      `json:"update_wait_h,omitempty"`
	LockAfterMin int      `json:"lock_after_min"`           // Minuten bis zur automatischen Sperre; 0 = Standard (15), -1 = aus
	Language     string   `json:"language"`                 // "de" | "en"
	NoMouse      bool     `json:"no_mouse,omitempty"`       // Maus nicht einfangen (Terminalfenster markiert selbst)
	FilesNoPeek  bool     `json:"files_no_peek,omitempty"`  // Dateien (F5): keine Vorschau unter der Liste
	FileMarks    []string `json:"file_marks,omitempty"`     // Dateien (F5): gemerkte Ordner auf diesem Rechner (Orte, g)
	NoSessionLog bool     `json:"no_session_log,omitempty"` // Sitzungen nicht mitschreiben
	NoPasteGuard bool     `json:"no_paste_guard,omitempty"` // mehrzeiliges Einfügen ohne Vorschau (Gefahrenregeln greifen trotzdem)
	DangerAll    bool     `json:"danger_all,omitempty"`     // Gefahren-Check beim Tippen auf allen Hosts, nicht nur Produktiv
	LastVersion  string   `json:"last_version,omitempty"`   // zuletzt gestartete Version (für „Was ist neu“)
	// NoAutoReconnect: abgerissene Sitzungen nicht von selbst neu verbinden.
	NoAutoReconnect bool `json:"no_auto_reconnect,omitempty"`
	TourDone        bool `json:"tour_done,omitempty"`
	ExplainKeys     bool `json:"explain_keys,omitempty"` // Tastenzeile mit Erklärungen (⇧F9)
	// NoReachCheck: im Manager nicht prüfen, ob die Hosts erreichbar sind.
	NoReachCheck bool `json:"no_reach_check,omitempty"`
	// ReachAll: auch Hosts in zugeklappten Ordnern prüfen (sonst nur, was im
	// Manager sichtbar ist). Dann meldet sich auch dort ein Ausfall.
	ReachAll bool `json:"reach_all,omitempty"`
	// NoNotify: keine Meldung (Tab-Markierung, Einblendung), wenn ein langer
	// Befehl in einem verdeckten Tab fertig ist oder dort die Glocke läutet.
	NoNotify bool `json:"no_notify,omitempty"`
	// NoDesktopNotify: dafür keine Benachrichtigung des Betriebssystems,
	// wenn das sshTermy-Fenster nicht im Vordergrund ist.
	NoDesktopNotify bool `json:"no_desktop_notify,omitempty"`
	// RestoreTabs: Tabs vom letzten Mal beim Start wieder öffnen:
	// "" = fragen, "always" = ohne Rückfrage, "never" = nie. Je Rechner.
	RestoreTabs string `json:"restore_tabs,omitempty"`
	// Header: eigene Felder in der Kopfzeile (Uhrzeit, Ausgabe eines lokalen
	// Befehls). Rein lokal: ein Befehl, der hier läuft, kommt nie per Sync.
	Header HeaderConfig `json:"header,omitempty"`
	// NoOSC52: Programme auf dem Server (tmux, vim) dürfen nicht in die
	// lokale Zwischenablage schreiben.
	NoOSC52 bool `json:"no_osc52,omitempty"`
	// Monitor: Warnschwellen der Host-Übersicht (F6) und wie oft Server
	// automatisch nachgefragt werden.
	Monitor MonitorConfig `json:"monitor,omitempty"`
	// Companion: der KI-Begleiter liest im Terminal mit und kommentiert
	// (Stufe, Grenzen, Datenschutz). Geht mit dem Sync.
	Companion CompanionConfig `json:"companion,omitempty"`
	// LogScan: Log-Blick (Zeitraum, als Rauschen ausgeblendete Meldungen)
	// und Logwache. Geht mit dem Sync.
	LogScan LogScanConfig `json:"log_scan,omitempty"`
	// Vuln: Sicherheitscheck der installierten Pakete gegen OSV. Geht mit
	// dem Sync (Quelle, Spiegel, NVD-Schlüssel verschlüsselt).
	Vuln VulnConfig `json:"vuln,omitempty"`
	// SyslogPort: Syslog-Empfänger der Logwache auf diesem Rechner (UDP),
	// 0 = aus. Nur lokal: jeder Rechner hat seinen eigenen Port.
	SyslogPort int `json:"syslog_port,omitempty"`
	// SyslogAny: Syslog auch von Absendern annehmen, die zu keiner
	// gespeicherten Verbindung passen. Standard aus: UDP-Absender lassen sich
	// fälschen, fremde Meldungen kämen sonst in Logwache und KI-Lagebericht.
	// Nur lokal wie SyslogPort.
	SyslogAny bool `json:"syslog_any,omitempty"`
	// TunnelWatch: Tunnel-Wache (internal/tunnels) prüft alle 15 Minuten
	// 0 = offene Tabs, 1 = alle Server, -1 = aus. Nur lokal.
	TunnelWatch int `json:"tunnel_watch,omitempty"`
	// TunnelAskRelay: Tunnel zum eigenen Vermittler nicht von selbst als
	// bestätigt zählen. Nur lokal wie die Vermittler.
	TunnelAskRelay bool `json:"tunnel_ask_relay,omitempty"`

	// Colors: eigene Farben (Theme "eigene"), wird mit dem Sync übertragen.
	Colors *CustomColors `json:"colors,omitempty"`
	// Icons: Symbolstil der Menüs. "" = automatisch (eigenes Fenster:
	// Nerd-Font-Symbole aus der eingebauten Schrift, Terminal: Text-Tags),
	// "tag" = immer Text-Tags wie [+], "uni", "min", "nerd" = Nerd-Font-Symbole. Wird mit dem Sync
	// übertragen; "nerd" greift aber nur, wo NerdFont nicht "nein" ist.
	Icons string `json:"icons,omitempty"`
	// NerdFont: hat das Terminal dieses Rechners eine Nerd Font? "" = nicht
	// gefragt (wer "nerd" selbst gewählt hat, hat sie), "ja" = Probe bestätigt,
	// "nein" = per Sync von einem anderen Rechner gekommen, hier noch nicht
	// bestätigt. Rein lokal, nie im Sync.
	NerdFont string `json:"nerd_font,omitempty"`
	// Intro: Startanimation "an" / "aus" ("" = nie umgestellt). Wird mit dem
	// Sync übertragen; die Oberfläche spiegelt sie in die Datei no-intro,
	// weil die Animation schon vor dem Entsperren läuft.
	Intro string `json:"intro,omitempty"`

	// DimPanes: in der geteilten Ansicht die nicht aktiven Bereiche abdunkeln.
	DimPanes bool `json:"dim_panes,omitempty"`
	// NoVerify: keine Gegenprüfung nach Ziel/Agent (ui/goalverify.go).
	NoVerify bool `json:"no_verify,omitempty"`
	// NoCmdCheck: KI-Befehle nicht vorab gegen die man-Seiten des Hosts
	// und die Frage prüfen (ui/cmdcheck.go).
	NoCmdCheck bool `json:"no_cmd_check,omitempty"`
	// NoContainerWatch: keine Container-Meldungen (docker events auf den
	// Servern: Absturz-Schleife, unhealthy, OOM). Standard: an.
	NoContainerWatch bool `json:"no_container_watch,omitempty"`
	// PanelDock: Seitenpanel rechts (""), links ("left") oder unten ("bottom");
	// PanelW/PanelH: mit der Maus gezogene Größe, 0 = automatisch (ui/dock.go).
	PanelDock string `json:"panel_dock,omitempty"`
	PanelW    int    `json:"panel_w,omitempty"`
	PanelH    int    `json:"panel_h,omitempty"`
	// NoPaneStatus: keine Statuszeile (Ordner, letzter Befehl, Last) je Bereich (ui/panestatus.go).
	NoPaneStatus bool `json:"no_pane_status,omitempty"`
	// FilesBeside: F5 und Log-Blick in breiten Fenstern neben dem Terminal (ui/dock.go).
	FilesBeside bool `json:"files_beside,omitempty"`
	// Push: Handy-Meldungen über ntfy, Gotify oder Webhook, wenn niemand am Rechner ist.
	Push PushConfig `json:"push,omitzero"`
	// Alerts: offene Alarme aus Prometheus, Alertmanager und Zabbix am
	// passenden Host zeigen (internal/alerts, ui/alerts.go). Geht mit dem
	// Sync, Tokens verschlüsselt wie bei Push.
	Alerts AlertConfig `json:"alerts,omitzero"`
	// WebSearch: Suchmaschine für „Im Web suchen“ ("" = DuckDuckGo, ui/websearch.go).
	WebSearch string `json:"web_search,omitempty"`
	// NoHistGhost: Ghost-Text nicht zuerst aus dem Befehlsverlauf (ui/histghost.go).
	NoHistGhost bool `json:"no_hist_ghost,omitempty"`
	// NoTabFrames: keine farbigen Rahmen um die Terminals (ui/tabframe.go).
	NoTabFrames bool `json:"no_tab_frames,omitempty"`
	// NoWindowGfx: im eigenen Fenster keine echte Grafik (runde Rahmen,
	// glatte Kurven), nur Zeichen wie im Terminal (ui/wingfx.go). Nur lokal.
	NoWindowGfx bool `json:"no_window_gfx,omitempty"`
	// WindowProse: im eigenen Fenster Menüs und Leisten in Inter statt in
	// Festbreitenschrift (ui/wingfx.go). Standard ist eine Schrift für alles;
	// Inter neben Cascadia wirkte uneinheitlich. Nur lokal.
	WindowProse bool `json:"window_prose,omitempty"`
	// KeepTabOnExit: nach exit/logout den Tab stehen lassen statt ihn zu
	// schließen (ui/tabexit.go).
	KeepTabOnExit bool `json:"keep_tab_on_exit,omitempty"`
	// NoRPG: das Rollenspiel Deimelis ausblenden (ui/rpg.go). Nur lokal.
	NoRPG bool `json:"no_rpg,omitempty"`
	// Workspaces: gespeicherte Arbeitsplätze (Aufteilung + Verbindungen),
	// LastLayout: Aufteilung beim letzten Beenden (Eintrag „Zuletzt“).
	// Arbeitsplätze gehen mit dem Sync, „Zuletzt“ bleibt auf dem Rechner.
	Workspaces []Workspace `json:"workspaces,omitempty"`
	LastLayout *Workspace  `json:"last_layout,omitempty"`

	// Share: Vorgaben fürs Teilen einer Sitzung. Bleibt auf dem Rechner.
	Share ShareConfig `json:"share,omitempty"`

	// Editor: Befehl für Server-Dateien im eigenen Editor nur für diesen
	// Rechner ("" = EditorOS bzw. Standard des Systems). Nie im Sync.
	Editor string `json:"editor,omitempty"`

	// Schedules: Zeitpläne für Broadcast/Runbooks. Gehen pro Eintrag mit dem
	// Sync (eigener Abgleich wie Runbooks), laufen aber nur auf dem Rechner,
	// der in Schedule.Machine steht.
	Schedules []Schedule `json:"schedules,omitempty"`

	// ConfigRules: Regeln für gesicherte Switch-Configs, eine pro Zeile:
	// "+muster" muss vorkommen, "-muster" darf nicht (regulärer Ausdruck).
	// Geht mit dem Sync.
	ConfigRules []string `json:"config_rules,omitempty"`

	// CmdSetApproved: freigegebene Team-Befehlssätze (Kennung → Prüfsumme des
	// Inhalts). Ändert das Team die Datei, ist der Satz bis zur neuen Freigabe aus.
	CmdSetApproved map[string]string `json:"cmdset_approved,omitempty"`

	// Highlight: Farbregeln für die Ausgabe im Terminal (highlight-Paket).
	Highlight HighlightConfig `json:"highlight,omitempty"`

	// Accessible: barrierearm. Keine Animationen, Formen und Wörter statt
	// nur Farbe (z. B. Online-Punkt). Geht mit dem Sync.
	Accessible bool `json:"accessible,omitempty"`
	// Simple: einfacher Modus. Profi-Funktionen (Agent, Broadcast, Team,
	// Netzwerk, Aufzeichnung …) verschwinden aus Übersicht und Tastenzeile,
	// bleiben aber über die Suche in der Palette und ihre Tasten erreichbar.
	Simple bool `json:"simple,omitempty"`
	// Motion: Bewegung der Oberfläche (ui/motion.go). "" = voll (Spinner,
	// Pulsieren, Atmen, Hover-Karten), "dezent" = nur kurze Übergänge,
	// "aus" = keine. Barrierearm schaltet sie immer ab. Geht mit dem Sync.
	Motion string `json:"motion,omitempty"`
	// Frames: Fensterstil der Dialoge (ui/frames.go). "" = eckig mit
	// Schatten, "rund" = runde Ecken mit Schatten, "flach" = eckig ohne
	// Schatten (Stand bis v1.0.265). Geht mit dem Sync.
	Frames string `json:"frames,omitempty"`

	// Debug: Debug-Protokoll (internal/debuglog) schreiben. Nur dieser
	// Rechner, nie im Sync.
	Debug bool `json:"debug,omitempty"`

	// Audit: fälschungssicheres Audit-Protokoll (internal/audit) auf diesem
	// Rechner schreiben. Lokal, damit ein Sync es nirgends still abschaltet;
	// für alle Rechner gilt AuditAll.
	Audit bool `json:"audit,omitempty"`

	// MCP: sshTermy als MCP-Server für KI-Clients (internal/mcp):
	// "" aus, "lesen" nur lesende Befehle, "rueckfrage" andere nach
	// Rückfrage. Nur dieser Rechner.
	MCP string `json:"mcp,omitempty"`

	// Keys: eigene Tastenkürzel, Aktion → Taste (bubbletea-Schreibweise,
	// z. B. "goal": "ctrl+g"). Fehlt eine Aktion, gilt der Standard.
	Keys map[string]string `json:"keys,omitempty"`
	// KeysOS: Tasten je Betriebssystem (z. B. Mac ohne Alt-Tasten im
	// Terminal). Gehen mit dem Sync, gelten vor Keys.
	KeysOS map[string]map[string]string `json:"keys_os,omitempty"`
	// KeysHere: Tasten nur für diesen Rechner (z. B. uConsole ohne F-Reihe).
	// Gehen vor Keys und KeysOS, nie in den Sync.
	KeysHere map[string]string `json:"keys_here,omitempty"`

	// EditorOS: Editor-Befehl je Betriebssystem (geht mit dem Sync). Editor
	// oben gilt nur hier und geht vor.
	EditorOS map[string]string `json:"editor_os,omitempty"`
	// FontOS: Schriftgröße im eigenen Fenster je Betriebssystem (Retina und
	// Windows-Skalierung brauchen andere Größen). Geht mit dem Sync.
	// FontHere: dieser Rechner behält seine eigene Größe (window.json).
	FontOS   map[string]float64 `json:"font_os,omitempty"`
	FontHere bool               `json:"font_here,omitempty"`
	// AuditAll: Audit-Protokoll auf allen Rechnern im Sync. Ein Rechner
	// schreibt, wenn Audit oder AuditAll an ist; der Sync schaltet es so nie
	// still ab, wenn es hier jemand eingeschaltet hat.
	AuditAll bool `json:"audit_all,omitempty"`
	// MCPOffer: Rechner, auf dem zuletzt jemand den MCP-Zugriff
	// eingeschaltet hat (geht mit dem Sync). Die anderen fragen dann einmal,
	// ob er dort auch an soll; MCPOfferSeen merkt die Antwort (lokal).
	MCPOffer     string `json:"mcp_offer,omitempty"`
	MCPOfferSeen string `json:"mcp_offer_seen,omitempty"`
	// EmbedKeys: Schlüsseldateien aller Verbindungen verschlüsselt im Sync
	// mitnehmen (Standard aus). Ein Rechner, auf dem die Datei liegt,
	// bettet sie vor dem Abgleich ein (Connection.KeyAuto).
	EmbedKeys bool `json:"embed_keys,omitempty"`
	// SyncKeychain: Passwörter und Passphrasen aus dem Schlüsselbund des
	// Systems verschlüsselt im Sync mitnehmen (Standard aus). Jeder Rechner
	// legt sie in seinen eigenen Schlüsselbund (Data.Secrets).
	SyncKeychain bool `json:"sync_keychain,omitempty"`
}

// KeysNow: die Tastenbelegung, die auf diesem Rechner gilt (alle Rechner,
// dann dieses Betriebssystem, dann nur dieser Rechner).
func (s Settings) KeysNow() map[string]string {
	osKeys := s.KeysOS[ThisOS()]
	if len(s.KeysHere) == 0 && len(osKeys) == 0 {
		return s.Keys
	}
	out := make(map[string]string, len(s.Keys)+len(osKeys)+len(s.KeysHere))
	for _, m := range []map[string]string{s.Keys, osKeys, s.KeysHere} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// EditorNow: Editor-Befehl auf diesem Rechner ("" = Standard des Systems).
func (s Settings) EditorNow() string {
	if s.Editor != "" {
		return s.Editor
	}
	return s.EditorOS[ThisOS()]
}

// AuditNow: Audit-Protokoll auf diesem Rechner schreiben?
func (s Settings) AuditNow() bool { return s.Audit || s.AuditAll }

// HighlightConfig: Farbregeln. Off schaltet das Einfärben ab, NoDefaults
// lässt die eingebauten Regeln weg, Rules sind eigene Zeilen „[!]farbe muster“
// (stehen vor den eingebauten und gewinnen bei Überschneidung).
type HighlightConfig struct {
	Off        bool     `json:"off,omitempty"`
	NoDefaults bool     `json:"no_defaults,omitempty"`
	Rules      []string `json:"rules,omitempty"`
}

// Workspace: geteilte Ansicht zum Wiederöffnen. Layout ist der Name der
// Aufteilung ("cols", "rows", "grid", "main", "cols3", "grid6"), FracX/FracY
// die Anteile der Spalten/Zeilen (leer = gleich groß), Conns die Verbindung
// je Bereich ("" = leer). Folder statt Conns: alle Verbindungen im Ordner.
type Workspace struct {
	Name   string    `json:"name"`
	Layout string    `json:"layout"`
	FracX  []float64 `json:"frac_x,omitempty"`
	FracY  []float64 `json:"frac_y,omitempty"`
	Conns  []string  `json:"conns,omitempty"`
	Folder string    `json:"folder,omitempty"`
	Saved  time.Time `json:"saved"`
}

// SyncedPart: die Einstellungen ohne die rein lokalen Felder (DPAPI, Maus,
// Version, Nerd-Font-Probe, Dateivorschau, letzte Aufteilung, Editor, eigene Tasten
// dieses Rechners, Debug, Audit, MCP) und ohne die Zeitpläne, die pro
// Eintrag abgeglichen werden. Nur eine Änderung hier macht die Einstellungen für den Sync
// „neuer“; sonst gewänne z. B. das Merken der Aufteilung beim Beenden gegen
// ein Theme, das auf einem anderen Rechner gerade umgestellt wurde.
func (s Settings) SyncedPart() Settings {
	s.UseDPAPI, s.NoMouse, s.LastVersion, s.NerdFont, s.FilesNoPeek = false, false, "", "", false
	s.FileMarks = nil                                                   // lokale Ordner gibt es nur auf diesem Rechner
	s.LastLayout, s.Editor, s.Schedules, s.KeysHere = nil, "", nil, nil // Zeitpläne: eigener Abgleich
	s.Debug, s.Audit, s.MCP, s.MCPOfferSeen = false, false, "", ""      // Audit/MCP: AuditAll und MCPOffer gehen mit
	s.FontHere = false
	s.SyslogPort, s.SyslogAny = 0, false
	s.TunnelWatch, s.TunnelAskRelay = 0, false                                              // Tunnel-Wache je Rechner, Vermittler sind lokal
	s.CmdSetApproved = nil                                                                  // Freigaben gelten für die Team-Dateien dieses Rechners
	s.Share = ShareConfig{}                                                                 // Teilen: Vorgaben und Weg gelten je Rechner (Vermittler sind lokal)
	s.Header = HeaderConfig{}                                                               // lokaler Befehl in der Kopfzeile: nie per Sync
	s.RestoreTabs = ""                                                                      // Tabs vom letzten Mal: je Rechner
	s.PanelDock, s.PanelW, s.PanelH, s.FilesBeside, s.NoPaneStatus = "", 0, 0, false, false // Panel-Lage passt zum Bildschirm dieses Rechners
	s.NoWindowGfx = false                                                                   // echte Grafik im eigenen Fenster: je Rechner
	s.WindowProse = false                                                                   // Menüschrift Inter im eigenen Fenster: je Rechner
	s.NoRPG = false                                                                         // Deimelis ausblenden: je Rechner
	return s
}

// PushConfig: Handy-Meldungen über ntfy, Gotify oder Webhook (push.go). Geht mit dem Sync.
type PushConfig struct {
	Kind  string `json:"kind,omitempty"` // "" = aus, ntfy, gotify, webhook
	URL   string `json:"url,omitempty"`
	Token Secret `json:"token,omitempty"`
	// Approve: bei ntfy Knöpfe „Einmal erlauben / Ablehnen“, wenn ein Agent
	// oder Ziel auf deine Freigabe wartet. Gefahrenbefehle nie.
	Approve bool `json:"approve,omitempty"`
	// From: Rechner, der die Meldungen schickt ("" = alle Rechner im Sync).
	// Standard ist der Rechner, auf dem man sie eingerichtet hat; sonst
	// meldet jeder Rechner dasselbe doppelt.
	From string `json:"from,omitempty"`
}

// AlertConfig: Quellen für Alarme aus dem Monitoring.
type AlertConfig struct {
	Sources []AlertSource `json:"sources,omitempty"`
	// EveryMin: so oft fragt sshTermy nach (0 = 2 Minuten, -1 = aus).
	EveryMin int `json:"every_min,omitempty"`
	// NoToast: neue Alarme nicht einblenden (nur in F6/Manager zeigen).
	NoToast bool `json:"no_toast,omitempty"`
}

// AlertSource: eine Abfragestelle (Kind: alertmanager, prometheus, zabbix).
type AlertSource struct {
	Kind  string `json:"kind"`
	Name  string `json:"name,omitempty"`
	URL   string `json:"url"`
	Token Secret `json:"token,omitempty"` // Bearer-Token oder „benutzer:passwort“
	Off   bool   `json:"off,omitempty"`
}

// HeaderConfig: eigene Felder rechts in der Kopfzeile.
type HeaderConfig struct {
	Clock bool   `json:"clock,omitempty"` // Uhrzeit HH:MM
	Cmd   string `json:"cmd,omitempty"`   // lokaler Befehl, erste Zeile der Ausgabe
	Every int    `json:"every,omitempty"` // alle N Sekunden (0 = 30)
}

// ShareConfig: Vorgaben für „Sitzung teilen“ (zuletzt gewählt). Rein lokal.
type ShareConfig struct {
	Minutes   int    `json:"min,omitempty"`        // Dauer, 0 = 30
	Max       int    `json:"max,omitempty"`        // Zuschauer, 0 = 1
	NoKnock   bool   `json:"no_knock,omitempty"`   // Zuschauer ohne Rückfrage zulassen (Code genügt)
	ShowPw    bool   `json:"show_pw,omitempty"`    // bei Passwortabfragen nicht pausieren
	Screen    bool   `json:"screen,omitempty"`     // aktuellen Bildschirm mitschicken (sonst „ab jetzt“)
	Way       string `json:"way,omitempty"`        // "lan", "relay:<id>", "public"
	NoBrowser bool   `json:"no_browser,omitempty"` // Zusehen im Browser (ohne sshTermy) nicht anbieten
	// Public: öffentlicher Vermittler fürs Teilen ohne Kopplung
	// (https://host[:port][#fp=SHA256]), "" = keiner.
	Public string `json:"public,omitempty"`
}

// IconsNow: der Symbolstil, der auf diesem Rechner wirklich gilt. Kam
// "nerd" per Sync und ist die Schrift hier nicht bestätigt, bleiben die
// Text-Tags.
func (s Settings) IconsNow() string {
	if s.Icons == "nerd" && s.NerdFont == "nein" {
		return ""
	}
	return s.Icons
}

// CustomColors: eigene Farben als "#rrggbb". Base ist das Theme, von dem
// sie ausgehen; leere Felder nehmen dessen Farbe.
type CustomColors struct {
	Base   string `json:"base,omitempty"`
	Bg     string `json:"bg,omitempty"`
	Text   string `json:"text,omitempty"`
	Muted  string `json:"muted,omitempty"`
	Border string `json:"border,omitempty"`
	Accent string `json:"accent,omitempty"`
	AI     string `json:"ai,omitempty"`
	OK     string `json:"ok,omitempty"`
	Warn   string `json:"warn,omitempty"`
	Danger string `json:"danger,omitempty"`
}

// MonitorConfig: Warnschwellen für CPU, RAM und Platte in Prozent (0 =
// Standard 90 %) und der Abstand der automatischen Abfrage bei Servern in
// Minuten (0 = Standard 5, negativ = aus). Netzwerkgeräte werden nie
// automatisch abgefragt (dort tippt sshTermy sichtbar am Prompt).
type MonitorConfig struct {
	CPU      int `json:"cpu,omitempty"`
	RAM      int `json:"ram,omitempty"`
	Disk     int `json:"disk,omitempty"`
	EveryMin int `json:"every_min,omitempty"`
}

// CompanionConfig: KI-Begleiter. Level 0 = aus, 1 = leise (nur bei Fehler,
// Gefahr, Wiederholung), 2 = gesprächig (nach jedem Befehl), 3 = Coach
// (dazu Absicht erkennen und Rückblick beim Schließen).
type CompanionConfig struct {
	Level     int  `json:"level,omitempty"`
	PerHour   int  `json:"per_hour,omitempty"`   // höchstens so viele KI-Anfragen pro Stunde (0 = Standard)
	DayKTok   int  `json:"day_ktok,omitempty"`   // Tagesbudget in 1000 Tokens (geschätzt, 0 = Standard)
	OnlyLocal bool `json:"only_local,omitempty"` // nur KI im eigenen Netz
	// Raw: Filter aus (Geheimnisse nicht entfernen, Bildschirm immer
	// mitschicken). Wirkt nur zusammen mit OnlyLocal, also nur, wenn die
	// Anfrage sicher an eine eigene KI geht.
	Raw     bool `json:"raw,omitempty"`
	NoRecap bool `json:"no_recap,omitempty"` // Coach: kein Rückblick beim Schließen
}

// Standardwerte des Begleiters.
const (
	CompanionOff            = 0
	CompanionQuiet          = 1
	CompanionChatty         = 2
	CompanionCoach          = 3
	DefaultCompanionPerHour = 30
	DefaultCompanionDayKTok = 150
)

// Hour/Day: Grenzen mit Standardwerten.
func (c CompanionConfig) Hour() int {
	if c.PerHour <= 0 {
		return DefaultCompanionPerHour
	}
	return c.PerHour
}

func (c CompanionConfig) DayTokens() int {
	if c.DayKTok <= 0 {
		return DefaultCompanionDayKTok * 1000
	}
	return c.DayKTok * 1000
}

// Standardwerte der Überwachung.
const (
	DefaultMonitorLimit = 90
	DefaultMonitorEvery = 5
)

// Limits: wirksame Schwellen (Standard für 0, begrenzt auf 1…100).
func (m MonitorConfig) Limits() (cpu, ram, disk int) {
	f := func(v int) int {
		if v <= 0 {
			return DefaultMonitorLimit
		}
		return min(v, 100)
	}
	return f(m.CPU), f(m.RAM), f(m.Disk)
}

// Every: Abstand der automatischen Abfrage (0 = aus).
func (m MonitorConfig) Every() time.Duration {
	switch {
	case m.EveryMin < 0:
		return 0
	case m.EveryMin == 0:
		return DefaultMonitorEvery * time.Minute
	}
	return time.Duration(m.EveryMin) * time.Minute
}

// SyncBackend: wohin die verschlüsselte Sync-Datei geschrieben wird.
type SyncBackend string

const (
	SyncOff    SyncBackend = ""       // kein Sync
	SyncFolder SyncBackend = "folder" // Ordner, den OneDrive/Dropbox/iCloud/Syncthing abgleicht
	SyncWebDAV SyncBackend = "webdav" // eigenes NAS (Synology, QNAP), Nextcloud, jeder WebDAV-Server
)

// SyncConfig ist rein lokal: sie wird nie in die Sync-Datei geschrieben.
// Key enthält den Sync-Schlüssel (nicht das Sync-Passwort); er liegt nur im
// lokalen, verschlüsselten Store und ist damit wie alles andere per
// Master-Passwort bzw. DPAPI geschützt.
type SyncConfig struct {
	Backend SyncBackend `json:"backend,omitempty"`
	Folder  string      `json:"folder,omitempty"` // SyncFolder

	Preset   string `json:"preset,omitempty"`  // "synology" | "qnap" | "nextcloud" | "andere"
	Address  string `json:"address,omitempty"` // Eingabe des Nutzers (Name, IP oder URL)
	URL      string `json:"url,omitempty"`     // gefundene WebDAV-Ordner-URL
	User     string `json:"user,omitempty"`
	Password Secret `json:"password,omitempty"`
	Remote   string `json:"remote,omitempty"`   // Ordner am Server, z. B. /home/sshtermy
	CertPin  string `json:"cert_pin,omitempty"` // SHA-256 des vertrauten (selbstsignierten) Zertifikats

	Key Secret `json:"key,omitempty"` // Sync-Schlüssel (Base64), nicht das Passwort
	// SeenGen: höchster gesehener Schreibzähler der Sync-Datei
	// (syncx.Payload.Gen); ein kleinerer hält den Sync an (Rollback-Schutz).
	// Der Sync-Assistent setzt ihn beim Speichern zurück.
	SeenGen  uint64 `json:"seen_gen,omitempty"`
	HostKeys bool   `json:"host_keys"` // known_hosts mit abgleichen
	Auto     bool   `json:"auto"`      // beim Start, nach Änderungen und alle 5 Minuten
	// Archiv: Config-Sicherungen und Sitzungsprotokolle mit abgleichen
	// (eigener Unterordner neben der Sync-Datei, siehe syncx/archive.go).
	Archive     bool `json:"archive,omitempty"`
	ArchiveDays int  `json:"archive_days,omitempty"` // Aufbewahrung im Archiv, 0 = 90 Tage
	// ArchiveGoals / ArchiveCasts: auch den Zielverlauf bzw. Aufnahmen
	// (.cast im Download-Ordner) ins Archiv (je Rechner, Standard aus).
	ArchiveGoals bool `json:"archive_goals,omitempty"`
	ArchiveCasts bool `json:"archive_casts,omitempty"`
	// NoProfile: das Rechnerprofil dieses Rechners nicht in den Sync legen.
	NoProfile bool `json:"no_profile,omitempty"`
	// ProfileSig/ProfileAt: zuletzt in den Sync gelegtes Rechnerprofil
	// (Prüfsumme, Zeit), damit ein unverändertes Profil die Datei nicht neu schreibt.
	ProfileSig string    `json:"profile_sig,omitempty"`
	ProfileAt  time.Time `json:"profile_at,omitzero"`
	// KeychainSeen: Prüfsumme je Schlüsselbund-Konto, wie es hier zuletzt
	// stand (Settings.SyncKeychain). Nur eine Abweichung davon ist eine
	// Änderung auf diesem Rechner, die in den Sync geht.
	KeychainSeen map[string]string `json:"keychain_seen,omitempty"`
	LastSync     time.Time         `json:"last_sync,omitempty"`
	LastError    string            `json:"last_error,omitempty"`
	// CmdStats: Befehlsstatistik (Favoriten-Vorschläge) mit den anderen
	// Rechnern teilen. Zeiger: nil = nie gewählt (Standard an).
	CmdStats *bool `json:"cmd_stats,omitempty"`
	// Game: Spielstand und Hallen von Deimelis mitnehmen (eigene Dateien im
	// Archiv-Ordner, nie im Team-Paket). nil = nie gewählt (Standard an).
	Game *bool `json:"game,omitempty"`
	// Devices: Rechner im Sync und wann sie zuletzt abgeglichen haben
	// (Kopie aus der Sync-Datei, für die Übersicht im Assistenten).
	Devices map[string]time.Time `json:"devices,omitempty"`
}

// ShareCmdStats: Befehlsstatistik mit abgleichen?
func (c SyncConfig) ShareCmdStats() bool { return c.CmdStats == nil || *c.CmdStats }

// SyncGame: Deimelis-Spielstand mit abgleichen?
func (c SyncConfig) SyncGame() bool { return c.Game == nil || *c.Game }

// Enabled: ist Sync eingerichtet?
func (c SyncConfig) Enabled() bool { return c.Backend != SyncOff && c.Key.IsSet() }

// Data ist alles, was verschlüsselt auf der Platte liegt.
type Data struct {
	Version     int          `json:"version"`
	Connections []Connection `json:"connections"`
	Tunnels     []Tunnel     `json:"tunnels"`
	Runbooks    []Runbook    `json:"runbooks,omitempty"`
	Folders     []Folder     `json:"folders,omitempty"`
	LLM         LLMConfig    `json:"llm"`
	Settings    Settings     `json:"settings"`

	// Sync: Zeitstempel für die Zusammenführung pro Eintrag.
	LLMUpdatedAt      time.Time `json:"llm_updated_at,omitempty"`
	SettingsUpdatedAt time.Time `json:"settings_updated_at,omitempty"`
	// SettingsFieldAt: Änderungszeit je gemeinsamem Einstellungsfeld (Sync
	// pro Feld, syncx/settingsmerge.go); nil = noch keine, dann gilt
	// SettingsUpdatedAt für alle.
	SettingsFieldAt map[string]time.Time `json:"settings_field_at,omitempty"`
	Deleted         map[string]time.Time `json:"deleted,omitempty"` // ID → Löschzeit (Grabsteine)
	Sync            SyncConfig           `json:"sync,omitempty"`

	// Relays: gekoppelte Vermittler. Rein lokal wie Sync: jeder Rechner
	// koppelt sich selbst (eigener Geräteschlüssel), nie in der Sync-Datei.
	Relays []Relay `json:"relays,omitempty"`

	// ConnHere: Shell, Startordner und serielle Schnittstelle einer
	// Verbindung nur für diesen Rechner (ID → Werte). Rein lokal wie
	// LocalKeys; gehen vor den synchronisierten Werten der Verbindung.
	ConnHere map[string]ConnHere `json:"conn_here,omitempty"`

	// LocalKeys: Schlüsseldatei pro Verbindung (ID → Pfad), nur für diesen
	// Rechner. Rein lokal wie Sync, geht nie in die Sync-Datei. Hat Vorrang
	// vor Connection.KeyPath, wenn der Key hier woanders liegt als auf dem
	// Rechner, der die Verbindung angelegt hat.
	LocalKeys map[string]string `json:"local_keys,omitempty"`

	// TeamLinks: Team-Ordner (veröffentlichen bzw. abonnieren). Rein lokal:
	// Pfade sind je Rechner anders, das Team-Passwort bleibt auf dem Gerät.
	TeamLinks []TeamLink `json:"team_links,omitempty"`

	// RelayInfos: Vermittler, mit denen andere Rechner im Sync gekoppelt
	// sind, dieser aber nicht (Adresse ohne Geräteschlüssel, ui/relaysync.go).
	RelayInfos []RelayInfo `json:"relay_infos,omitempty"`
	// RelayAsks: Kopplungs-Anfragen über den Sync (ein Rechner mit
	// Verwaltungsrecht holt den Code für den anderen).
	RelayAsks []RelayAsk `json:"relay_asks,omitempty"`

	// Profiles: Rechnerprofile aller Rechner im Sync (Rechnername → Profil),
	// das eigene schreibt ui/profile.go vor jedem Abgleich neu.
	Profiles map[string]MachineProfile `json:"profiles,omitempty"`

	// Secrets: Schlüsselbund-Einträge für den Sync (nur mit
	// Settings.SyncKeychain, sonst leer). Konto wie im Schlüsselbund
	// („<Verbindungs-ID>/password“).
	Secrets []SyncSecret `json:"secrets,omitempty"`

	// GoalRuns: Zielverlauf (frühere Ziele je Verbindung). Rein lokal wie
	// TeamLinks: Befehle und Ergebnisse bleiben auf diesem Rechner.
	GoalRuns []GoalRun `json:"goal_runs,omitempty"`

	// SchedRuns: Laufverlauf der Zeitpläne (je Zeitplan die letzten Läufe).
	// Rein lokal: ein Zeitplan läuft nur auf einem Rechner.
	SchedRuns []SchedRun `json:"sched_runs,omitempty"`
}

// SchedRun: ein Lauf eines Zeitplans (Laufverlauf, store/schedruns.go).
type SchedRun struct {
	ID      string    `json:"id"`
	SchedID string    `json:"sched"`
	Name    string    `json:"name,omitempty"` // Name beim Lauf (falls der Zeitplan später gelöscht wird)
	At      time.Time `json:"at"`             // Start
	Took    int       `json:"took,omitempty"` // Sekunden
	OK      int       `json:"ok,omitempty"`
	Fail    int       `json:"fail,omitempty"`
	Text    string    `json:"text,omitempty"` // Ergebnis je Host, gekürzt
}

// SyncSecret: ein Geheimnis aus dem Schlüsselbund im Sync; je Konto
// gewinnt die neuere Änderung.
type SyncSecret struct {
	Account string    `json:"account"`
	Value   Secret    `json:"value"`
	At      time.Time `json:"at"`
}

// ConnID: zu welcher Verbindung das Konto gehört.
func (x SyncSecret) ConnID() string {
	if i := strings.IndexByte(x.Account, '/'); i > 0 {
		return x.Account[:i]
	}
	return x.Account
}

// GoalRun: ein früheres Ziel im Ziel-/Agent-/Plan-Modus (Zielverlauf).
type GoalRun struct {
	ID     string    `json:"id"`
	ConnID string    `json:"conn"`
	Goal   string    `json:"goal"`
	Mode   string    `json:"mode,omitempty"` // "" Ziel-Modus, "agent", "plan"
	Steps  []string  `json:"steps,omitempty"`
	Result string    `json:"result,omitempty"`
	State  string    `json:"state"` // "done", "stopped", "lost"
	At     time.Time `json:"at"`
	Took   int       `json:"took,omitempty"` // Sekunden
}

// CmdUse: wie oft ein Befehl auf einer Verbindung ohne Fehler lief
// (Befehlsstatistik für Favoriten-Vorschläge, store/cmdstats.go).
type CmdUse struct {
	Cmd     string    `json:"c"`
	N       int       `json:"n"`
	Last    time.Time `json:"t"`
	Offered bool      `json:"o,omitempty"` // Vorschlag schon einmal gezeigt
	Hidden  bool      `json:"h,omitempty"` // „nicht vorschlagen“
}

// CmdStatsSet: Befehlsstatistik eines Rechners im Sync. At = letzte
// Änderung auf diesem Rechner, Conns = Verbindungs-ID → Befehle.
type CmdStatsSet struct {
	At    time.Time           `json:"at"`
	Conns map[string][]CmdUse `json:"conns,omitempty"`
}

// ConnHere: rechnerabhängige Felder einer Verbindung, nur hier gültig.
type ConnHere struct {
	LocalShell string `json:"shell,omitempty"`
	LocalDir   string `json:"dir,omitempty"`
	SerialPort string `json:"serial,omitempty"`
}

// Rollen eines Team-Ordners.
const (
	TeamPublish   = "pub" // dieser Rechner schreibt das Team-Paket bei Änderungen neu
	TeamSubscribe = "sub" // dieser Rechner liest es regelmäßig und übernimmt Änderungen
)

// TeamLink ist ein Team-Paket in einem gemeinsamen Ordner (Netzlaufwerk,
// OneDrive, Teams) oder unter einer https-/WebDAV-Adresse.
type TeamLink struct {
	ID       string `json:"id"`
	Role     string `json:"role"` // TeamPublish | TeamSubscribe
	Name     string `json:"name"`
	Path     string `json:"path"` // Datei oder https://[user:pw@]host/…/x.sshteam
	TeamPass Secret `json:"team_pass"`

	// Veröffentlichen: was ins Paket geht. Folder = ganzer Ordner (auch
	// später dazugekommene Verbindungen), IDs = einzeln gewählte.
	Folder    string   `json:"folder,omitempty"`
	IDs       []string `json:"ids,omitempty"`
	From      string   `json:"from,omitempty"`
	Users     bool     `json:"users,omitempty"`
	QuickCmds bool     `json:"quick,omitempty"`
	Runbooks  bool     `json:"runbooks,omitempty"`
	Tunnels   bool     `json:"tunnels,omitempty"`

	// Abonnieren: wohin und was schon da ist.
	Into        string   `json:"into,omitempty"` // Zielordner, z. B. „Team“
	DefaultUser string   `json:"user,omitempty"` // für Verbindungen ohne Benutzernamen
	Have        []string `json:"have,omitempty"` // IDs, die zuletzt aus dem Paket kamen
	Skip        []string `json:"skip,omitempty"` // in der Vorschau abgewählt: nie übernehmen

	LastSum string `json:"last_sum,omitempty"` // Stand des zuletzt geschriebenen/gelesenen Pakets
	// LastFile: Prüfsumme der zuletzt veröffentlichten Datei (team.Sum);
	// liegt dort etwas anderes, hat jemand anderes veröffentlicht.
	LastFile string    `json:"last_file,omitempty"`
	LastRun  time.Time `json:"last_run,omitempty"` // letzte Änderung (geschrieben/übernommen)
	LastErr  string    `json:"last_err,omitempty"`

	// Im Sync (seit Format 15): PathOS = Pfad je Betriebssystem (OneDrive
	// liegt auf Mac und Windows woanders), Publisher = der eine Rechner, der
	// ein Paket veröffentlicht (die anderen kennen den Eintrag nur),
	// UpdatedAt = letzte Änderung der Einstellungen (nicht des Stands).
	PathOS    map[string]string `json:"path_os,omitempty"`
	Publisher string            `json:"publisher,omitempty"`
	UpdatedAt time.Time         `json:"updated_at,omitzero"`
}

// Def: der Teil eines Team-Ordners, der mit dem Sync geht (ohne den Stand
// dieses Rechners: was zuletzt kam, Prüfsummen, Fehler).
func (l TeamLink) Def() TeamLink {
	l.Have, l.LastSum, l.LastFile, l.LastRun, l.LastErr = nil, "", "", time.Time{}, ""
	return l
}

// WithState: Definition d mit dem Stand dieses Rechners aus l.
func (l TeamLink) WithState(d TeamLink) TeamLink {
	d.Have, d.LastSum, d.LastFile, d.LastRun, d.LastErr = l.Have, l.LastSum, l.LastFile, l.LastRun, l.LastErr
	return d
}

// PathNow: Ort des Pakets auf diesem Rechner (Pfad dieses Betriebssystems,
// sonst der allgemeine; ~/ steht für den eigenen Benutzerordner).
func (l TeamLink) PathNow() string {
	p := l.Path
	if x := l.PathOS[ThisOS()]; x != "" {
		p = x
	}
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			p = ExpandKeyPath(p, home)
		}
	}
	return p
}

// TeamLinkTombstone: Grabstein eines gelöschten Team-Ordners im Sync.
func TeamLinkTombstone(id string) string { return "team:" + id }

// Relay ist ein gekoppelter Vermittler.
type Relay struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`         // Anzeigename (vom Vermittler, änderbar)
	Kind   string    `json:"kind"`         // "sshtermy" | "spark"
	Base   string    `json:"base"`         // https://host[:port][/pfad]
	FP     string    `json:"fp,omitempty"` // Pin des Zertifikats (SHA-256 hex), leer = System-CAs
	Key    Secret    `json:"key"`          // Geräteschlüssel aus der Kopplung
	Device string    `json:"device"`       // Name dieses Rechners beim Vermittler
	Since  time.Time `json:"since"`
	// Admin: dieses Gerät darf beim Vermittler weitere Kopplungscodes holen.
	Admin bool `json:"admin,omitempty"`
	// Setup: vom Assistenten auf einem eigenen Server eingerichtet (Rückweg).
	Setup *RelaySetup `json:"setup,omitempty"`
}

// RelaySetup: was der Vermittler-Assistent auf dem Server angelegt hat.
type RelaySetup struct {
	ConnID string `json:"conn_id"`        // gespeicherte Verbindung zum Server
	Bin    bool   `json:"bin,omitempty"`  // /usr/local/bin/sshtermy stammt vom Assistenten
	Unit   string `json:"unit,omitempty"` // Name des systemd-Dienstes
}

// NewData: leerer Store mit Standardwerten.
func NewData() *Data {
	return &Data{Version: 1, LLM: DefaultLLM(), Settings: Settings{Theme: "nacht", UseDPAPI: true, Language: "de"}}
}

// Runbook ist ein gespeichertes Ziel zum Wiederverwenden. Steps sind die
// Befehle, die beim Speichern ausgeführt worden waren: Sie gehen dem Agenten
// als Vorlage mit, er passt sie an die aktuelle Lage an. Ausgeführt wird
// trotzdem jeder Schritt erst nach Bestätigung.
type Runbook struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Goal         string        `json:"goal"`
	Steps        []string      `json:"steps,omitempty"`
	Files        []RunbookFile `json:"files,omitempty"`         // Skripte aus dem Agent-Modus
	ConnectionID string        `json:"connection_id,omitempty"` // leer = für alle Verbindungen
	OS           string        `json:"os,omitempty"`            // System beim Speichern, nur als Hinweis
	CreatedAt    time.Time     `json:"created_at"`
	LastUsed     time.Time     `json:"last_used,omitempty"`
	Uses         int           `json:"uses,omitempty"`
	UpdatedAt    time.Time     `json:"updated_at,omitempty"` // letzte Änderung (Sync)
	// TeamChanged: ein abonnierter Team-Ordner hat die Schritte geändert und
	// noch niemand hat sie hier angesehen. Zeitpläne lassen es so lange liegen.
	TeamChanged bool `json:"team_changed,omitempty"`
}

// RunbookFile: eine Datei, die der Agent-Modus angelegt hat. Pfade in den
// Schritten nennen den Arbeitsordner als AgentDirToken.
type RunbookFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// AgentDirToken steht in gespeicherten Schritten für den Arbeitsordner des
// Agenten (jeder Lauf hat einen eigenen).
const AgentDirToken = "<ARBEITSORDNER>"

// Rev: Zeitstempel für den Sync (alte Einträge zählen mit dem Anlagedatum).
func (r Runbook) Rev() time.Time {
	if r.UpdatedAt.IsZero() {
		return r.CreatedAt
	}
	return r.UpdatedAt
}

// Schedule: Zeitplan für einen Broadcast oder ein Runbook (schedule.go in
// der Oberfläche). Läuft, solange sshTermy offen ist; wurde ein Termin
// verpasst, holt sshTermy ihn innerhalb von ScheduleCatchUp nach. Bleibt auf
// dem Rechner (nie im Sync), damit nicht zwei Rechner denselben Lauf starten.
type Schedule struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	At        string   `json:"at"`             // "HH:MM" Ortszeit
	Days      []int    `json:"days,omitempty"` // 0 = Sonntag … 6; leer = täglich
	Folder    string   `json:"folder,omitempty"`
	Conns     []string `json:"conns,omitempty"`
	Kind      string   `json:"kind,omitempty"` // "" = Befehle/Runbook, "backup" = Switch-Configs sichern, "logs" = Ordner-Scan
	RunbookID string   `json:"runbook_id,omitempty"`
	Steps     []string `json:"steps,omitempty"`  // ohne Runbook
	Prompt    string   `json:"prompt,omitempty"` // KI-Prüfung: Prüfauftrag in eigenen Worten
	// Checks: die Prüfbefehle, die du für Prompt bestätigt hast (ChecksFor).
	// Jeder Lauf nimmt genau diese; die KI wählt nicht bei jedem Lauf neu.
	Checks    []string  `json:"checks,omitempty"`
	ChecksFor string    `json:"checks_for,omitempty"`
	Off       bool      `json:"off,omitempty"`
	LastRun   time.Time `json:"last_run,omitempty"`
	LastOK    int       `json:"last_ok,omitempty"`
	LastFail  int       `json:"last_fail,omitempty"`
	LastText  string    `json:"last_text,omitempty"` // Ergebnis je Host, gekürzt
	// Machine: Rechner (Name wie beim Sync), auf dem der Zeitplan läuft.
	// Der Sync zeigt ihn überall, ausführen tut ihn nur dieser Rechner;
	// sonst liefe derselbe Job auf jedem Rechner. Leer = noch nicht
	// zugeordnet (vor v1.0.312), sshTermy setzt den eigenen Namen.
	Machine   string    `json:"machine,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"` // letzte Änderung (Sync: neuere gewinnt)
	// Known: Verbindungen im Ziel-Ordner, die du bestätigt hast (beim Speichern
	// oder mit Strg+A). Neue Hosts im Ordner – etwa aus einem Team-Abo – laufen
	// erst danach mit. nil = alter Zeitplan, beim nächsten Lauf übernommen.
	Known []string `json:"known,omitempty"`
}

// ChecksPinned: KI-Prüfung mit bestätigten Befehlen für den aktuellen Auftrag?
func (s Schedule) ChecksPinned() bool {
	return len(s.Checks) > 0 && s.ChecksFor == strings.TrimSpace(s.Prompt)
}

// RunsOn: läuft der Zeitplan auf dem Rechner mit diesem Namen?
func (s Schedule) RunsOn(device string) bool {
	return s.Machine == "" || strings.EqualFold(s.Machine, device)

}

// ScheduleBackup: Zeitplan sichert die running-config aller Switches im Ziel.
const ScheduleBackup = "backup"

// ScheduleLogs: Zeitplan macht einen Ordner-Scan der Logs (Log-Blick je Host).
const ScheduleLogs = "logs"

// ScheduleAI: Zeitplan lässt die KI rein lesend prüfen (Prompt).
const ScheduleAI = "ai"

// ScheduleVuln: Zeitplan prüft die Pakete aller Server im Ziel gegen OSV.
const ScheduleVuln = "osv"

// ScheduleCatchUp: so lange nach dem Termin wird ein verpasster Lauf nachgeholt.
// Was etwas ändert, holt sshTermy nur bis ScheduleLate nach (eine Wartung für
// 3 Uhr soll nicht mitten am Tag laufen); Lesendes bis ScheduleCatchUp.
const ScheduleCatchUp = 12 * time.Hour

// ScheduleLate: ab dieser Verspätung gilt ein Lauf als nachgeholt.
const ScheduleLate = 10 * time.Minute

// DueAt: Termin des Tages von now (zero, wenn heute kein Lauftag ist oder
// die Zeit unlesbar).
func (s Schedule) DueAt(now time.Time) time.Time {
	h, m, ok := ParseClock(s.At)
	if !ok {
		return time.Time{}
	}
	if len(s.Days) > 0 {
		hit := false
		for _, d := range s.Days {
			if d == int(now.Weekday()) {
				hit = true
			}
		}
		if !hit {
			return time.Time{}
		}
	}
	y, mo, d := now.Date()
	return time.Date(y, mo, d, h, m, 0, 0, now.Location())
}

// Due: jetzt laufen lassen?
func (s Schedule) Due(now time.Time) bool {
	if s.Off {
		return false
	}
	t := s.DueAt(now)
	return !t.IsZero() && !now.Before(t) && now.Sub(t) < ScheduleCatchUp && s.LastRun.Before(t)
}

// ParseClock liest "3:00", "03:00" oder "0300".
func ParseClock(v string) (h, m int, ok bool) {
	v = strings.TrimSpace(v)
	if len(v) == 4 && !strings.Contains(v, ":") {
		v = v[:2] + ":" + v[2:]
	}
	hs, ms, found := strings.Cut(v, ":")
	if !found {
		return 0, 0, false
	}
	var err1, err2 error
	h, err1 = strconv.Atoi(hs)
	m, err2 = strconv.Atoi(ms)
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 || len(ms) != 2 {
		return 0, 0, false
	}
	return h, m, true
}

// LogScanConfig: Einstellungen des Log-Blicks.
type LogScanConfig struct {
	Hours int        `json:"hours,omitempty"` // Zeitraum in Stunden, 0 = 24
	Noise []LogNoise `json:"noise,omitempty"` // als Rauschen ausgeblendet
	// Watch: Logwache – liest bei offenen Tabs mit und meldet neue Fehler.
	Watch bool `json:"watch,omitempty"`
	// WatchWarn: auch Warnungen melden (sonst ab Fehler).
	WatchWarn bool `json:"watch_warn,omitempty"`
}

// LogHours: Zeitraum des Log-Blicks.
func (c LogScanConfig) LogHours() int {
	if c.Hours <= 0 {
		return 24
	}
	return c.Hours
}

// VulnConfig: Sicherheitscheck (OSV).
type VulnConfig struct {
	// Mode: "online" (OSV-API, sendet Paketnamen und Versionen), "offline"
	// (Datenbank wird geladen, beim Prüfen geht nichts nach außen) oder
	// "" = noch nicht gewählt (sshTermy fragt beim ersten Mal).
	Mode string `json:"mode,omitempty"`
	// Mirror: eigener Spiegel des OSV-Speichers (Firmennetz ohne Internet).
	Mirror string `json:"mirror,omitempty"`
	// NoContainers: laufende Container nicht mitprüfen.
	NoContainers bool `json:"no_containers,omitempty"`
	// NVDKey: API-Schlüssel der NVD (Firmware-Hinweise; ohne geht es
	// langsamer). NVDURL: eigener Spiegel/Proxy der NVD-API.
	NVDKey Secret `json:"nvd_key,omitempty"`
	NVDURL string `json:"nvd_url,omitempty"`
	// Ignore: als „betrifft uns nicht“ ausgeblendet.
	Ignore []VulnIgnore `json:"ignore,omitempty"`
}

// Vuln-Quellen.
const (
	VulnOnline  = "online"
	VulnOffline = "offline"
)

// VulnIgnore: ein Paket mit seinen Lücken, das der Admin geprüft hat und das
// ihn nicht betrifft. Kommen neue Lücken dazu, zeigt sshTermy es wieder.
// Conn und Folder leer = überall.
type VulnIgnore struct {
	Pkg    string    `json:"pkg"`
	CVEs   []string  `json:"cves,omitempty"`
	Conn   string    `json:"conn,omitempty"`
	Folder string    `json:"folder,omitempty"`
	Reason string    `json:"reason,omitempty"`
	At     time.Time `json:"at,omitempty"`
}

// Hides: blendet die Regel das Paket mit diesen Lücken auf c aus?
func (n VulnIgnore) Hides(pkg string, cves []string, c Connection) bool {
	if n.Pkg != pkg {
		return false
	}
	switch {
	case n.Conn != "" && n.Conn != c.ID:
		return false
	case n.Conn == "" && n.Folder != "" && !InFolder(c.Group, n.Folder):
		return false
	}
	known := map[string]bool{}
	for _, x := range n.CVEs {
		known[x] = true
	}
	for _, x := range cves {
		if !known[x] {
			return false
		}
	}
	return true
}

// LogNoise: eine als Rauschen ausgeblendete Meldung. Conn und Folder leer =
// überall; Until leer = für immer.
type LogNoise struct {
	Key    string    `json:"key"`
	Title  string    `json:"title,omitempty"`
	Conn   string    `json:"conn,omitempty"`
	Folder string    `json:"folder,omitempty"`
	Until  time.Time `json:"until,omitempty"`
}

// Hides: blendet die Regel die Meldung key auf der Verbindung c aus?
func (n LogNoise) Hides(key string, c Connection, now time.Time) bool {
	if n.Key != key || (!n.Until.IsZero() && now.After(n.Until)) {
		return false
	}
	switch {
	case n.Conn != "":
		return n.Conn == c.ID
	case n.Folder != "":
		return InFolder(c.Group, n.Folder)
	}
	return true
}

// IsProduction: gilt die Verbindung als Produktivsystem? Standard ja; nur
// wer den Schutz im Formular abschaltet (GuardOff), bekommt ihn nicht. Der
// Gefahren-Check beim Tippen und der Agent sind hier strenger.
func IsProduction(c Connection) bool { return !c.GuardOff }

// LooksProduction: trägt die Verbindung „prod“ im Ordner, Tag oder Alias
// (oder den Tag „live“)? Nur fürs Aussehen: rote Statuszeile, Akzentfarbe.
func LooksProduction(c Connection) bool {
	has := func(s string) bool {
		l := strings.ToLower(s)
		return strings.Contains(l, "prod") || l == "live"
	}
	if has(c.Group) || strings.Contains(strings.ToLower(c.Alias), "prod") {
		return true
	}
	for _, t := range c.Tags {
		if has(t) {
			return true
		}
	}
	return false
}

// MachineProfile: was nur auf einem Rechner gilt, im Sync unter dessen
// Namen abgelegt (Rechnerprofil). Angewendet wird es nur auf Wunsch
// („Profil von Rechner X übernehmen“) oder auf demselben Rechner nach einer
// Neuinstallation. Geheimnisse stehen nicht darin.
type MachineProfile struct {
	At        time.Time           `json:"at"`
	OS        string              `json:"os,omitempty"` // domain.ThisOS() des Rechners
	Settings  LocalSettings       `json:"settings"`
	ConnHere  map[string]ConnHere `json:"conn_here,omitempty"`
	LocalKeys map[string]string   `json:"local_keys,omitempty"` // nur für denselben Rechner
	Tabs      []TabRef            `json:"tabs,omitempty"`       // gerade offene Tabs („weiter am anderen Rechner“)
}

// LocalSettings: die rechnerabhängigen Einstellungen (Settings ohne Sync).
type LocalSettings struct {
	KeysHere       map[string]string `json:"keys_here,omitempty"`
	Editor         string            `json:"editor,omitempty"`
	FontHere       bool              `json:"font_here,omitempty"`
	Header         HeaderConfig      `json:"header,omitzero"`
	PanelDock      string            `json:"panel_dock,omitempty"`
	PanelW         int               `json:"panel_w,omitempty"`
	PanelH         int               `json:"panel_h,omitempty"`
	FilesBeside    bool              `json:"files_beside,omitempty"`
	NoPaneStatus   bool              `json:"no_pane_status,omitempty"`
	FilesNoPeek    bool              `json:"files_no_peek,omitempty"`
	FileMarks      []string          `json:"file_marks,omitempty"`
	RestoreTabs    string            `json:"restore_tabs,omitempty"`
	NoMouse        bool              `json:"no_mouse,omitempty"`
	NoWindowGfx    bool              `json:"no_window_gfx,omitempty"`
	WindowProse    bool              `json:"window_prose,omitempty"`
	Debug          bool              `json:"debug,omitempty"`
	Audit          bool              `json:"audit,omitempty"`
	SyslogPort     int               `json:"syslog_port,omitempty"`
	SyslogAny      bool              `json:"syslog_any,omitempty"`
	CmdSetApproved map[string]string `json:"cmdset_approved,omitempty"`
}

// TabRef: ein offener Tab im Rechnerprofil (nur gespeicherte Verbindungen).
type TabRef struct {
	ConnID  string `json:"conn"`
	Mux     string `json:"mux,omitempty"` // tmux/screen: am anderen Rechner wieder anhängen
	MuxName string `json:"mux_name,omitempty"`
	Title   string `json:"title,omitempty"`
}

// LocalPart: die rechnerabhängigen Einstellungen für das Rechnerprofil.
// MCP, Teilen-Vorgaben, DPAPI, Nerd-Font-Probe und Version fehlen bewusst:
// Fernsteuerung und Vermittler-Wege gehören nicht auf einen anderen Rechner,
// der Rest hängt an Hardware oder Installation.
func (s Settings) LocalPart() LocalSettings {
	return LocalSettings{
		KeysHere: s.KeysHere, Editor: s.Editor, FontHere: s.FontHere, Header: s.Header,
		PanelDock: s.PanelDock, PanelW: s.PanelW, PanelH: s.PanelH, FilesBeside: s.FilesBeside,
		NoPaneStatus: s.NoPaneStatus, FilesNoPeek: s.FilesNoPeek, FileMarks: s.FileMarks,
		RestoreTabs: s.RestoreTabs, NoMouse: s.NoMouse, NoWindowGfx: s.NoWindowGfx, WindowProse: s.WindowProse,
		Debug: s.Debug, Audit: s.Audit, SyslogPort: s.SyslogPort, SyslogAny: s.SyslogAny,
		CmdSetApproved: s.CmdSetApproved,
	}
}

// ApplyLocal übernimmt ein Rechnerprofil. sameMachine: auch was nur auf
// genau diesem Rechner passt (gemerkte Ordner, Syslog-Port, Freigaben).
func (s *Settings) ApplyLocal(l LocalSettings, sameMachine bool) {
	s.KeysHere, s.Editor, s.FontHere, s.Header = l.KeysHere, l.Editor, l.FontHere, l.Header
	s.PanelDock, s.PanelW, s.PanelH, s.FilesBeside = l.PanelDock, l.PanelW, l.PanelH, l.FilesBeside
	s.NoPaneStatus, s.FilesNoPeek, s.RestoreTabs = l.NoPaneStatus, l.FilesNoPeek, l.RestoreTabs
	s.NoMouse, s.NoWindowGfx, s.WindowProse = l.NoMouse, l.NoWindowGfx, l.WindowProse
	s.Debug, s.Audit = l.Debug, s.Audit || l.Audit // Audit nie per Profil abschalten
	if sameMachine {
		s.FileMarks, s.SyslogPort, s.SyslogAny, s.CmdSetApproved = l.FileMarks, l.SyslogPort, l.SyslogAny, l.CmdSetApproved
	}
}

// RelayInfo: ein Vermittler im Sync, ohne Geräteschlüssel. Jeder Rechner
// koppelt sich selbst; die ID bleibt überall gleich, damit Verbindungen
// über den Vermittler (Connection.RelayID) auf jedem Rechner passen.
type RelayInfo struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Base      string    `json:"base"`
	FP        string    `json:"fp,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Info: der Teil eines gekoppelten Vermittlers, der mit dem Sync geht.
func (r Relay) Info() RelayInfo {
	return RelayInfo{ID: r.ID, Name: r.Name, Kind: r.Kind, Base: r.Base, FP: r.FP, UpdatedAt: r.Since}
}

// RelayTombstone: Grabstein eines Vermittlers, den alle Rechner vergessen sollen.
func RelayTombstone(id string) string { return "vermittler:" + id }

// RelayAsk: Rechner Device möchte sich mit Vermittler RelayID koppeln. Ein
// Rechner mit Verwaltungsrecht trägt Line ein (Kopplungszeile, 10 Minuten
// gültig); Device koppelt sich damit beim nächsten Abgleich selbst.
type RelayAsk struct {
	RelayID string    `json:"relay"`
	Device  string    `json:"device"`
	At      time.Time `json:"at"`
	Line    Secret    `json:"line,omitempty"`
	By      string    `json:"by,omitempty"` // Rechner, der den Code geholt hat
	Err     string    `json:"err,omitempty"`
	Done    bool      `json:"done,omitempty"`
}

// Key: eine Anfrage je Vermittler und Rechner.
func (r RelayAsk) Key() string { return r.RelayID + "/" + r.Device }
