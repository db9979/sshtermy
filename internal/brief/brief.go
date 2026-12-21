// Package brief: Steckbrief einer Maschine – was sie ist, was sie macht,
// wovon sie abhängt und was auffällt. Grundlage ist eine Inventur per
// Skript, die nur liest (Linux per sh, Windows per PowerShell, Switches aus
// Übersicht und gesicherter Konfiguration). Den Zweck schreibt auf Wunsch
// die KI; was nur vermutet ist, bleibt als „unbestätigt“ markiert, bis der
// Admin es bestätigt (domain.Fact an der Verbindung).
package brief

import (
	"sort"
	"strings"
	"time"
)

// Arten von Maschinen.
const (
	KindLinux   = "linux"
	KindWindows = "windows"
	KindSwitch  = "switch"
)

// Brief: ein Steckbrief zu einem Zeitpunkt.
type Brief struct {
	At    time.Time `json:"at"`
	Alias string    `json:"alias"`
	Host  string    `json:"host,omitempty"` // wie in der Verbindung eingetragen
	Kind  string    `json:"kind"`
	User  string    `json:"user,omitempty"` // Anmeldung der Inventur

	Hostname   string   `json:"hostname,omitempty"`
	IP         string   `json:"ip,omitempty"`  // Hauptadresse (Weg nach außen)
	IPs        []string `json:"ips,omitempty"` // weitere, ohne Docker-/Bridge-Netze
	DNSName    string   `json:"dns,omitempty"` // Rückwärts-DNS der Hauptadresse
	DNSChecked bool     `json:"dns_checked,omitempty"`

	Virt      string `json:"virt,omitempty"` // systemd-detect-virt
	Vendor    string `json:"vendor,omitempty"`
	Product   string `json:"product,omitempty"`
	CPUs      int    `json:"cpus,omitempty"`
	MemKB     uint64 `json:"mem_kb,omitempty"`
	MemFreeKB uint64 `json:"mem_free_kb,omitempty"`
	SwapKB    uint64 `json:"swap_kb,omitempty"`
	SwapUseKB uint64 `json:"swap_use_kb,omitempty"`
	Disks     []Disk `json:"disks,omitempty"`
	TopMem    []Proc `json:"top_mem,omitempty"` // größte Prozesse nach RAM

	OS     string    `json:"os,omitempty"`
	OSID   string    `json:"os_id,omitempty"`
	OSVer  string    `json:"os_ver,omitempty"`
	Kernel string    `json:"kernel,omitempty"`
	Pro    string    `json:"pro,omitempty"` // Ubuntu Pro: "true"/"false"/""
	Boot   time.Time `json:"boot,omitempty"`
	Reboot bool      `json:"reboot,omitempty"`

	AD         AD       `json:"ad,omitempty"`
	DNSServers []string `json:"dns_servers,omitempty"`
	Gateway    string   `json:"gw,omitempty"`
	NTP        string   `json:"ntp,omitempty"` // "yes", "no", "" = unbekannt
	NTPServer  string   `json:"ntp_server,omitempty"`
	AptProxy   string   `json:"apt_proxy,omitempty"` // nur host:port
	Relay      string   `json:"relay,omitempty"`     // Postfix relayhost

	Running    []string    `json:"running,omitempty"` // laufende Dienste (systemd/Windows)
	Failed     []string    `json:"failed,omitempty"`
	Procs      []string    `json:"procs,omitempty"` // Prozessnamen (nur zum Erkennen)
	// ProcAgents: aus Procs erkannte Verwaltungs-Agenten (Rohnamen wie
	// „ninjarmm-agent“). Procs wird nicht gespeichert; ohne diese Liste
	// verschwänden die Agenten beim gespeicherten Steckbrief aus „Verwaltung“.
	ProcAgents []string `json:"proc_agents,omitempty"`
	OptDirs    []string    `json:"opt_dirs,omitempty"`
	Listen     []string    `json:"listen,omitempty"` // „tcp *:80 nginx“
	Containers []Container `json:"containers,omitempty"`
	Shares     []Share     `json:"shares,omitempty"`
	Exports    []string    `json:"exports,omitempty"` // NFS
	VHosts     []string    `json:"vhosts,omitempty"`
	Cron       []string    `json:"cron,omitempty"`
	Tasks      []string    `json:"tasks,omitempty"` // Windows-Aufgabenplanung
	Roles      []string    `json:"roles,omitempty"` // Windows-Rollen
	Mounts     []string    `json:"mounts,omitempty"`
	Peers      []Peer      `json:"peers,omitempty"`
	Admins     []string    `json:"admins,omitempty"`
	Creds      []Cred      `json:"creds,omitempty"`
	Packages   int         `json:"packages,omitempty"`
	Files      []string    `json:"files,omitempty"` // gelesene Skripte/Konfigurationen

	// Switches
	Model      string    `json:"model,omitempty"`
	Firmware   string    `json:"firmware,omitempty"`
	VLANs      []string  `json:"vlans,omitempty"`
	PortsUp    int       `json:"ports_up,omitempty"`
	PortsAll   int       `json:"ports_all,omitempty"`
	Uplinks    []string  `json:"uplinks,omitempty"`
	LastBackup time.Time `json:"last_backup,omitempty"`
	Uptime     string    `json:"uptime,omitempty"`   // wie das Gerät es meldet
	NetDeps    []Dep     `json:"net_deps,omitempty"` // aus der Konfiguration

	// Tiefer (deep.go)
	Priv        string    `json:"priv,omitempty"` // root, sudo, user: mit welchen Rechten erfasst
	CfgDeps     []CfgDep  `json:"cfg_deps,omitempty"`
	ComposeDeps []string  `json:"compose_deps,omitempty"` // „parsedmarc → elasticsearch“
	HostsFile   []string  `json:"hosts_file,omitempty"`   // „app01 → 10.0.0.5“
	Inbound     []Peer    `json:"inbound,omitempty"`      // Port = eigener Port
	Versions    []AppVer  `json:"versions,omitempty"`
	Data        []DataDir `json:"data,omitempty"`
	Volumes     []DataDir `json:"volumes,omitempty"`
	DBs         []DB      `json:"dbs,omitempty"`
	Backups     []Backup  `json:"backups,omitempty"`
	GPUs        []GPU     `json:"gpus,omitempty"`
	NICs        []NIC     `json:"nics,omitempty"`
	Storage     []string  `json:"storage,omitempty"`     // RAID, ZFS, SMART
	StorageBad  []string  `json:"storage_bad,omitempty"` // davon auffällig
	BIOS        string    `json:"bios,omitempty"`
	Board       string    `json:"board,omitempty"`
	Serial      string    `json:"serial,omitempty"`
	Sites       []string  `json:"sites,omitempty"`    // IIS: „Name: Bindungen (Pool, Konto)“
	SvcAcct     []string  `json:"svc_acct,omitempty"` // Windows-Dienste unter Domänenkonten
	Deep        *DeepAI   `json:"deep,omitempty"`     // KI-Tiefenanalyse

	// Names: Adresse → gespeicherte Verbindung (vom Aufrufer, nicht gespeichert).
	Names map[string]string `json:"-"`

	// Ausgewertet (Derive, AI, Apply)
	Purpose  string    `json:"purpose,omitempty"`
	PurpSrc  string    `json:"purpose_src,omitempty"` // SrcRule, SrcAI, SrcFact
	Services []Service `json:"services,omitempty"`
	Deps     []Dep     `json:"deps,omitempty"`
	Manage   []string  `json:"manage,omitempty"`
	Risks    []Risk    `json:"risks,omitempty"`
	Open     []Open    `json:"open,omitempty"`
	Delta    []Change  `json:"delta,omitempty"`   // seit PrevAt, ohne Sprache (Text: ChangeLines)
	Changes  []string  `json:"changes,omitempty"` // alt: fertige Sätze (nur noch gelesen)
	PrevAt   time.Time `json:"prev_at,omitempty"`

	// Excerpts: Anfänge gelesener Skripte und Konfigurationen, nur für die
	// KI (vorher geschwärzt) und nie gespeichert.
	Excerpts map[string]string `json:"-"`
}

