// Package rdesk startet das Remotedesktop-Programm des Rechners (RDP oder
// VNC) für ein Ziel, das sshTermy meist vorher durch einen SSH-Tunnel
// erreichbar gemacht hat. sshTermy zeichnet den Desktop nicht selbst: Das
// Programm des Systems (mstsc, Windows App, Bildschirmfreigabe, Remmina,
// FreeRDP, TigerVNC …) kann das besser und kennt Drucker, Ton und Laufwerke.
package rdesk

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Kind: Art des Desktops.
type Kind string

const (
	RDP Kind = "rdp" // Remotedesktop (Windows, xrdp)
	VNC Kind = "vnc" // VNC (Linux, macOS-Bildschirmfreigabe, Raspberry Pi)
)

// DefaultPort: 3389 für RDP, 5900 für VNC.
func DefaultPort(k Kind) int {
	if k == VNC {
		return 5900
	}
	return 3389
}

// Spec: Einstellung einer Verbindung im Feld „Desktop“, z. B. „rdp“,
// „vnc:5901“, „rdp:3390 direkt“ oder „aus“. Leer = automatisch.
type Spec struct {
	Kind   Kind // leer = automatisch (Windows → RDP, sonst VNC)
	Port   int  // 0 = Standard der Art
	Direct bool // ohne SSH-Tunnel direkt verbinden
	Off    bool // kein Desktop für diese Verbindung
}

// Parse liest das Feld. Erlaubt sind Art (rdp, vnc), Art:Port, eine bloße
// Portnummer, „direkt“/„direct“ und „aus“/„off“/„none“, getrennt durch
// Leerzeichen oder Komma.
func Parse(s string) (Spec, error) {
	var sp Spec
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ' ' || r == ',' || r == ';' }) {
		kind, port, hasPort := strings.Cut(w, ":")
		switch kind {
		case "rdp", "mstsc", "remotedesktop":
			sp.Kind = RDP
		case "vnc":
			sp.Kind = VNC
		case "direkt", "direct":
			sp.Direct = true
			continue
		case "aus", "off", "none", "nein", "no", "-":
			sp.Off = true
			continue
		case "auto", "automatisch":
			continue
		default:
			if hasPort {
				return Spec{}, fmt.Errorf(i18n.T("Desktop: „%s“ verstehe ich nicht (Beispiele: rdp, vnc:5901, rdp:3390 direkt, aus)"), w)
			}
			port, hasPort = kind, true
		}
		if hasPort {
			n, err := strconv.Atoi(port)
			if err != nil || n < 1 || n > 65535 {
				return Spec{}, fmt.Errorf(i18n.T("Desktop: Port „%s“ ist ungültig"), port)
			}
			sp.Port = n
		}
	}
	return sp, nil
}

// String: Schreibweise fürs Feld („“ für automatisch).
func (s Spec) String() string {
	if s.Off {
		return "aus"
	}
	var out []string
	switch {
	case s.Kind != "" && s.Port != 0 && s.Port != DefaultPort(s.Kind):
		out = append(out, fmt.Sprintf("%s:%d", s.Kind, s.Port))
	case s.Kind != "":
		out = append(out, string(s.Kind))
	case s.Port != 0:
		out = append(out, strconv.Itoa(s.Port))
	}
	if s.Direct {
		out = append(out, "direkt")
	}
	return strings.Join(out, " ")
}

// PortFor: eingestellter Port oder der Standard der Art.
func (s Spec) PortFor(k Kind) int {
	if s.Port != 0 {
		return s.Port
	}
	return DefaultPort(k)
}

// Target: was das Programm öffnen soll.
type Target struct {
	Kind     Kind
	Host     string // bei Tunnel 127.0.0.1 (Windows: 127.0.0.2, siehe UI)
	Port     int
	User     string // vorbelegter Benutzer (darf leer sein)
	Title    string // Name für die .rdp-Datei
	Tunneled bool   // läuft durch einen SSH-Tunnel (Zertifikat passt dann nie zum Namen)
}

func (t Target) hostPort() string {
	h := t.Host
	if strings.Contains(h, ":") && !strings.HasPrefix(h, "[") {
		h = "[" + h + "]"
	}
	return h + ":" + strconv.Itoa(t.Port)
}

