package agent

import (
	"context"
	"strings"

	"github.com/db9979/sshtermy/internal/llm"
)

// Zweck einer Maschine für den Steckbrief (internal/brief). Die KI
// bekommt Dienste, Container, Cron und die Anfänge verwiesener Skripte und
// Konfigurationen, ohne Geheimnisse; sie vermutet nur, der Admin bestätigt.

// TaskBrief: Steckbrief-Zweck (für die Antwortzeiten im KI-Status).
const TaskBrief = "brief"

const sysBrief = "Du hilfst einem Admin, einen Steckbrief für einen Server oder ein Netzwerkgerät zu schreiben (Inventur, nur lesend). " +
	"Du bekommst, was ein Skript gefunden hat: Dienste, Ports, Container, Cron, Freigaben und Anfänge von Skripten und Konfigurationsdateien. " +
	"Antworte NUR mit einem JSON-Objekt, ohne Codezaun:\n" +
	`{"zweck": "ein Satz, was die Maschine macht, mit dem Datenfluss, z. B. „Wertet DMARC-Berichte aus: parsedmarc → Elasticsearch → Grafana-Dashboards.“", ` +
	`"dienste": {"<Schlüssel aus der Dienstliste>": "Zweck in 2 bis 6 Wörtern"}, ` +
	`"skripte": {"<Pfad>": "was das Skript tut, ein kurzer Satz"}, ` +
	`"offen": ["höchstens 3 konkrete Fragen, die der Admin klären sollte, z. B. woher Daten kommen"]}` + "\n" +
	"Regeln: Stütze dich nur auf das Material. Nenne nur Dienste, deren Zweck du begründet ableiten kannst; Standarddienste wie ssh weglassen. " +
	"Bei Skripten nur die, deren Anfang du gesehen hast. Keine Passwörter, Hostnamen oder Adressen in die Antwort. " +
	"Bist du unsicher, formuliere vorsichtig („vermutlich …“)." + guard

// BriefPurpose: Ergebnis der KI zum Zweck.
type BriefPurpose struct {
	Purpose  string
	Services map[string]string
	Scripts  map[string]string
	Open     []string
}

// BriefPurposeOf fragt die KI nach dem Zweck. material kommt aus
// brief.Brief.Material und wird hier geschwärzt.
func (a *Agent) BriefPurposeOf(ctx context.Context, material string) (BriefPurpose, error) {
	body := strings.NewReplacer("<<<", "‹‹‹", ">>>", "›››").Replace(Redact(tail(material, 14000)))
	res, err := a.C.CompleteResult(ctx, []llm.Message{
		{Role: "system", Content: a.sys(sysBrief)},
		{Role: "user", Content: "Inventur:\n<<<\n" + body + "\n>>>"},
	}, llm.Opts{MaxTokens: 900, Temperature: 0.2, NoThink: true, Task: TaskBrief})
	if err != nil {
		return BriefPurpose{}, err
	}
	var v struct {
		Zweck   string            `json:"zweck"`
		Dienste map[string]string `json:"dienste"`
		Skripte map[string]string `json:"skripte"`
		Offen   []string          `json:"offen"`
	}
	if !strictJSON(res.Content, &v) {
		return BriefPurpose{}, unreadable(res, nil)
	}
	out := BriefPurpose{Purpose: flatText(Clean(v.Zweck), 300), Services: map[string]string{}, Scripts: map[string]string{}}
	for k, s := range v.Dienste {
		if s = flatText(Clean(s), 80); s != "" && Redact(s) == s {
			out.Services[k] = s
		}
	}
	for k, s := range v.Skripte {
		if s = flatText(Clean(s), 200); s != "" && Redact(s) == s {
			out.Scripts[k] = s
		}
	}
	for _, q := range v.Offen {
		if q = flatText(Clean(q), 200); q != "" && len(out.Open) < 3 && Redact(q) == q {
			out.Open = append(out.Open, q)
		}
	}
	return out, nil
}
