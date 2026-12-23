package syncx

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// tombstoneTTL: so lange merkt sich der Sync gelöschte IDs. Ein Rechner, der
// länger offline war, kann danach gelöschte Einträge wieder einbringen.
//
// Grenzen (bewusst so gelassen):
//   - Nach Ablauf der TTL fällt der Grabstein weg. Kommt danach ein Rechner,
//     der den Eintrag noch hat (über 180 Tage offline), taucht er wieder auf.
//   - Alle Vergleiche nutzen die Uhr des Rechners, der geändert hat. Geht
//     dessen Uhr stark vor, gewinnt seine Änderung auch gegen spätere echte
//     Änderungen anderer, bis deren Uhr den Vorsprung einholt; geht sie nach,
//     verliert sie. Ein Grabstein mit Zeit in der Zukunft verfällt
//     entsprechend später. Die Selbstprüfung (doctor) warnt bei falscher Uhr;
//     Zeiten aus der Zukunft werden hier nicht gekappt, weil das je nach
//     Rechner unterschiedlich ausfiele und Merge nicht mehr überall gleich
//     endete.
const tombstoneTTL = 180 * 24 * time.Hour

// SharedSettings: die Einstellungen, die auf allen Rechnern gleich sind.
// Rein lokal bleiben nur Dinge, die vom Rechner abhängen: Windows-DPAPI,
// ob das Terminal hier eine Nerd Font hat, ob die Maus eingefangen wird
// (hängt vom Terminalprogramm ab), die zuletzt gestartete Version, die
// Aufteilung beim letzten Beenden, der Editor, Zeitpläne (liefen sonst auf
// jedem Rechner doppelt), Debug-/Audit-Protokoll und der MCP-Server.
// TestSettingsFieldsClassified passt auf, dass kein neues Feld fehlt.
type SharedSettings struct {
	Theme        string               `json:"theme"`
	LockAfterMin int                  `json:"lock_after_min"`
	Language     string               `json:"language"`
	Keys         map[string]string    `json:"keys,omitempty"`   // eigene Tastenkürzel
	Colors       *domain.CustomColors `json:"colors,omitempty"` // eigene Farben
	// Prefs: alle übrigen Schalter. Zeiger, damit ein Stand von einer
	// älteren Version (ohne Prefs) die lokalen Schalter nicht zurücksetzt.
	Prefs *SharedPrefs `json:"prefs,omitempty"`
}

// SharedPrefs: Verhalten, Meldungen, Überwachung und Aussehen.
type SharedPrefs struct {
	NoSessionLog    bool                 `json:"no_session_log,omitempty"`
	NoPasteGuard    bool                 `json:"no_paste_guard,omitempty"`
	DangerAll       bool                 `json:"danger_all,omitempty"`
	NoAutoReconnect bool                 `json:"no_auto_reconnect,omitempty"`
	TourDone        bool                 `json:"tour_done,omitempty"`
	ExplainKeys     bool                 `json:"explain_keys,omitempty"`
	NoReachCheck    bool                 `json:"no_reach_check,omitempty"`
	ReachAll        bool                 `json:"reach_all,omitempty"`
	NoNotify        bool                 `json:"no_notify,omitempty"`
	NoDesktopNotify bool                 `json:"no_desktop_notify,omitempty"`
	NoOSC52         bool                 `json:"no_osc52,omitempty"`
	Monitor         domain.MonitorConfig `json:"monitor,omitempty"`
	Icons           string               `json:"icons,omitempty"`
	Intro           string               `json:"intro,omitempty"`
	DimPanes        bool                 `json:"dim_panes,omitempty"`
	Accessible      bool                 `json:"accessible,omitempty"`
	Motion          string               `json:"motion,omitempty"`
	Frames          string               `json:"frames,omitempty"`
	Workspaces      []domain.Workspace   `json:"workspaces,omitempty"`
	// Highlight: Farbregeln; nil = Stand einer älteren Version (lokale behalten).
	Highlight *domain.HighlightConfig `json:"highlight,omitempty"`
	// More: seit v1.0.311 dazugekommen; nil = Stand einer älteren Version
	// (lokale Werte behalten).
	More *SharedMore `json:"more,omitempty"`
}

