package sshx

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

// AlgoMismatch: woran die Aushandlung gescheitert ist (Stufe) und was beide
// Seiten angeboten haben. Für eine lesbare Fehlerkarte statt der langen
// Go-Meldung „no common algorithm for …; we offered: […], peer offered: […]“.
type AlgoMismatch struct {
	Stage  string   // kex, hostkey, cipher, mac, compression
	What   string   // Originalname aus x/crypto („client to server cipher“ …)
	Ours   []string // was sshTermy anbietet
	Theirs []string // was der Server anbietet
}

var algoRe = regexp.MustCompile(`no common algorithm for ([a-z ]+?); we offered: \[(.*?)\], peer offered: \[(.*?)\]`)

// ParseAlgoMismatch erkennt den Fehler auch, wenn er nur als Text
// weitergereicht wurde (Jump-Host, Vermittler, Testen im Formular).
func ParseAlgoMismatch(err error) (AlgoMismatch, bool) {
	if err == nil {
		return AlgoMismatch{}, false
	}
	var ane *ssh.AlgorithmNegotiationError
	if errors.As(err, &ane) {
		return AlgoMismatch{Stage: algoStage(ane.What), What: ane.What, Ours: ane.SupportedAlgorithms, Theirs: ane.RequestedAlgorithms}, true
	}
	m := algoRe.FindStringSubmatch(err.Error())
	if m == nil {
		return AlgoMismatch{}, false
	}
	return AlgoMismatch{Stage: algoStage(m[1]), What: m[1], Ours: quotedList(m[2]), Theirs: quotedList(m[3])}, true
}

func algoStage(what string) string {
	switch {
	case strings.Contains(what, "key exchange"):
		return "kex"
	case strings.Contains(what, "host key"):
		return "hostkey"
	case strings.Contains(what, "cipher"):
		return "cipher"
	case strings.Contains(what, "MAC"), strings.Contains(what, "mac"):
		return "mac"
	case strings.Contains(what, "compression"):
		return "compression"
	}
	return "other"
}

// quotedList: `"a" "b"` (Go-%q einer []string) → [a b].
func quotedList(s string) []string {
	var out []string
	for _, f := range regexp.MustCompile(`"(?:[^"\\]|\\.)*"`).FindAllString(s, -1) {
		if u, err := strconv.Unquote(f); err == nil && u != "" {
			out = append(out, u)
		}
	}
	if out == nil {
		for _, f := range strings.Fields(s) {
			out = append(out, strings.Trim(f, `"`))
		}
	}
	return out
}

// Insecure: Namen aus der Liste, die x/crypto als unsicher führt.
func (m AlgoMismatch) Insecure(names []string) []string {
	old := ssh.InsecureAlgorithms()
	var all []string
	all = append(all, old.KeyExchanges...)
	all = append(all, old.HostKeys...)
	all = append(all, old.Ciphers...)
	all = append(all, old.MACs...)
	var out []string
	for _, n := range names {
		for _, o := range all {
			if n == o {
				out = append(out, n)
				break
			}
		}
	}
	return out
}

// Report: kurzer Text zum Kopieren für den Admin des Geräts.
func (m AlgoMismatch) Report(target string) string {
	var b strings.Builder
	b.WriteString("SSH algorithm mismatch: " + target + "\n")
	b.WriteString("Stage: " + m.What + "\n")
	b.WriteString("Server offers: " + strings.Join(m.Theirs, ", ") + "\n")
	b.WriteString("sshTermy offers: " + strings.Join(m.Ours, ", ") + "\n")
	return b.String()
}