// vncAddr: TigerVNC/RealVNC/TightVNC lesen „host::port“ als TCP-Port
// (ein Doppelpunkt wäre die Bildschirmnummer, 5900 + n).
func (t Target) vncAddr() string {
	h := t.Host
	if strings.Contains(h, ":") && !strings.HasPrefix(h, "[") {
		h = "[" + h + "]"
	}
	return h + "::" + strconv.Itoa(t.Port)
}

// plan: was gestartet wird (Programm samt Argumenten) und welche .rdp-Datei
// dafür angelegt werden muss.
type plan struct {
	argv    []string
	rdpFile string // Inhalt einer .rdp-Datei, die argv[len-1] ersetzt ("" = keine)
	wait    bool   // kurz warten und Fehler melden (open/xdg-open kehren sofort zurück)
}

// env: Zugriff aufs System, in Tests ersetzbar.
type env struct {
	goos   string
	look   func(string) (string, error)
	exists func(string) bool
	getenv func(string) string
}

func sysEnv() env {
	return env{
		goos: runtime.GOOS,
		look: exec.LookPath,
		exists: func(p string) bool {
			_, err := os.Stat(p)
			return err == nil
		},
		getenv: os.Getenv,
	}
}

// ErrNoClient: auf diesem Rechner fehlt ein passendes Programm.
type ErrNoClient struct{ Kind Kind }

func (e ErrNoClient) Error() string {
	switch {
	case e.Kind == VNC && runtime.GOOS == "windows":
		return i18n.T("Kein VNC-Programm gefunden. Bitte z. B. TigerVNC, RealVNC Viewer oder TightVNC installieren.")
	case e.Kind == VNC:
		return i18n.T("Kein VNC-Programm gefunden. Bitte z. B. Remmina oder TigerVNC (vncviewer) installieren.")
	case runtime.GOOS == "darwin":
		return i18n.T("Für Remotedesktop braucht der Mac die kostenlose „Windows App“ von Microsoft (App Store).")
	}
	return i18n.T("Kein Remotedesktop-Programm gefunden. Bitte z. B. Remmina oder FreeRDP installieren.")
}

const placeholder = "\x00rdp" // wird durch den Pfad der .rdp-Datei ersetzt

func makePlan(e env, t Target) (plan, error) {
	if t.Kind == VNC {
		return vncPlan(e, t)
	}
	return rdpPlan(e, t)
}

func rdpPlan(e env, t Target) (plan, error) {
	file := rdpFile(t)
	switch e.goos {
	case "windows":
		// mstsc gehört zu jedem Windows. Die Datei trägt den Benutzer vor.
		return plan{argv: []string{"mstsc.exe", placeholder}, rdpFile: file}, nil
	case "darwin":
		// Öffnet „Windows App“ (früher Microsoft Remote Desktop).
		return plan{argv: []string{"open", placeholder}, rdpFile: file, wait: true}, nil
	}
	cert := "/cert:tofu"
	if t.Tunneled {
		cert = "/cert:ignore" // Name ist 127.0.0.1, der Tunnel prüft den Server schon
	}
	if p, err := e.look("remmina"); err == nil {
		return plan{argv: []string{p, "-c", placeholder}, rdpFile: file}, nil
	}
	// SDL-Fassungen fragen das Passwort in einem Fenster, xfreerdp im Terminal.
	for _, name := range []string{"sdl-freerdp3", "sdl-freerdp", "xfreerdp3", "xfreerdp", "wlfreerdp3", "wlfreerdp"} {
		if p, err := e.look(name); err == nil {
			argv := []string{p, "/v:" + t.hostPort(), "/dynamic-resolution", cert}
			if t.User != "" {
				argv = append(argv, "/u:"+t.User)
			}
			return plan{argv: argv}, nil
		}
	}
	if p, err := e.look("krdc"); err == nil {
		return plan{argv: []string{p, "rdp://" + userAt(t.User) + t.hostPort()}}, nil
	}
	if p, err := e.look("xdg-open"); err == nil {
		return plan{argv: []string{p, placeholder}, rdpFile: file, wait: true}, nil
	}
	return plan{}, ErrNoClient{RDP}
}

