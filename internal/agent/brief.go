package agent

import (
	"context"
	"strings"

	"github.com/db9979/sshtermy/internal/llm"
	"github.com/db9979/sshtermy/internal/safety"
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

// ---------------------------------------------------------------- Tiefenanalyse

// Tiefenanalyse: Die KI darf gezielt weitere Befehle vorschlagen, die nur
// lesen und nichts Geheimes ausgeben (safety.ReadOnly und Sensitive). Sie
// laufen ohne Rückfrage, die Ausgaben gehen geschwärzt zurück. Am Ende
// beschreibt die KI den Datenfluss.

// Grenzen der Tiefenanalyse.
const (
	DeepRounds   = 3
	DeepPerRound = 6
	deepOutMax   = 2500
)

const sysBriefDeep = "Du analysierst einen Server für einen Steckbrief (nur lesend). Ziel: verstehen, woher Daten kommen, was die Maschine damit macht, " +
	"wohin sie gehen, und welche anderen Rechner beteiligt sind. Du bekommst die Inventur und die Ausgaben deiner bisherigen Befehle.\n" +
	"Antworte NUR mit einem JSON-Objekt, ohne Codezaun. Entweder weitere Befehle:\n" +
	`{"befehle": ["höchstens 6 Befehle, die nur lesen, z. B. systemctl cat x, ls -la /srv/app, head -n 40 /etc/x.conf, docker inspect y, crontab -l"]}` + "\n" +
	"oder das Ergebnis:\n" +
	`{"fertig": true, "datenfluss": "2 bis 5 Sätze: Quelle → Verarbeitung → Ziel, mit Diensten", ` +
	`"abhaengigkeiten": [{"rolle": "z. B. PostgreSQL, SMB, HTTPS-API", "ziel": "Rechner oder Rechner:Port aus dem Material"}], ` +
	`"auffaelligkeiten": ["höchstens 4 kurze Punkte"]}` + "\n" +
	"Regeln: Nur Befehle, die nichts ändern; keine Passwörter, Schlüssel, Shadow-Dateien oder Umgebungsvariablen mit Geheimnissen lesen. " +
	"Jeder Befehl einzeln, eine Zeile, ohne sudo. Nach spätestens drei Runden fertig. Stütze dich nur auf das Material." + guard

// DeepStep: Antwort der KI in einer Runde.
type DeepStep struct {
	Commands []string // nur geprüfte, lesende Befehle
	Dropped  []string // verworfen (ändern etwas oder geben Geheimes aus)
	Done     bool
	Flow     string
	Deps     [][2]string // Rolle, Ziel
	Notes    []string
}

// DeepRun: ein Befehl der Tiefenanalyse und seine Ausgabe.
type DeepRun struct {
	Cmd, Out string
}

// BriefDeepNext: nächste Runde der Tiefenanalyse. final erzwingt das Ergebnis.
func (a *Agent) BriefDeepNext(ctx context.Context, material string, runs []DeepRun, c Context, final bool) (DeepStep, error) {
	var hist strings.Builder
	for _, r := range runs {
		hist.WriteString("$ " + r.Cmd + "\n" + tail(Redact(r.Out), deepOutMax) + "\n\n")
	}
	user := "Inventur:\n<<<\n" + Redact(tail(material, 9000)) + "\n>>>\n"
	if hist.Len() > 0 {
		user += "Bisherige Befehle:\n<<<\n" + tail(hist.String(), 14000) + "\n>>>\n"
	}
	if final {
		user += "Jetzt das Ergebnis (fertig), keine weiteren Befehle.\n"
	}
	user = strings.NewReplacer("<<<\n", "‹‹‹\n", "\n>>>", "\n›››").Replace(user)
	res, err := a.C.CompleteResult(ctx, []llm.Message{
		{Role: "system", Content: a.sys(sysBriefDeep)},
		{Role: "user", Content: user},
	}, llm.Opts{MaxTokens: 1200, Temperature: 0.2, NoThink: true, Task: TaskBrief})
	if err != nil {
		return DeepStep{}, err
	}
	var v struct {
		Befehle []string `json:"befehle"`
		Fertig  bool     `json:"fertig"`
		Fluss   string   `json:"datenfluss"`
		Abh     []struct {
			Rolle string `json:"rolle"`
			Ziel  string `json:"ziel"`
		} `json:"abhaengigkeiten"`
		Auff []string `json:"auffaelligkeiten"`
	}
	if !strictJSON(res.Content, &v) {
		return DeepStep{}, unreadable(res, nil)
	}
	out := DeepStep{Done: v.Fertig || final || len(v.Befehle) == 0}
	if out.Done {
		out.Flow = flatText(Clean(v.Fluss), 900)
		for _, d := range v.Abh {
			r, t := flatText(Clean(d.Rolle), 40), flatText(Clean(d.Ziel), 120)
			if r != "" && t != "" && Redact(t) == t && len(out.Deps) < 12 {
				out.Deps = append(out.Deps, [2]string{r, t})
			}
		}
		for _, n := range v.Auff {
			if n = flatText(Clean(n), 200); n != "" && Redact(n) == n && len(out.Notes) < 4 {
				out.Notes = append(out.Notes, n)
			}
		}
		return out, nil
	}
	kind := c.kind()
	for _, x := range v.Befehle {
		line, ok := oneLine(x, maxCmd)
		if !ok || line == "" {
			continue
		}
		if !safety.ReadOnly(line, kind) || safety.Sensitive(line) != "" || strings.Contains(line, "sudo") {
			out.Dropped = append(out.Dropped, line)
			continue
		}
		out.Commands = append(out.Commands, line)
		if len(out.Commands) == DeepPerRound {
			break
		}
	}
	if len(out.Commands) == 0 {
		out.Done = true // nichts Ausführbares: nächste Runde fragt nach dem Ergebnis
	}
	return out, nil
}