// SharedMore: KI-Begleiter und Prüfregeln für gesicherte Switch-Configs.
type SharedMore struct {
	Companion   domain.CompanionConfig `json:"companion,omitempty"`
	ConfigRules []string               `json:"config_rules,omitempty"`
	Simple      bool                   `json:"simple,omitempty"` // einfacher Modus
	NoTabFrames bool                   `json:"no_tab_frames,omitempty"`
	LogScan     *domain.LogScanConfig  `json:"log_scan,omitempty"`

	// Seit Sync-Format 13: Werte je Betriebssystem und bisher lokale Werte,
	// die jetzt überall gelten (Vorschläge „möglichst alles im Sync“).
	KeysOS           map[string]map[string]string `json:"keys_os,omitempty"`
	EditorOS         map[string]string            `json:"editor_os,omitempty"`
	FontOS           map[string]float64           `json:"font_os,omitempty"`
	AuditAll         bool                         `json:"audit_all,omitempty"`
	MCPOffer         string                       `json:"mcp_offer,omitempty"`
	Push             domain.PushConfig            `json:"push,omitzero"`
	Vuln             domain.VulnConfig            `json:"vuln,omitzero"`
	WebSearch        string                       `json:"web_search,omitempty"`
	UpdateWaitH      int                          `json:"update_wait_h,omitempty"`
	NoHistGhost      bool                         `json:"no_hist_ghost,omitempty"`
	NoVerify         bool                         `json:"no_verify,omitempty"`
	NoCmdCheck       bool                         `json:"no_cmd_check,omitempty"`
	NoContainerWatch bool                         `json:"no_container_watch,omitempty"`
	KeepTabOnExit    bool                         `json:"keep_tab_on_exit,omitempty"`

	// Seit Sync-Format 16: Geheimnisse nur auf Wunsch (Standard aus).
	EmbedKeys    bool `json:"embed_keys,omitempty"`
	SyncKeychain bool `json:"sync_keychain,omitempty"`

	// Seit Sync-Format 19: Alarm-Quellen (Prometheus, Alertmanager, Zabbix);
	// nil = Stand einer älteren Version (lokale behalten).
	Alerts *domain.AlertConfig `json:"alerts,omitempty"`
}

// promotedFields: Felder, die früher nur lokal waren. Beim ersten Start nach
// dem Update bekommen eigene Werte ≠ Nullwert eine frische Feldzeit
// (StampPromoted), damit ein anderer Rechner mit leerem Wert sie nicht
// überschreibt, nur weil seine Einstellungen zuletzt geändert wurden.
var promotedFields = []string{
	"prefs.more.push", "prefs.more.vuln", "prefs.more.web_search", "prefs.more.update_wait_h",
	"prefs.more.no_hist_ghost", "prefs.more.no_verify", "prefs.more.no_cmd_check",
	"prefs.more.no_container_watch", "prefs.more.keep_tab_on_exit",
}

func sharedSettings(s domain.Settings) SharedSettings {
	return SharedSettings{
		Theme: s.Theme, LockAfterMin: s.LockAfterMin, Language: s.Language,
		Keys: copyKeys(s.Keys), Colors: copyColors(s.Colors),
		Prefs: &SharedPrefs{
			NoSessionLog: s.NoSessionLog, NoPasteGuard: s.NoPasteGuard, DangerAll: s.DangerAll,
			NoAutoReconnect: s.NoAutoReconnect, TourDone: s.TourDone, ExplainKeys: s.ExplainKeys,
			NoReachCheck: s.NoReachCheck, ReachAll: s.ReachAll, NoNotify: s.NoNotify, NoDesktopNotify: s.NoDesktopNotify,
			NoOSC52: s.NoOSC52, Monitor: s.Monitor, Icons: s.Icons, Intro: s.Intro,
			DimPanes: s.DimPanes, Accessible: s.Accessible, Motion: s.Motion, Frames: s.Frames, Workspaces: append([]domain.Workspace(nil), s.Workspaces...),
			Highlight: copyHighlight(s.Highlight),
			More: &SharedMore{
				Companion: s.Companion, ConfigRules: append([]string(nil), s.ConfigRules...), Simple: s.Simple, NoTabFrames: s.NoTabFrames,
				LogScan: copyLogScan(s.LogScan),
				KeysOS:  copyKeysOS(s.KeysOS), EditorOS: copyKeys(s.EditorOS), FontOS: copyFonts(s.FontOS),
				AuditAll: s.AuditAll, MCPOffer: s.MCPOffer, Push: s.Push, Vuln: copyVuln(s.Vuln),
				WebSearch: s.WebSearch, UpdateWaitH: s.UpdateWaitH, NoHistGhost: s.NoHistGhost,
				NoVerify: s.NoVerify, NoCmdCheck: s.NoCmdCheck, NoContainerWatch: s.NoContainerWatch,
				KeepTabOnExit: s.KeepTabOnExit, EmbedKeys: s.EmbedKeys, SyncKeychain: s.SyncKeychain,
				Alerts: copyAlerts(s.Alerts),
			},
		},
	}
}

