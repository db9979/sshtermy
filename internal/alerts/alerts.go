// Package alerts holt offene Alarme aus Prometheus, Alertmanager und Zabbix
// und ordnet sie den gespeicherten Verbindungen zu. Es liest nur: Nichts wird
// quittiert, stummgeschaltet oder geändert. Nach außen geht nur die Abfrage
// an die eingetragene Adresse (mit Token), keine Daten über die Verbindungen.
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Arten von Quellen.
const (
	Alertmanager = "alertmanager"
	Prometheus   = "prometheus"
	Zabbix       = "zabbix"
)

// Kinds: alle Arten in der Reihenfolge des Menüs.
var Kinds = []string{Alertmanager, Prometheus, Zabbix}

// KindLabel: Name für die Oberfläche.
func KindLabel(k string) string {
	switch k {
	case Alertmanager:
		return "Alertmanager"
	case Prometheus:
		return "Prometheus"
	case Zabbix:
		return "Zabbix"
	}
	return k
}

// Severity: wie schlimm.
type Severity int

const (
	Info Severity = iota
	Warn
	Crit
)

// Source: eine Abfragestelle.
type Source struct {
	Kind  string
	Name  string // eigener Name, "" = Art
	URL   string
	Token string // Bearer-Token; „benutzer:passwort“ = Basic-Anmeldung
}

// Label: Name für die Oberfläche.
func (s Source) Label() string {
	if s.Name != "" {
		return s.Name
	}
	return KindLabel(s.Kind)
}

// Alert: ein offener Alarm.
type Alert struct {
	Source   string // Source.Label()
	Kind     string
	Name     string // alertname bzw. Trigger
	Summary  string // Zusammenfassung/Beschreibung
	Severity Severity
	SevText  string            // Originalwert (critical, High …)
	Since    time.Time         // seit wann
	Hosts    []string          // Namen/Adressen, an denen er hängt (Rohwerte)
	Labels   map[string]string // Prometheus-Labels bzw. Zabbix-Felder
	Link     string            // Weboberfläche dazu, falls bekannt
}

// Key: eindeutig je Alarm (zum Merken, was schon gemeldet wurde).
func (a Alert) Key() string {
	if id := a.Labels["triggerid"]; id != "" {
		return a.Source + "\x00z" + id + "\x00" + strings.Join(a.Hosts, ",")
	}
	keys := make([]string, 0, len(a.Labels))
	for k := range a.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(a.Source)
	for _, k := range keys {
		b.WriteString("\x00" + k + "=" + a.Labels[k])
	}
	return b.String()
}

// Check: Adresse brauchbar?
func (s Source) Check() error {
	u, err := url.Parse(strings.TrimSpace(s.URL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New(i18n.T("Adresse mit http:// oder https:// angeben"))
	}
	switch s.Kind {
	case Alertmanager, Prometheus, Zabbix:
	default:
		return errors.New(i18n.T("Art unbekannt"))
	}
	return nil
}

// Client: in Tests austauschbar.
var Client = &http.Client{Timeout: 20 * time.Second}

// maxBody: mehr liest sshTermy von einer Antwort nicht.
const maxBody = 16 << 20

// Fetch: offene Alarme einer Quelle.
func Fetch(ctx context.Context, s Source) ([]Alert, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	switch s.Kind {
	case Alertmanager:
		return fetchAM(ctx, s)
	case Prometheus:
		return fetchProm(ctx, s)
	default:
		return fetchZabbix(ctx, s)
	}
}

func base(s Source) string { return strings.TrimRight(strings.TrimSpace(s.URL), "/") }

func auth(req *http.Request, tok string) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return
	}
	if u, p, ok := strings.Cut(tok, ":"); ok && !strings.ContainsAny(u, " ") {
		req.SetBasicAuth(u, p)
		return
	}
	req.Header.Set("Authorization", "Bearer "+tok)
}

