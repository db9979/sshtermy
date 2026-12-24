// Package vscode öffnet einen Server in Visual Studio Code (Erweiterung
// Remote-SSH). VS Code baut die Verbindung selbst mit OpenSSH auf und liest
// dafür ~/.ssh/config. sshTermy schreibt die Einträge der Verbindungen, die
// man in VS Code öffnet, in eine eigene Datei ~/.ssh/sshtermy_config
// (Host sshtermy-…, mit Jump-Host als ProxyJump) und bindet sie einmal mit
// „Include sshtermy_config“ oben in ~/.ssh/config ein. Passwörter und
// eingebettete Schlüssel bleiben in sshTermy.
package vscode

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// FileName: Datei neben ~/.ssh/config.
const FileName = "sshtermy_config"

// IncludeLine: steht oben in ~/.ssh/config. Ohne Pfad sucht OpenSSH die
// Datei in ~/.ssh (auch unter Windows), Leerzeichen im Benutzernamen stören so nicht.
const IncludeLine = "Include " + FileName

const header = "# Written by sshTermy (Open in VS Code). Entries marked \"# sshtermy-id:\" are replaced the next time they are opened.\n"

// Host: Eintrag einer Verbindung für ~/.ssh/sshtermy_config.
type Host struct {
	ID       string
	Name     string // sshtermy-<alias>
	HostName string
	Port     int
	User     string
	Identity string // Schlüsseldatei (leer = Agent bzw. Standard-Schlüssel)
	Jump     string // Name des Jump-Hosts (sshtermy-…), leer = direkt
}

// Slug: „DGX Spark #2“ → „dgx-spark-2“.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case r == 'ä', r == 'ö', r == 'ü', r == 'ß':
			b.WriteString(map[rune]string{'ä': "ae", 'ö': "oe", 'ü': "ue", 'ß': "ss"}[r])
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// ErrUnsupported: Verbindung lässt sich nicht mit OpenSSH nachbauen.
var (
	ErrNotSSH = i18n.NewError("In VS Code öffnen geht nur mit SSH-Verbindungen")
	ErrRelay  = i18n.NewError("Verbindungen über einen Vermittler kann VS Code nicht öffnen (VS Code verbindet selbst mit OpenSSH)")
)

// Hosts baut die Einträge für c und seine Jump-Host-Kette (Ziel zuerst).
// keyPath liefert die Schlüsseldatei auf diesem Rechner ("" = keine).
// taken: Namen, die schon andere Verbindungen in der Datei tragen (ID → Name).
func Hosts(c domain.Connection, resolve func(string) (domain.Connection, bool), keyPath func(domain.Connection) string, taken map[string]string) ([]Host, error) {
	used := map[string]string{} // Name → ID
	for id, n := range taken {
		used[n] = id
	}
	var out []Host
	seen := map[string]bool{}
	name := func(x domain.Connection) string {
		if n, ok := taken[x.ID]; ok {
			return n
		}
		base := "sshtermy-" + Slug(x.Alias)
		if base == "sshtermy-" {
			base = "sshtermy-" + Slug(x.Host)
		}
		n := base
		for i := 2; ; i++ {
			if id, ok := used[n]; !ok || id == x.ID {
				break
			}
			n = base + "-" + strconv.Itoa(i)
		}
		used[n], taken[x.ID] = x.ID, n
		return n
	}
	for cur := c; ; {
		if cur.Protocol != domain.ProtoSSH {
			return nil, ErrNotSSH
		}
		if cur.ViaRelay() {
			return nil, ErrRelay
		}
		if seen[cur.ID] || len(out) > 8 {
			return nil, errors.New(i18n.T("Jump-Host-Schleife"))
		}
		seen[cur.ID] = true
		h := Host{ID: cur.ID, Name: name(cur), HostName: strings.Trim(cur.Host, "[]"), Port: cur.Port, User: cur.Username}
		if cur.Auth == domain.AuthKeyFile && keyPath != nil {
			h.Identity = keyPath(cur)
		}
		if cur.JumpHostID == "" {
			out = append(out, h)
			break
		}
		j, ok := resolve(cur.JumpHostID)
		if !ok {
			return nil, errors.New(i18n.T("Jump-Host nicht gefunden"))
		}
		h.Jump = name(j)
		out = append(out, h)
		cur = j
	}
	return out, nil
}