func vncPlan(e env, t Target) (plan, error) {
	url := "vnc://" + userAt(t.User) + t.hostPort()
	switch e.goos {
	case "darwin":
		// Bildschirmfreigabe ist auf jedem Mac dabei.
		return plan{argv: []string{"open", url}, wait: true}, nil
	case "windows":
		for _, name := range []string{"vncviewer.exe", "tvnviewer.exe"} {
			if p, err := e.look(name); err == nil {
				return plan{argv: []string{p, t.vncAddr()}}, nil
			}
		}
		for _, root := range []string{e.getenv("ProgramFiles"), e.getenv("ProgramFiles(x86)")} {
			if root == "" {
				continue
			}
			for _, rel := range []string{`TigerVNC\vncviewer.exe`, `RealVNC\VNC Viewer\vncviewer.exe`, `TightVNC\tvnviewer.exe`, `uvnc bvba\UltraVNC\vncviewer.exe`} {
				if p := root + `\` + rel; e.exists(p) {
					return plan{argv: []string{p, t.vncAddr()}}, nil
				}
			}
		}
		return plan{}, ErrNoClient{VNC}
	}
	if p, err := e.look("remmina"); err == nil {
		return plan{argv: []string{p, "-c", url}}, nil
	}
	for _, name := range []string{"vncviewer", "gvncviewer"} {
		if p, err := e.look(name); err == nil {
			return plan{argv: []string{p, t.vncAddr()}}, nil
		}
	}
	if p, err := e.look("krdc"); err == nil {
		return plan{argv: []string{p, url}}, nil
	}
	if p, err := e.look("xdg-open"); err == nil {
		return plan{argv: []string{p, url}, wait: true}, nil
	}
	return plan{}, ErrNoClient{VNC}
}

func userAt(u string) string {
	if u == "" {
		return ""
	}
	// \ in „FIRMA\name“ wäre in einer URL kaputt
	return strings.NewReplacer("@", "%40", "\\", "%5C", ":", "%3A", "/", "%2F").Replace(u) + "@"
}

// rdpFile: kleinste .rdp-Datei, die mstsc, Windows App und Remmina lesen.
func rdpFile(t Target) string {
	var b strings.Builder
	b.WriteString("full address:s:" + t.hostPort() + "\r\n")
	if t.User != "" {
		b.WriteString("username:s:" + t.User + "\r\n")
	}
	b.WriteString("screen mode id:i:1\r\n") // im Fenster, nicht Vollbild
	b.WriteString("dynamic resolution:i:1\r\n")
	if t.Tunneled {
		// Das Zertifikat lautet auf den Servernamen, verbunden wird mit
		// 127.0.0.x: warnen, aber verbinden lassen.
		b.WriteString("authentication level:i:2\r\n")
	}
	return b.String()
}

// Launch startet das Programm im Hintergrund. Es läuft unabhängig von
// sshTermy weiter (eigene Sitzung, keine Ein-/Ausgabe ins Terminal).
func Launch(t Target) error {
	p, err := makePlan(sysEnv(), t)
	if err != nil {
		return err
	}
	argv := p.argv
	if p.rdpFile != "" {
		path, err := writeRDP(t, p.rdpFile)
		if err != nil {
			return err
		}
		for i, a := range argv {
			if a == placeholder {
				argv[i] = path
			}
		}
	}
	if err := start(argv, p.wait); err != nil {
		if p.wait && !(t.Kind == VNC && runtime.GOOS == "darwin") {
			return ErrNoClient{t.Kind} // open/xdg-open: kein Programm für .rdp bzw. vnc://
		}
		return err
	}
	return nil
}

// writeRDP legt die Datei im Temp-Ordner ab. Sie enthält kein Passwort und
// wird nach zwei Minuten wieder gelöscht (das Programm hat sie dann gelesen).
func writeRDP(t Target, body string) (string, error) {
	dir, err := os.MkdirTemp("", "sshtermy-rdp-")
	if err != nil {
		return "", err
	}
	name := fileSafe(t.Title)
	if name == "" {
		name = "desktop"
	}
	path := filepath.Join(dir, name+".rdp")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return "", err
	}
	time.AfterFunc(2*time.Minute, func() { _ = os.RemoveAll(dir) })
	return path, nil
}

func fileSafe(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), ".-")
}

// start: Programm ablösen. wait = Starter wie open/xdg-open, die gleich
// zurückkehren und mit dem Rückgabewert melden, ob es ein Programm gab.
func start(argv []string, wait bool) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	detach(cmd)
	if wait {
		out, err := cmd.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			return errors.New(msg)
		}
		return nil
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // Prozess abholen, sonst bleibt ein Zombie
	return nil
}

// Start ist für andere Pakete (VS Code): Programm abgelöst starten.
func Start(argv []string, wait bool) error { return start(argv, wait) }