func do(req *http.Request, out any) error {
	req.Header.Set("Accept", "application/json")
	resp, err := Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf(i18n.T("Zugriff verweigert (HTTP %d): Token prüfen"), resp.StatusCode)
	}
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, firstLine(body))
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf(i18n.T("unerwartete Antwort (%s): %w"), firstLine(body), err)
	}
	return nil
}

func firstLine(b []byte) string {
	s := strings.TrimSpace(string(b))
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
}

// ---------------------------------------------------------------- Prometheus/Alertmanager

// hostLabels: Labels, in denen der Host steht (in dieser Reihenfolge).
var hostLabels = []string{"instance", "host", "hostname", "nodename", "node", "server", "fqdn", "target", "device", "exported_instance"}

func promSeverity(l map[string]string) (Severity, string) {
	v := l["severity"]
	if v == "" {
		v = l["priority"]
	}
	switch strings.ToLower(v) {
	case "critical", "crit", "page", "error", "disaster", "high", "emergency", "alert", "p1", "p2":
		return Crit, v
	case "info", "none", "informational", "low", "p5":
		return Info, v
	}
	return Warn, v
}

func promAlert(src Source, labels, ann map[string]string, since time.Time, link string) Alert {
	sev, txt := promSeverity(labels)
	sum := ann["summary"]
	if sum == "" {
		sum = ann["description"]
	}
	if sum == "" {
		sum = ann["message"]
	}
	var hosts []string
	for _, k := range hostLabels {
		if v := labels[k]; v != "" {
			hosts = append(hosts, v)
		}
	}
	return Alert{Source: src.Label(), Kind: src.Kind, Name: labels["alertname"], Summary: sum, Severity: sev, SevText: txt,
		Since: since, Hosts: hosts, Labels: labels, Link: link}
}

func fetchAM(ctx context.Context, s Source) ([]Alert, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base(s)+"/api/v2/alerts?active=true&silenced=false&inhibited=false", nil)
	if err != nil {
		return nil, err
	}
	auth(req, s.Token)
	var raw []struct {
		Labels       map[string]string `json:"labels"`
		Annotations  map[string]string `json:"annotations"`
		StartsAt     time.Time         `json:"startsAt"`
		GeneratorURL string            `json:"generatorURL"`
		Status       struct {
			State string `json:"state"`
		} `json:"status"`
	}
	if err := do(req, &raw); err != nil {
		return nil, err
	}
	out := make([]Alert, 0, len(raw))
	for _, r := range raw {
		if r.Status.State != "" && r.Status.State != "active" {
			continue
		}
		out = append(out, promAlert(s, r.Labels, r.Annotations, r.StartsAt, r.GeneratorURL))
	}
	return out, nil
}

func fetchProm(ctx context.Context, s Source) ([]Alert, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base(s)+"/api/v1/alerts", nil)
	if err != nil {
		return nil, err
	}
	auth(req, s.Token)
	var raw struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Data   struct {
			Alerts []struct {
				Labels      map[string]string `json:"labels"`
				Annotations map[string]string `json:"annotations"`
				State       string            `json:"state"`
				ActiveAt    time.Time         `json:"activeAt"`
			} `json:"alerts"`
		} `json:"data"`
	}
	if err := do(req, &raw); err != nil {
		return nil, err
	}
	if raw.Status != "success" {
		return nil, fmt.Errorf("prometheus: %s", raw.Error)
	}
	out := make([]Alert, 0, len(raw.Data.Alerts))
	for _, r := range raw.Data.Alerts {
		if r.State != "firing" {
			continue // pending: noch nicht lange genug
		}
		out = append(out, promAlert(s, r.Labels, r.Annotations, r.ActiveAt, base(s)+"/alerts"))
	}
	return out, nil
}

// ---------------------------------------------------------------- Zabbix

// zabbixAPI: Adresse der JSON-RPC-Schnittstelle. Erlaubt ist die Adresse der
// Weboberfläche (https://zabbix.example.org/zabbix) oder die volle Adresse.
func zabbixAPI(s Source) string {
	b := base(s)
	if strings.HasSuffix(b, ".php") {
		return b
	}
	return b + "/api_jsonrpc.php"
}