// quote: OpenSSH-Werte mit Leerzeichen in Anführungszeichen.
func quote(s string) string {
	if strings.ContainsAny(s, " \t\"#") {
		return `"` + strings.ReplaceAll(s, `"`, ``) + `"`
	}
	return s
}

// clean: keine Zeilenumbrüche aus Feldern in die Datei (sonst ließen sich
// fremde Optionen wie ProxyCommand einschleusen).
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == 0 {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
}

// Block: Text eines Eintrags.
func (h Host) Block() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# sshtermy-id: %s\n", clean(h.ID))
	fmt.Fprintf(&b, "Host %s\n", clean(h.Name))
	fmt.Fprintf(&b, "  HostName %s\n", quote(clean(h.HostName)))
	if h.Port != 0 && h.Port != 22 {
		fmt.Fprintf(&b, "  Port %d\n", h.Port)
	}
	if u := clean(h.User); u != "" {
		fmt.Fprintf(&b, "  User %s\n", quote(u))
	}
	if k := clean(h.Identity); k != "" {
		fmt.Fprintf(&b, "  IdentityFile %s\n", quote(filepath.ToSlash(k)))
	}
	if h.Jump != "" {
		fmt.Fprintf(&b, "  ProxyJump %s\n", clean(h.Jump))
	}
	return b.String()
}

// Parse: Einträge der Datei (ID → Block-Text) und ihre Namen (ID → Name).
func Parse(content string) (blocks, names map[string]string) {
	blocks, names = map[string]string{}, map[string]string{}
	id := ""
	var cur strings.Builder
	flush := func() {
		if id != "" {
			blocks[id] = cur.String()
		}
		cur.Reset()
	}
	for _, line := range strings.SplitAfter(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(t, "# sshtermy-id:"); ok {
			flush()
			id = strings.TrimSpace(v)
		}
		if id == "" {
			continue // Kopf
		}
		if n, ok := strings.CutPrefix(t, "Host "); ok {
			names[id] = strings.TrimSpace(n)
		}
		if t == "" {
			continue
		}
		cur.WriteString(strings.TrimRight(line, "\n") + "\n")
	}
	flush()
	return blocks, names
}

// Merge: Datei mit den neuen Einträgen (andere bleiben, wie sie sind).
func Merge(content string, hosts []Host) string {
	blocks, _ := Parse(content)
	for _, h := range hosts {
		blocks[h.ID] = h.Block()
	}
	ids := make([]string, 0, len(blocks))
	for id := range blocks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return blockName(blocks[ids[i]]) < blockName(blocks[ids[j]]) })
	var b strings.Builder
	b.WriteString(header)
	for _, id := range ids {
		b.WriteString("\n" + blocks[id])
	}
	return b.String()
}

func blockName(block string) string {
	for _, l := range strings.Split(block, "\n") {
		if n, ok := strings.CutPrefix(strings.TrimSpace(l), "Host "); ok {
			return n
		}
	}
	return ""
}

// HasInclude: ~/.ssh/config bindet die Datei schon ein (vor dem ersten
// Host-/Match-Block, nur dort gilt sie für alle Namen).
func HasInclude(cfg string) bool {
	for _, l := range strings.Split(strings.ReplaceAll(cfg, "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch strings.ToLower(f[0]) {
		case "host", "match":
			return false
		case "include":
			for _, p := range f[1:] {
				if base := filepath.Base(filepath.FromSlash(strings.Trim(p, `"`))); base == FileName {
					return true
				}
			}
		}
	}
	return false
}

// WithInclude: Inhalt von ~/.ssh/config mit der Include-Zeile ganz oben.
func WithInclude(cfg string) string {
	if HasInclude(cfg) {
		return cfg
	}
	nl := "\n"
	if strings.Contains(cfg, "\r\n") {
		nl = "\r\n"
	}
	return "# sshTermy: connections for Open in VS Code" + nl + IncludeLine + nl + nl + cfg
}

// Paths: ~/.ssh/config und ~/.ssh/sshtermy_config.
func Paths() (cfg, own string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(home, ".ssh")
	return filepath.Join(dir, "config"), filepath.Join(dir, FileName), nil
}

// NeedsInclude: ~/.ssh/config muss noch ergänzt werden.
func NeedsInclude() bool {
	cfg, _, err := Paths()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(cfg)
	if err != nil {
		return true
	}
	return !HasInclude(string(b))
}

