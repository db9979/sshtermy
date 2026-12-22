package sshx

// Prüfen gegen known_hosts-Inhalt im Speicher. x/crypto/ssh/knownhosts liest
// nur Dateien; seit die Datei verschlüsselt liegt (known_hosts.enc), prüft
// sshTermy selbst, mit denselben Regeln wie knownhosts.New (Muster mit * ? !,
// [host]:port, gehashte Namen |1|…, @cert-authority, @revoked) und denselben
// Fehlertypen (*knownhosts.KeyError, *knownhosts.RevokedError), damit die
// Rückfragen unverändert funktionieren. Aufbau nach
// golang.org/x/crypto/ssh/knownhosts (BSD-Lizenz, The Go Authors).

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type khAddr struct{ host, port string }

func (a khAddr) String() string {
	h := a.host
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	return h + ":" + a.port
}

type khPattern struct {
	negate bool
	addr   khAddr
}

type khLine struct {
	cert   bool
	pats   []khPattern // leer bei gehashtem Namen
	salt   []byte      // gehashter Name: HMAC-SHA1(salt, Name)
	hash   []byte
	key    knownhosts.KnownKey
	hashed bool
}

type khDB struct {
	revoked map[string]*knownhosts.KnownKey
	lines   []khLine
}

const khFile = "known_hosts"

// parseKH liest known_hosts-Inhalt; ungültige Zeilen werden übersprungen.
func parseKH(content []byte) *khDB {
	db := &khDB{revoked: map[string]*knownhosts.KnownKey{}}
	for i, raw := range bytes.Split(content, []byte("\n")) {
		line := bytes.Trim(raw, " \t\r")
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		marker, hosts, key, _, _, err := ssh.ParseKnownHosts(line)
		if err != nil || len(hosts) == 0 {
			continue
		}
		kk := knownhosts.KnownKey{Key: key, Filename: khFile, Line: i + 1}
		if marker == "revoked" {
			db.revoked[plainBlob(key)] = &kk
			continue
		}
		l := khLine{cert: marker == "cert-authority", key: kk}
		if strings.HasPrefix(hosts[0], "|") {
			salt, hash, ok := decodeKHHash(hosts[0])
			if !ok {
				continue
			}
			l.hashed, l.salt, l.hash = true, salt, hash
		} else if l.pats = khPatterns(hosts); l.pats == nil {
			continue
		}
		db.lines = append(db.lines, l)
	}
	return db
}

func decodeKHHash(s string) (salt, hash []byte, ok bool) {
	c := strings.Split(s, "|")
	if len(c) != 4 || c[1] != "1" {
		return nil, nil, false
	}
	salt, err1 := base64.StdEncoding.DecodeString(c[2])
	hash, err2 := base64.StdEncoding.DecodeString(c[3])
	return salt, hash, err1 == nil && err2 == nil
}

func khPatterns(hosts []string) []khPattern {
	var out []khPattern
	for _, p := range hosts {
		if p == "" {
			continue
		}
		var pat khPattern
		if p[0] == '!' {
			pat.negate, p = true, p[1:]
			if p == "" {
				return nil
			}
		}
		h, port, err := net.SplitHostPort(p)
		if err != nil {
			if p[0] == '[' {
				return nil
			}
			h, port = p, "22"
		}
		pat.addr = khAddr{h, port}
		out = append(out, pat)
	}
	return out
}

func (l *khLine) match(a khAddr) bool {
	if l.hashed {
		m := hmac.New(sha1.New, l.salt)
		m.Write([]byte(knownhosts.Normalize(a.String())))
		return hmac.Equal(m.Sum(nil), l.hash)
	}
	matched := false
	for _, p := range l.pats {
		if !wildcard(p.addr.host, a.host) || p.addr.port != a.port {
			continue
		}
		if p.negate {
			return false
		}
		matched = true
	}
	return matched
}

// wildcard: * und ? wie bei OpenSSH (ohne Rücksicht auf Trennzeichen).
func wildcard(pat, s string) bool {
	for {
		if pat == "" {
			return s == ""
		}
		if s == "" {
			return false
		}
		if pat[0] == '*' {
			if len(pat) == 1 {
				return true
			}
			for j := range len(s) {
				if wildcard(pat[1:], s[j:]) {
					return true
				}
			}
			return false
		}
		if pat[0] != '?' && pat[0] != s[0] {
			return false
		}
		pat, s = pat[1:], s[1:]
	}
}

func plainBlob(k ssh.PublicKey) string {
	if c, ok := k.(*ssh.Certificate); ok {
		return string(c.Key.Marshal())
	}
	return string(k.Marshal())
}

func (db *khDB) check(address string, remote net.Addr, key ssh.PublicKey) error {
	if r := db.revoked[plainBlob(key)]; r != nil {
		return &knownhosts.RevokedError{Revoked: *r}
	}
	target := address
	if target == "" {
		target = remote.String()
	}
	h, p, err := net.SplitHostPort(target)
	if err != nil {
		return err
	}
	a := khAddr{h, p}
	ke := &knownhosts.KeyError{}
	for i := range db.lines {
		l := &db.lines[i]
		if l.cert || !l.match(a) {
			continue
		}
		ke.Want = append(ke.Want, l.key)
		if bytes.Equal(l.key.Key.Marshal(), key.Marshal()) {
			return nil
		}
	}
	return ke
}

func (db *khDB) isHostAuthority(auth ssh.PublicKey, address string) bool {
	h, p, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	a := khAddr{h, p}
	for i := range db.lines {
		l := &db.lines[i]
		if l.cert && bytes.Equal(l.key.Key.Marshal(), auth.Marshal()) && l.match(a) {
			return true
		}
	}
	return false
}

func (db *khDB) isRevoked(c *ssh.Certificate) bool {
	return db.revoked[plainBlob(c)] != nil || db.revoked[plainBlob(c.SignatureKey)] != nil
}

// callback: wie knownhosts.New, nur aus dem Speicher.
func (db *khDB) callback() ssh.HostKeyCallback {
	cc := ssh.CertChecker{IsHostAuthority: db.isHostAuthority, IsRevoked: db.isRevoked, HostKeyFallback: db.check}
	return cc.CheckHostKey
}