// Woher ein Zweck stammt.
const (
	SrcRule = "rule" // aus bekannten Diensten abgeleitet (Vermutung)
	SrcAI   = "ai"   // von der KI (Vermutung)
	SrcFact = "fact" // vom Admin bestätigt
)

// Disk: ein Dateisystem.
type Disk struct {
	Mount   string `json:"mount"`
	TotalKB uint64 `json:"total_kb"`
	UsedKB  uint64 `json:"used_kb"`
	AvailKB uint64 `json:"avail_kb"`
}

// Pct: belegt in Prozent wie df.
func (d Disk) Pct() int {
	if d.UsedKB+d.AvailKB == 0 {
		return 0
	}
	return int((d.UsedKB*100 + (d.UsedKB+d.AvailKB)/2) / (d.UsedKB + d.AvailKB))
}

// Proc: Prozess mit Speicher.
type Proc struct {
	Name  string `json:"name"`
	RSSKB uint64 `json:"rss_kb"`
}

// AD: Mitgliedschaft in einer Windows-Domäne.
type AD struct {
	Domain string `json:"domain,omitempty"`
	Realm  string `json:"realm,omitempty"`
	DC     string `json:"dc,omitempty"`    // Name oder Adresse
	DCIP   string `json:"dc_ip,omitempty"` // aufgelöst
	Via    string `json:"via,omitempty"`   // winbind, sssd, Windows
}