func zabbixWeb(s Source) string {
	b := base(s)
	if strings.HasSuffix(b, "/api_jsonrpc.php") {
		return strings.TrimSuffix(b, "/api_jsonrpc.php")
	}
	return b
}

func zabbixCall(ctx context.Context, s Source, method string, params any, out any) error {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params, "id": 1})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, zabbixAPI(s), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json-rpc")
	// Zabbix ab 6.4: API-Token als Bearer (das alte Feld „auth“ gibt es ab 7.2 nicht mehr)
	if t := strings.TrimSpace(s.Token); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	var raw struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
	}
	if err := do(req, &raw); err != nil {
		return err
	}
	if raw.Error != nil {
		return fmt.Errorf("zabbix: %s %s", raw.Error.Message, raw.Error.Data)
	}
	return json.Unmarshal(raw.Result, out)
}

func zabbixSeverity(p string) (Severity, string) {
	names := []string{"Not classified", "Information", "Warning", "Average", "High", "Disaster"}
	n, _ := strconv.Atoi(p)
	txt := p
	if n >= 0 && n < len(names) {
		txt = names[n]
	}
	switch {
	case n >= 4:
		return Crit, txt
	case n >= 2:
		return Warn, txt
	}
	return Info, txt
}

func fetchZabbix(ctx context.Context, s Source) ([]Alert, error) {
	var trig []struct {
		TriggerID   string `json:"triggerid"`
		Description string `json:"description"`
		Comments    string `json:"comments"`
		Priority    string `json:"priority"`
		LastChange  string `json:"lastchange"`
		Hosts       []struct {
			HostID string `json:"hostid"`
			Host   string `json:"host"`
			Name   string `json:"name"`
		} `json:"hosts"`
	}
	err := zabbixCall(ctx, s, "trigger.get", map[string]any{
		"output":            []string{"triggerid", "description", "comments", "priority", "lastchange"},
		"filter":            map[string]any{"value": 1},
		"only_true":         true,
		"monitored":         true,
		"skipDependent":     true,
		"expandDescription": true,
		"selectHosts":       []string{"hostid", "host", "name"},
		"sortfield":         "priority",
		"sortorder":         "DESC",
		"limit":             2000,
	}, &trig)
	if err != nil {
		return nil, err
	}
	// Adressen der Hosts dazu (passt dann auch, wenn die Verbindung die IP hat)
	ids := map[string]bool{}
	for _, t := range trig {
		for _, h := range t.Hosts {
			ids[h.HostID] = true
		}
	}
	addr := map[string][]string{}
	if len(ids) > 0 {
		var hostIDs []string
		for id := range ids {
			hostIDs = append(hostIDs, id)
		}
		sort.Strings(hostIDs)
		var hosts []struct {
			HostID     string `json:"hostid"`
			Interfaces []struct {
				IP  string `json:"ip"`
				DNS string `json:"dns"`
			} `json:"interfaces"`
		}
		if zabbixCall(ctx, s, "host.get", map[string]any{"hostids": hostIDs, "output": []string{"hostid"},
			"selectInterfaces": []string{"ip", "dns"}}, &hosts) == nil {
			for _, h := range hosts {
				for _, i := range h.Interfaces {
					for _, v := range []string{i.DNS, i.IP} {
						if v != "" {
							addr[h.HostID] = append(addr[h.HostID], v)
						}
					}
				}
			}
		}
	}
	out := make([]Alert, 0, len(trig))
	for _, t := range trig {
		sev, txt := zabbixSeverity(t.Priority)
		sec, _ := strconv.ParseInt(t.LastChange, 10, 64)
		var since time.Time
		if sec > 0 {
			since = time.Unix(sec, 0)
		}
		lab := map[string]string{"triggerid": t.TriggerID, "priority": txt}
		var hosts []string
		for _, h := range t.Hosts {
			hosts = append(hosts, h.Host)
			if h.Name != "" && h.Name != h.Host {
				hosts = append(hosts, h.Name)
			}
			hosts = append(hosts, addr[h.HostID]...)
		}
		if len(t.Hosts) > 0 {
			lab["host"] = t.Hosts[0].Host
		}
		out = append(out, Alert{Source: s.Label(), Kind: s.Kind, Name: t.Description, Summary: firstLine([]byte(t.Comments)),
			Severity: sev, SevText: txt, Since: since, Hosts: hosts, Labels: lab,
			Link: zabbixWeb(s) + "/zabbix.php?action=problem.view&triggerids%5B%5D=" + url.QueryEscape(t.TriggerID)})
	}
	return out, nil
}