// applyShared übernimmt den gemeinsamen Teil in die lokalen Einstellungen.
func applyShared(p SharedSettings, d *domain.Settings) {
	d.Theme, d.LockAfterMin, d.Language = p.Theme, p.LockAfterMin, p.Language
	d.Keys = copyKeys(p.Keys)
	// Ältere Versionen kennen keine eigenen Farben: dann die lokalen behalten.
	if p.Colors != nil || p.Theme != "eigene" {
		d.Colors = copyColors(p.Colors)
	}
	x := p.Prefs
	if x == nil {
		return // Stand einer älteren Version: lokale Schalter behalten
	}
	d.NoSessionLog, d.NoPasteGuard, d.DangerAll = x.NoSessionLog, x.NoPasteGuard, x.DangerAll
	d.NoAutoReconnect, d.ExplainKeys, d.NoReachCheck, d.ReachAll = x.NoAutoReconnect, x.ExplainKeys, x.NoReachCheck, x.ReachAll
	d.NoNotify, d.NoDesktopNotify, d.NoOSC52 = x.NoNotify, x.NoDesktopNotify, x.NoOSC52
	d.TourDone = d.TourDone || x.TourDone
	d.Monitor, d.Intro = x.Monitor, x.Intro
	d.Accessible, d.Motion, d.Frames = x.Accessible, x.Motion, x.Frames
	d.DimPanes, d.Workspaces = x.DimPanes, append([]domain.Workspace(nil), x.Workspaces...)
	if x.Highlight != nil {
		d.Highlight = *copyHighlight(*x.Highlight)
	}
	if x.More != nil {
		d.Companion = x.More.Companion
		d.ConfigRules = append([]string(nil), x.More.ConfigRules...)
		d.Simple = x.More.Simple
		d.NoTabFrames = x.More.NoTabFrames
		if x.More.LogScan != nil {
			d.LogScan = *copyLogScan(*x.More.LogScan)
		}
		m := x.More
		d.KeysOS, d.EditorOS, d.FontOS = copyKeysOS(m.KeysOS), copyKeys(m.EditorOS), copyFonts(m.FontOS)
		d.AuditAll, d.MCPOffer, d.Push, d.Vuln = m.AuditAll, m.MCPOffer, m.Push, copyVuln(m.Vuln)
		d.WebSearch, d.UpdateWaitH, d.NoHistGhost = m.WebSearch, m.UpdateWaitH, m.NoHistGhost
		d.NoVerify, d.NoCmdCheck, d.NoContainerWatch, d.KeepTabOnExit = m.NoVerify, m.NoCmdCheck, m.NoContainerWatch, m.KeepTabOnExit
		d.EmbedKeys, d.SyncKeychain = m.EmbedKeys, m.SyncKeychain
		if m.Alerts != nil {
			d.Alerts = *copyAlerts(*m.Alerts)
		}
	}
	// Nerd-Font-Symbole von einem anderen Rechner: hier erst nach der Probe,
	// sonst stünden in jedem Menü Kästchen.
	if x.Icons == "nerd" && d.Icons != "nerd" && d.NerdFont != "ja" {
		d.NerdFont = "nein"
	}
	d.Icons = x.Icons
}

func copyAlerts(c domain.AlertConfig) *domain.AlertConfig {
	c.Sources = append([]domain.AlertSource(nil), c.Sources...)
	return &c
}

func copyLogScan(c domain.LogScanConfig) *domain.LogScanConfig {
	c.Noise = append([]domain.LogNoise(nil), c.Noise...)
	return &c
}