// Container: ein Container (Docker/Podman).
type Container struct {
	Name     string    `json:"name"`
	Image    string    `json:"image"`
	ImageID  string    `json:"image_id,omitempty"` // 12 Zeichen
	State    string    `json:"state"`              // running, exited, restarting …
	Status   string    `json:"status,omitempty"`   // „Up 6 seconds“
	Ports    string    `json:"ports,omitempty"`
	Project  string    `json:"project,omitempty"`
	Dir      string    `json:"dir,omitempty"`
	Service  string    `json:"service,omitempty"`
	Restarts int       `json:"restarts,omitempty"`
	Started  time.Time `json:"started,omitempty"`
	Created  time.Time `json:"created,omitempty"`
	Restart  string    `json:"restart,omitempty"` // Neustart-Regel
	Health   string    `json:"health,omitempty"`  // healthy, unhealthy, starting
	Networks []string  `json:"networks,omitempty"`
	Mounts   []string  `json:"mounts,omitempty"` // „volume:/var/lib/…>/data“
	Env      []string  `json:"env,omitempty"`    // nur Namen
	ImageAt  time.Time `json:"image_at,omitempty"`
}

// Share: SMB-Freigabe.
type Share struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

// Peer: ausgehende Verbindung zu einem Dienst (aus ss/Get-NetTCPConnection).
type Peer struct {
	Addr  string    `json:"addr"`
	Port  int       `json:"port"`
	Count int       `json:"count"`
	Seen  time.Time `json:"seen,omitempty"` // zuletzt gesehen
	Runs  int       `json:"runs,omitempty"` // in wie vielen früheren Läufen
}

// Cred: Datei mit Zugangsdaten im Klartext. Der Wert wird nie gelesen.
type Cred struct {
	File string `json:"file"`
	Kind string `json:"kind"` // url (user:pass@ in einer URL), key (passwort=…)
}

// Service: Zeile der Tabelle „Dienste und Ports“.
type Service struct {
	Key     string   `json:"key"` // für Bestätigungen, z. B. "svc:smbd"
	Name    string   `json:"name"`
	Detail  string   `json:"detail,omitempty"` // Pfad, Container, Image-Versionen
	Purpose string   `json:"purpose,omitempty"`
	Guess   bool     `json:"guess,omitempty"` // Zweck unbestätigt
	Ports   []string `json:"ports,omitempty"`
}

// Dep: Abhängigkeit.
type Dep struct {
	Role   string `json:"role"`   // „AD/DC“, „DNS“, „NFS“ …
	Target string `json:"target"` // Adresse oder Name
	Detail string `json:"detail,omitempty"`
}

// Stufen der Risiken.
const (
	LvNote = 0
	LvWarn = 1
	LvHigh = 2
)

// Risk: Risiko oder Besonderheit.
type Risk struct {
	ID     string `json:"id"`
	Level  int    `json:"level"`
	Text   string `json:"text"`
	Unsure bool   `json:"unsure,omitempty"`
}

// Open: offener Punkt, den der Admin bestätigen oder korrigieren kann.
type Open struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Guess string `json:"guess,omitempty"` // Vorschlag für die Antwort
}

// HasRisk: gibt es ein Risiko mit dieser ID?
func (b *Brief) HasRisk(id string) bool {
	for _, r := range b.Risks {
		if r.ID == id {
			return true
		}
	}
	return false
}

// Worst: höchste Risikostufe, -1 = keine.
func (b *Brief) Worst() int {
	w := -1
	for _, r := range b.Risks {
		w = max(w, r.Level)
	}
	return w
}

// RiskCount: Anzahl je Stufe (hoch, mittel).
func (b *Brief) RiskCount() (high, warn int) {
	for _, r := range b.Risks {
		switch r.Level {
		case LvHigh:
			high++
		case LvWarn:
			warn++
		}
	}
	return
}

// Store: was gespeichert wird (letzter Steckbrief, ohne Auszüge).
func (b Brief) Store() Brief {
	b.Excerpts = nil
	for _, p := range b.Procs {
		if k, ok := lookup(p); ok && k.Manage {
			b.ProcAgents = addUniq(b.ProcAgents, p)
		}
	}
	b.Procs = nil
	b.Names = nil
	return b
}

func addUniq(dst []string, v string) []string {
	v = strings.TrimSpace(v)
	if v == "" {
		return dst
	}
	for _, x := range dst {
		if x == v {
			return dst
		}
	}
	return append(dst, v)
}

func sortedUniq(xs []string) []string {
	var out []string
	for _, x := range xs {
		out = addUniq(out, x)
	}
	sort.Strings(out)
	return out
}