// ---------------------------------------------------------------- Zuordnung

// Norm: Hostname/Adresse vergleichbar machen (klein, ohne Port, ohne
// Schema, ohne Punkt am Ende, IPv6 ohne Klammern).
func Norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, '@'); i >= 0 {
		s = s[i+1:]
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		s = h
	}
	s = strings.Trim(s, "[]")
	return strings.TrimSuffix(s, ".")
}

// short: Hostname ohne Domäne ("" bei IP-Adressen).
func short(s string) string {
	if net.ParseIP(s) != nil {
		return ""
	}
	if i := strings.IndexByte(s, '.'); i > 0 {
		return s[:i]
	}
	return ""
}

// Target: eine Verbindung, wie die Zuordnung sie sieht.
type Target struct {
	ID    string
	Names []string // Alias, Host, aufgelöste Adressen …
}

// Match: Alarme je Verbindung. Erst genaue Namen/Adressen, dann der kurze
// Name (web1 ↔ web1.example.org), aber nur, wenn er eindeutig ist.
// Ein Alarm kann an mehreren Verbindungen hängen (gleicher Host zweimal
// gespeichert); was nirgends passt, kommt unter "".
func Match(list []Alert, targets []Target) map[string][]Alert {
	exact := map[string]map[string]bool{}
	shortIdx := map[string]map[string]bool{}
	put := func(m map[string]map[string]bool, k, id string) {
		if k == "" {
			return
		}
		if m[k] == nil {
			m[k] = map[string]bool{}
		}
		m[k][id] = true
	}
	for _, t := range targets {
		for _, n := range t.Names {
			n = Norm(n)
			put(exact, n, t.ID)
			if sh := short(n); sh != "" {
				put(shortIdx, sh, t.ID)
			} else if net.ParseIP(n) == nil {
				put(shortIdx, n, t.ID) // „web1“ selbst
			}
		}
	}
	out := map[string][]Alert{}
	for _, al := range list {
		ids := map[string]bool{}
		for _, h := range al.Hosts {
			for id := range exact[Norm(h)] {
				ids[id] = true
			}
		}
		if len(ids) == 0 {
			for _, h := range al.Hosts {
				n := Norm(h)
				k := short(n)
				if k == "" && net.ParseIP(n) == nil {
					k = n
				}
				if m := shortIdx[k]; k != "" && len(m) == 1 {
					for id := range m {
						ids[id] = true
					}
				}
			}
		}
		if len(ids) == 0 {
			out[""] = append(out[""], al)
			continue
		}
		for id := range ids {
			out[id] = append(out[id], al)
		}
	}
	for k := range out {
		Sort(out[k])
	}
	return out
}

// Sort: schlimmste zuerst, dann die neuesten.
func Sort(l []Alert) {
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].Severity != l[j].Severity {
			return l[i].Severity > l[j].Severity
		}
		return l[i].Since.After(l[j].Since)
	})
}

// Worst: schlimmste Stufe einer Liste (-1 = leer).
func Worst(l []Alert) Severity {
	w := Severity(-1)
	for _, a := range l {
		if a.Severity > w {
			w = a.Severity
		}
	}
	return w
}