func copyHighlight(h domain.HighlightConfig) *domain.HighlightConfig {
	h.Rules = append([]string(nil), h.Rules...)
	return &h
}

// Payload ist der entschlüsselte Inhalt der Sync-Datei.
type Payload struct {
	Format int `json:"format"`
	// Gen: Schreibzähler der Sync-Datei, jeder Abgleich mit Schreiben zählt
	// eins hoch. Jeder Rechner merkt sich den höchsten gesehenen Stand
	// (domain.SyncConfig.SeenGen); ein kleinerer ist ein zurückgespielter
	// alter Stand (ErrRollback). 0 = Datei von vor Sync-Format 18.
	Gen         uint64              `json:"gen,omitempty"`
	Connections []domain.Connection `json:"connections"`
	Tunnels     []domain.Tunnel     `json:"tunnels"`
	Runbooks    []domain.Runbook    `json:"runbooks,omitempty"`
	Folders     []domain.Folder     `json:"folders,omitempty"` // Ordner: Reihenfolge, zugeklappt, leere Ordner
	LLM         domain.LLMConfig    `json:"llm"`
	LLMAt       time.Time           `json:"llm_at"`
	Settings    SharedSettings      `json:"settings"`
	SettingsAt  time.Time           `json:"settings_at"`
	// SettingsFieldAt: Änderungszeit je Einstellungsfeld (settingsmerge.go);
	// nil = Stand ohne Feldzeiten, dann gilt SettingsAt für alle Felder.
	SettingsFieldAt map[string]time.Time `json:"settings_field_at,omitempty"`
	Deleted         map[string]time.Time `json:"deleted,omitempty"`
	KnownHosts      []string             `json:"known_hosts,omitempty"`
	Devices         map[string]time.Time `json:"devices,omitempty"` // Rechnername → letzter Abgleich
	// Schedules: Zeitpläne pro Eintrag; jeder läuft nur auf seinem Rechner
	// (Schedule.Machine).
	Schedules []domain.Schedule `json:"schedules,omitempty"`
	// CmdStats: Befehlsstatistik je Rechnername; jeder Rechner schreibt nur
	// seine eigene, die Vorschläge zählen alle zusammen.
	CmdStats map[string]domain.CmdStatsSet `json:"cmd_stats,omitempty"`
	CmdSets  []CmdSet                      `json:"cmdsets,omitempty"` // eigene Befehlssätze (Dateien, kein Teil des Stores)
	// Profiles: Rechnerprofil je Rechnername (domain.MachineProfile); jeder
	// Rechner schreibt nur sein eigenes, je Rechner gewinnt das neuere.
	Profiles map[string]domain.MachineProfile `json:"profiles,omitempty"`
	// TeamLinks: Team-Ordner ohne den Stand des Rechners (TeamLink.Def);
	// pro Eintrag die neuere Änderung, Grabstein „team:<id>“.
	TeamLinks []domain.TeamLink `json:"team_links,omitempty"`
	// Relays: gekoppelte Vermittler ohne Geräteschlüssel (RelayInfo); ein
	// anderer Rechner koppelt sich selbst (ui/relaysync.go).
	Relays []domain.RelayInfo `json:"relays,omitempty"`
	// RelayAsks: Kopplungs-Anfragen über den Sync, je Vermittler und
	// Rechner die neuere; nach einem Tag verfallen sie.
	RelayAsks []domain.RelayAsk `json:"relay_asks,omitempty"`
	// Secrets: Schlüsselbund-Einträge, nur solange SyncKeychain an ist;
	// je Konto die neuere Änderung.
	Secrets []domain.SyncSecret `json:"secrets,omitempty"`
}