// Write schreibt die Einträge und ergänzt die Include-Zeile.
func Write(hosts []Host) error {
	cfg, own, err := Paths()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		return err
	}
	old, _ := os.ReadFile(own)
	if err := writeFile(own, Merge(string(old), hosts)); err != nil {
		return err
	}
	cur, err := os.ReadFile(cfg)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if HasInclude(string(cur)) {
		return nil
	}
	return writeFile(cfg, WithInclude(string(cur)))
}

// Taken: Namen, die die Datei schon vergeben hat (ID → Name).
func Taken() map[string]string {
	_, own, err := Paths()
	if err != nil {
		return map[string]string{}
	}
	b, _ := os.ReadFile(own)
	_, names := Parse(string(b))
	return names
}

// writeFile: erst daneben schreiben, dann umbenennen (halbe Datei wäre für ssh fatal).
func writeFile(path, body string) error {
	tmp := path + ".sshtermy-tmp"
	if err := os.WriteFile(tmp, []byte(body), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// ---------------------------------------------------------------- Starten

type env struct {
	goos   string
	look   func(string) (string, error)
	exists func(string) bool
	getenv func(string) string
}

func sysEnv() env {
	return env{goos: runtime.GOOS, look: exec.LookPath, exists: func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	}, getenv: os.Getenv}
}

// findCLI: Befehl „code“ (oder Insiders/VSCodium), auch wenn er nicht im
// PATH liegt (Mac: „Shell Command“ nie installiert).
func findCLI(e env) string {
	for _, n := range []string{"code", "code-insiders", "codium"} {
		if p, err := e.look(n); err == nil {
			return p
		}
	}
	var cands []string
	switch e.goos {
	case "darwin":
		for _, app := range []string{"Visual Studio Code", "Visual Studio Code - Insiders", "VSCodium"} {
			bin := "code"
			if app == "VSCodium" {
				bin = "codium"
			}
			cands = append(cands, "/Applications/"+app+".app/Contents/Resources/app/bin/"+bin)
			if h := e.getenv("HOME"); h != "" {
				cands = append(cands, h+"/Applications/"+app+".app/Contents/Resources/app/bin/"+bin)
			}
		}
	case "windows":
		if l := e.getenv("LOCALAPPDATA"); l != "" {
			cands = append(cands, l+`\Programs\Microsoft VS Code\bin\code.cmd`)
		}
		if p := e.getenv("ProgramFiles"); p != "" {
			cands = append(cands, p+`\Microsoft VS Code\bin\code.cmd`)
		}
	default:
		cands = append(cands, "/usr/share/code/bin/code", "/snap/bin/code")
	}
	for _, c := range cands {
		if e.exists(c) {
			return c
		}
	}
	return ""
}

// Args: Argumente für „code“, path leer = VS Code fragt nach dem Ordner.
func Args(host, path string) []string {
	args := []string{"--remote", "ssh-remote+" + host}
	if path != "" {
		args = append(args, path)
	}
	return args
}

// URL: vscode://-Adresse, falls es den Befehl „code“ nicht gibt. Sie braucht
// einen Ordner; ohne Angabe das Home des Benutzers.
func URL(host, path, user string) string {
	if path == "" {
		path = HomeGuess(user)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // Windows-Server: /C:/Users/…
	}
	u := url.URL{Scheme: "vscode", Host: "vscode-remote", Path: "/ssh-remote+" + host + path}
	return u.String()
}

// HomeGuess: Home-Ordner, wenn der Server ihn nicht verraten hat.
func HomeGuess(user string) string {
	switch user {
	case "", "root":
		return "/root"
	}
	return "/home/" + user
}

// Open startet VS Code für host (Name aus ~/.ssh/sshtermy_config).
// openURL wird genommen, wenn es den Befehl „code“ nicht gibt.
func Open(host, path, user string, start func([]string, bool) error, openURL func(string) error) error {
	if cli := findCLI(sysEnv()); cli != "" {
		return start(append([]string{cli}, Args(host, path)...), false)
	}
	if err := openURL(URL(host, path, user)); err != nil {
		return errors.New(i18n.T("VS Code nicht gefunden. Bitte VS Code mit der Erweiterung „Remote - SSH“ installieren."))
	}
	return nil
}

// OpenLocal: Ordner auf diesem Rechner in VS Code (lokale Shell).
func OpenLocal(dir string, start func([]string, bool) error) error {
	cli := findCLI(sysEnv())
	if cli == "" {
		return errors.New(i18n.T("VS Code nicht gefunden (Befehl „code“)."))
	}
	args := []string{cli}
	if dir != "" {
		args = append(args, dir)
	}
	return start(args, false)
}
