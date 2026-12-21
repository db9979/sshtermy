package agent

import (
	"context"
	"strings"

	"github.com/db9979/sshtermy/internal/llm"
)

// Tunnel-Suche (internal/tunnels): KI schätzt einen unklaren Fund ein. Sie
// bekommt nur die geschwärzte Befehlszeile, Ziel, Start und Hinweise, keine
// Ausgaben vom Server. Sie entscheidet nichts: abschalten muss der Admin.

const sysTunnel = "Du prüfst einen Fund der Tunnel-Suche auf einem Server: ein Prozess, der eine Verbindung nach außen " +
	"oder einen Tunnel offen hält (ssh -R/-L, autossh, cloudflared, ngrok, frp, chisel, socat, VPN, Reverse-Shell …). " +
	"Antworte in der Sprache des Admins (Deutsch, wenn unklar), schlicht, ohne Überschriften, höchstens 8 Zeilen: " +
	"erst „Einschätzung: harmlos | prüfen | gefährlich“ mit einem Satz Begründung, dann was der Tunnel vermutlich tut " +
	"(wer kommt von wo worauf), dann 1 bis 3 nur lesende Befehle, die die Frage klären (je ein Codeblock ```sh```). " +
	"Schlage nie vor, etwas zu löschen. Abschalten bietet sshTermy selbst an (Taste x)." + guard

// TunnelJudge: Einschätzung eines Funds. material ist schon geschwärzt.
func (a *Agent) TunnelJudge(ctx context.Context, material string) (string, error) {
	res, err := a.C.CompleteResult(ctx, []llm.Message{
		{Role: "system", Content: a.sys(sysTunnel)},
		{Role: "user", Content: Redact(material)},
	}, llm.Opts{MaxTokens: 900, Temperature: 0.2, NoThink: true, Task: TaskExplain})
	if err != nil {
		return "", err
	}
	out := strings.TrimSpace(Clean(stripThink(res.Content)))
	if out == "" {
		return "", unreadable(res, nil)
	}
	return out, nil
}