// CmdSet: eigener Befehlssatz im Sync. Beim anderen Rechner wirkt er erst,
// wenn man ihn dort übernimmt (Einstellungen › Befehlssätze).
type CmdSet struct {
	ID        string    `json:"id"`
	YAML      string    `json:"yaml"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CmdSetTombstone: Grabstein eines gelöschten eigenen Befehlssatzes.
func CmdSetTombstone(id string) string { return "befehlssatz:" + id }

// FromData baut den Sync-Inhalt aus dem lokalen Store.
func FromData(d *domain.Data, knownHosts []string) *Payload {
	p := &Payload{
		Format:      payloadFormat,
		Connections: append([]domain.Connection(nil), d.Connections...),
		Tunnels:     append([]domain.Tunnel(nil), d.Tunnels...),
		Runbooks:    append([]domain.Runbook(nil), d.Runbooks...),
		Folders:     append([]domain.Folder(nil), d.Folders...),
		Schedules:   append([]domain.Schedule(nil), d.Settings.Schedules...),
		LLM:         d.LLM, LLMAt: d.LLMUpdatedAt,
		Settings:   sharedSettings(d.Settings),
		SettingsAt: d.SettingsUpdatedAt,
		Deleted:    map[string]time.Time{},
		KnownHosts: append([]string(nil), knownHosts...),
	}
	for k, v := range d.Deleted {
		p.Deleted[k] = v
	}
	p.SettingsFieldAt = copyTimes(d.SettingsFieldAt)
	for _, l := range d.TeamLinks {
		p.TeamLinks = append(p.TeamLinks, l.Def())
	}
	p.Relays = append(p.Relays, d.RelayInfos...)
	for _, r := range d.Relays {
		p.Relays = append(p.Relays, r.Info())
	}
	p.RelayAsks = append(p.RelayAsks, d.RelayAsks...)
	if d.Settings.SyncKeychain {
		p.Secrets = append(p.Secrets, d.Secrets...)
	}
	if !d.Settings.EmbedKeys {
		stripAutoKeys(p.Connections)
	}
	for dev, pr := range d.Profiles {
		if p.Profiles == nil {
			p.Profiles = map[string]domain.MachineProfile{}
		}
		p.Profiles[dev] = pr
	}
	return p
}

// stripAutoKeys nimmt automatisch eingebettete Keys (Connection.KeyAuto)
// wieder heraus; der Pfad bleibt. Ändert nichts an der Änderungszeit, damit
// alle Rechner dasselbe Ergebnis haben.
func stripAutoKeys(cs []domain.Connection) {
	for i := range cs {
		if cs[i].KeyAuto {
			cs[i].KeyPEM, cs[i].KeyAuto = "", false
		}
	}
}

// more: der „More“-Teil der Einstellungen (leer bei Ständen älterer Versionen).
func (s SharedSettings) more() SharedMore {
	if s.Prefs == nil || s.Prefs.More == nil {
		return SharedMore{}
	}
	return *s.Prefs.More
}

func copyTimes(m map[string]time.Time) map[string]time.Time {
	if m == nil {
		return nil
	}
	out := make(map[string]time.Time, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ApplyTo schreibt den zusammengeführten Inhalt in den lokalen Store. Lokale
// Felder (Sync-Konfiguration, Schlüsselpfade, DPAPI, Nerd Font, Maus)
// bleiben unberührt.
func (p *Payload) ApplyTo(d *domain.Data) {
	d.Connections = append([]domain.Connection(nil), p.Connections...)
	d.Tunnels = append([]domain.Tunnel(nil), p.Tunnels...)
	d.Runbooks = append([]domain.Runbook(nil), p.Runbooks...)
	d.Folders = append([]domain.Folder(nil), p.Folders...)
	d.LLM, d.LLMUpdatedAt = p.LLM, p.LLMAt
	applyShared(p.Settings, &d.Settings)
	d.Settings.Schedules = append([]domain.Schedule(nil), p.Schedules...)
	d.SettingsUpdatedAt = p.SettingsAt
	d.SettingsFieldAt = copyTimes(p.SettingsFieldAt)
	d.Deleted = map[string]time.Time{}
	for k, v := range p.Deleted {
		d.Deleted[k] = v
	}
	cur := map[string]domain.TeamLink{}
	for _, l := range d.TeamLinks {
		cur[l.ID] = l
	}
	d.TeamLinks = nil
	for _, def := range p.TeamLinks {
		d.TeamLinks = append(d.TeamLinks, cur[def.ID].WithState(def))
	}
	d.RelayInfos = nil
	mine := map[string]bool{}
	for _, r := range d.Relays {
		mine[r.ID] = true
	}
	for _, ri := range p.Relays {
		if !mine[ri.ID] {
			d.RelayInfos = append(d.RelayInfos, ri)
		}
	}
	d.RelayAsks = append([]domain.RelayAsk(nil), p.RelayAsks...)
	d.Secrets = append([]domain.SyncSecret(nil), p.Secrets...)
	d.Profiles = nil
	for dev, pr := range p.Profiles {
		if d.Profiles == nil {
			d.Profiles = map[string]domain.MachineProfile{}
		}
		d.Profiles[dev] = pr
	}
}

// Merge führt zwei Stände pro Eintrag zusammen. Die Funktion ist
// kommutativ und idempotent: egal in welcher Reihenfolge Rechner abgleichen,
// am Ende haben alle denselben Stand.
//
//   - Verbindungen/Tunnel: pro ID gewinnt die neuere Änderung (UpdatedAt).
//   - Löschen: ein Grabstein gewinnt, wenn er nicht älter ist als die letzte
//     Änderung des Eintrags. Wer nach dem Löschen woanders noch bearbeitet,
//     behält den Eintrag.
//   - Zuletzt benutzt: das spätere Datum (zählt nicht als Änderung).
//   - KI-Einstellungen: als Ganzes, neuere gewinnt.
//   - Oberflächen-Einstellungen: pro Feld, neuere gewinnt (settingsmerge.go);
//     Stände ohne Feldzeiten zählen als Ganzes mit SettingsAt.
//   - known_hosts: Vereinigung.
func Merge(a, b *Payload, now time.Time) *Payload {
	out := &Payload{Format: payloadFormat, Deleted: map[string]time.Time{}, Devices: map[string]time.Time{}}
	for _, src := range []*Payload{a, b} {
		for id, t := range src.Deleted {
			if now.Sub(t) > tombstoneTTL {
				continue
			}
			if t.After(out.Deleted[id]) {
				out.Deleted[id] = t
			}
		}
		for n, t := range src.Devices {
			if t.After(out.Devices[n]) {
				out.Devices[n] = t
			}
		}
	}

	out.Connections = mergeByID(a.Connections, b.Connections, out.Deleted,
		func(c domain.Connection) string { return c.ID },
		func(c domain.Connection) time.Time { return c.Rev() },
		func(win, lose domain.Connection) domain.Connection {
			if lose.LastUsed.After(win.LastUsed) {
				win.LastUsed = lose.LastUsed
			}
			return win
		})
	sort.SliceStable(out.Connections, func(i, j int) bool { return out.Connections[i].ID < out.Connections[j].ID })

	alive := map[string]bool{}
	for _, c := range out.Connections {
		alive[c.ID] = true
	}
	tuns := mergeByID(a.Tunnels, b.Tunnels, out.Deleted,
		func(t domain.Tunnel) string { return t.ID },
		func(t domain.Tunnel) time.Time { return t.UpdatedAt }, nil)
	for _, t := range tuns {
		if alive[t.ConnectionID] { // Tunnel gelöschter Verbindungen fallen weg
			out.Tunnels = append(out.Tunnels, t)
		}
	}
	sort.SliceStable(out.Tunnels, func(i, j int) bool { return out.Tunnels[i].ID < out.Tunnels[j].ID })

	out.Runbooks = mergeByID(a.Runbooks, b.Runbooks, out.Deleted,
		func(r domain.Runbook) string { return r.ID },
		func(r domain.Runbook) time.Time { return r.Rev() },
		func(win, lose domain.Runbook) domain.Runbook {
			if lose.LastUsed.After(win.LastUsed) {
				win.LastUsed = lose.LastUsed
			}
			win.Uses = max(win.Uses, lose.Uses)
			return win
		})
	sort.SliceStable(out.Runbooks, func(i, j int) bool { return out.Runbooks[i].ID < out.Runbooks[j].ID })

	// Ordner: pro ID wie Verbindungen; legen zwei Rechner denselben Pfad
	// unabhängig an, bleibt nur der neuere Eintrag (gleiches Ergebnis überall).
	folders := mergeByID(a.Folders, b.Folders, out.Deleted,
		func(f domain.Folder) string { return f.ID },
		func(f domain.Folder) time.Time { return f.Rev() }, nil)
	byPath := map[string]domain.Folder{}
	for _, f := range folders {
		if o, ok := byPath[f.Path]; !ok || newer(f, f.Rev(), o, o.Rev()) {
			byPath[f.Path] = f
		}
	}
	for _, f := range byPath {
		out.Folders = append(out.Folders, f)
	}
	sort.SliceStable(out.Folders, func(i, j int) bool { return out.Folders[i].ID < out.Folders[j].ID })

	out.Schedules = mergeByID(a.Schedules, b.Schedules, out.Deleted,
		func(x domain.Schedule) string { return x.ID },
		func(x domain.Schedule) time.Time { return x.UpdatedAt }, nil)
	sort.SliceStable(out.Schedules, func(i, j int) bool { return out.Schedules[i].ID < out.Schedules[j].ID })

	for _, src := range []*Payload{a, b} {
		for dev, set := range src.CmdStats {
			if o, ok := out.CmdStats[dev]; !ok || newer(set, set.At, o, o.At) {
				if out.CmdStats == nil {
					out.CmdStats = map[string]domain.CmdStatsSet{}
				}
				out.CmdStats[dev] = set
			}
		}
	}
	out.TeamLinks = mergeByID(a.TeamLinks, b.TeamLinks, out.Deleted,
		func(l domain.TeamLink) string { return domain.TeamLinkTombstone(l.ID) },
		func(l domain.TeamLink) time.Time { return l.UpdatedAt }, nil)
	sort.SliceStable(out.TeamLinks, func(i, j int) bool { return out.TeamLinks[i].ID < out.TeamLinks[j].ID })
	out.Relays = mergeByID(a.Relays, b.Relays, out.Deleted,
		func(r domain.RelayInfo) string { return domain.RelayTombstone(r.ID) },
		func(r domain.RelayInfo) time.Time { return r.UpdatedAt }, nil)
	sort.SliceStable(out.Relays, func(i, j int) bool { return out.Relays[i].ID < out.Relays[j].ID })

	for _, x := range mergeByID(a.RelayAsks, b.RelayAsks, nil,
		func(r domain.RelayAsk) string { return r.Key() },
		func(r domain.RelayAsk) time.Time { return r.At }, nil) {
		if now.Sub(x.At) < 24*time.Hour {
			out.RelayAsks = append(out.RelayAsks, x)
		}
	}
	sort.SliceStable(out.RelayAsks, func(i, j int) bool { return out.RelayAsks[i].Key() < out.RelayAsks[j].Key() })

	// Rechnerprofile: je Rechner das neuere; nach der Grabstein-Frist
	// verschwinden Profile von Rechnern, die nicht mehr abgleichen.
	for _, src := range []*Payload{a, b} {
		for dev, pr := range src.Profiles {
			if now.Sub(pr.At) > tombstoneTTL {
				continue
			}
			if o, ok := out.Profiles[dev]; !ok || newer(pr, pr.At, o, o.At) {
				if out.Profiles == nil {
					out.Profiles = map[string]domain.MachineProfile{}
				}
				out.Profiles[dev] = pr
			}
		}
	}
	out.CmdSets = mergeByID(a.CmdSets, b.CmdSets, out.Deleted,
		func(c CmdSet) string { return CmdSetTombstone(c.ID) },
		func(c CmdSet) time.Time { return c.UpdatedAt }, nil)
	sort.SliceStable(out.CmdSets, func(i, j int) bool { return out.CmdSets[i].ID < out.CmdSets[j].ID })

	out.LLM, out.LLMAt = pick(a.LLM, a.LLMAt, b.LLM, b.LLMAt)
	out.Settings, out.SettingsAt, out.SettingsFieldAt = mergeSettings(a, b)

	// Geheimnisse nur, solange der gemeinsame Schalter an ist; schaltet ihn
	// ein Rechner ab, verschwinden sie beim nächsten Abgleich überall.
	more := out.Settings.more()
	if more.SyncKeychain {
		for _, x := range mergeByID(a.Secrets, b.Secrets, nil,
			func(x domain.SyncSecret) string { return x.Account },
			func(x domain.SyncSecret) time.Time { return x.At }, nil) {
			if alive[x.ConnID()] && x.Value.IsSet() {
				out.Secrets = append(out.Secrets, x)
			}
		}
		sort.SliceStable(out.Secrets, func(i, j int) bool { return out.Secrets[i].Account < out.Secrets[j].Account })
	}
	if !more.EmbedKeys {
		stripAutoKeys(out.Connections)
	}

	seen := map[string]bool{}
	for _, l := range append(append([]string(nil), a.KnownHosts...), b.KnownHosts...) {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") || seen[l] {
			continue
		}
		seen[l] = true
		out.KnownHosts = append(out.KnownHosts, l)
	}
	sort.Strings(out.KnownHosts)
	if len(out.Devices) == 0 {
		out.Devices = nil
	}
	return out
}

func mergeByID[T any](a, b []T, deleted map[string]time.Time, id func(T) string, rev func(T) time.Time, combine func(win, lose T) T) []T {
	byID := map[string]T{}
	var order []string
	for _, list := range [][]T{a, b} {
		for _, x := range list {
			k := id(x)
			old, ok := byID[k]
			if !ok {
				byID[k] = x
				order = append(order, k)
				continue
			}
			win, lose := old, x
			if newer(x, rev(x), old, rev(old)) {
				win, lose = x, old
			}
			if combine != nil {
				win = combine(win, lose)
			}
			byID[k] = win
		}
	}
	var out []T
	for _, k := range order {
		x := byID[k]
		if t, gone := deleted[k]; gone && !t.Before(rev(x)) {
			continue
		}
		out = append(out, x)
	}
	return out
}

// newer: x ist neuer als y; bei Gleichstand entscheidet der Inhalt, damit
// jeder Rechner dasselbe Ergebnis bekommt.
func newer[T any](x T, xt time.Time, y T, yt time.Time) bool {
	if !xt.Equal(yt) {
		return xt.After(yt)
	}
	bx, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return bytes.Compare(bx, by) > 0
}

func pick[T any](a T, at time.Time, b T, bt time.Time) (T, time.Time) {
	if newer(b, bt, a, at) {
		return b, bt
	}
	return a, at
}

// Stats beschreibt, was ein Abgleich verändert hat (für die Anzeige).
type Stats struct {
	Connections, Tunnels int  // Anzahl nach dem Abgleich
	Added, Changed, Gone int  // lokal hinzugekommen / geändert / entfernt
	Uploaded             bool // Sync-Datei wurde neu geschrieben
	Merged               int  // eingearbeitete Konfliktkopien des Cloud-Dienstes
	KeyAdopted           bool // stärkerer Passwort-Wrap übernommen: Key neu speichern
	Gen                  uint64 // Stand der Sync-Datei nach dem Abgleich (Payload.Gen)
}

func diff(local, merged *Payload) (added, changed, gone int) {
	l := map[string][]byte{}
	for _, c := range local.Connections {
		l[c.ID], _ = json.Marshal(c)
	}
	for _, t := range local.Tunnels {
		l[t.ID], _ = json.Marshal(t)
	}
	for _, r := range local.Runbooks {
		l[r.ID], _ = json.Marshal(r)
	}
	for _, f := range local.Folders {
		l[f.ID], _ = json.Marshal(f)
	}
	m := map[string]bool{}
	check := func(id string, v any) {
		m[id] = true
		b, _ := json.Marshal(v)
		if old, ok := l[id]; !ok {
			added++
		} else if !bytes.Equal(old, b) {
			changed++
		}
	}
	for _, c := range merged.Connections {
		check(c.ID, c)
	}
	for _, t := range merged.Tunnels {
		check(t.ID, t)
	}
	for _, r := range merged.Runbooks {
		check(r.ID, r)
	}
	for _, f := range merged.Folders {
		check(f.ID, f)
	}
	for id := range l {
		if !m[id] {
			gone++
		}
	}
	return
}

// equalContent: gleicher Inhalt (ohne Geräte-Liste)?
func equalContent(a, b *Payload) bool {
	x, y := *a, *b
	x.Devices, y.Devices = nil, nil
	x.Gen, y.Gen = 0, 0
	bx, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return bytes.Equal(bx, by)
}

func copyKeys(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func copyKeysOS(m map[string]map[string]string) map[string]map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]map[string]string, len(m))
	for k, v := range m {
		if c := copyKeys(v); c != nil {
			out[k] = c
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func copyFonts(m map[string]float64) map[string]float64 {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func copyColors(c *domain.CustomColors) *domain.CustomColors {
	if c == nil {
		return nil
	}
	x := *c
	return &x
}

func copyVuln(v domain.VulnConfig) domain.VulnConfig {
	v.Ignore = append([]domain.VulnIgnore(nil), v.Ignore...)
	return v
}
