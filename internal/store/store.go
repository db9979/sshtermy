// Package store ist das Repository über dem verschlüsselten Vault: CRUD für
// Verbindungen, Tunnel und LLM-Konfiguration. Jede Änderung wird sofort
// verschlüsselt gespeichert (kein Klartext-Cache auf der Platte).
package store

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/syncx"
	"github.com/db9979/sshtermy/internal/vault"
)

// Dir liefert den Konfigurationsordner:
//
//	Windows: %APPDATA%\sshtermy
//	macOS:   ~/Library/Application Support/sshtermy
//	Linux:   $XDG_CONFIG_HOME/sshtermy bzw. ~/.config/sshtermy
//
// SSHTERMY_HOME überschreibt das (z. B. für eine portable Installation auf USB).
func Dir() (string, error) {
	if d := os.Getenv("SSHTERMY_HOME"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		if a := os.Getenv("APPDATA"); a != "" {
			return filepath.Join(a, "sshtermy"), nil
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "sshtermy"), nil
}

// Store bündelt Vault und entschlüsselte Daten.
type Store struct {
	mu   sync.RWMutex
	V    *vault.Vault
	data *domain.Data
	Dir  string

	// OnChange wird nach jeder lokalen Änderung aufgerufen (nicht nach dem
	// Übernehmen eines Sync-Stands), z. B. um einen Abgleich anzustoßen.
	OnChange func()
	// OnSaveError: Schreiben auf die Platte ist gescheitert (Platte voll,
	// Ordner schreibgeschützt). Viele Aufrufer verwerfen den Fehler; über
	// diesen Haken erfährt es der Nutzer trotzdem.
	OnSaveError func(error)
	// OnSideFileError: eine Nebendatei (brief.enc, metrics.enc,
	// inventory.enc) lässt sich nicht lesen oder entschlüsseln; solange
	// wird sie nicht überschrieben, Neues dort also nicht gespeichert.
	// Einmal je Datei, bis sie wieder lesbar ist. Kann aus jedem Läufer kommen.
	OnSideFileError func(path string, err error)
	// OnReload: ein anderes sshTermy hat gespeichert, die Daten sind neu
	// geladen (Fresh).
	OnReload func()
	rev      uint64 // zählt lokale Änderungen

	// Zwischenspeicher für Connections(): bei 500 Verbindungen kostet das
	// Sortieren pro Bild mehrere Millisekunden, und der Manager fragt pro
	// Bild mehrmals. gen zählt jede Änderung (persist, Laden, Sperren); ein
	// Eintrag gilt nur, solange seine gen aktuell ist.
	gen   atomic.Uint64
	cmu   sync.Mutex
	conns connCache

	late lateSave // vorgemerktes Speichern kleiner Änderungen (later.go)

	stats   cmdStats // Befehlsstatistik (cmdstats.go), nur lokal
	usage   aiUsage  // KI-Verbrauch je Tag (aiusage.go), nur lokal
	lbase   logBase  // Grundlinie des Log-Blicks (logbase.go), nur lokal
	vbase   logBase  // letzter Sicherheitscheck je Verbindung (vulnbase.go), nur lokal
	metrics encMap   // Messverlauf je Verbindung (encmap.go), nur lokal
	inv     encMap   // Inventar-Stand je Verbindung (encmap.go), nur lokal
	brief   encMap   // letzter Steckbrief je Verbindung (encmap.go), nur lokal
	live    encMap   // Inventar-Quellen mit Zugangsdaten (encmap.go), nur lokal

	// trashed: gelöschte Verbindungen, die „Rückgängig“ noch zurückholen
	// kann (trash.go); ihre Nebendaten bleiben bis Purge.
	tmu     sync.Mutex
	trashed map[string]bool
}

type connCache struct {
	gen uint64
	ok  bool
	cs  []domain.Connection
}

// changed macht den Zwischenspeicher ungültig.
func (s *Store) changed() { s.gen.Add(1) }

// Gen: Stand der Daten; ändert sich bei jedem Speichern. Die Oberfläche
// merkt sich darauf aufbauende Ergebnisse (Manager-Baum), solange er gleich bleibt.
func (s *Store) Gen() uint64 { return s.gen.Load() }

// Open öffnet (oder bereitet vor) den Store im Standardordner.
func Open() (*Store, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	v, err := vault.Open(filepath.Join(dir, "store.vault"))
	if err != nil {
		return nil, err
	}
	return &Store{V: v, Dir: dir}, nil
}

// KnownHostsPath: eigene known_hosts-Datei (OpenSSH-Format, öffentliche Daten).
func (s *Store) KnownHostsPath() string { return filepath.Join(s.Dir, "known_hosts") }

// Init legt einen neuen Store an.
func (s *Store) Init(password []byte, useDPAPI bool) error {
	if err := s.V.Create(password, useDPAPI); err != nil {
		return err
	}
	s.mu.Lock()
	s.data = domain.NewData()
	s.data.Settings.UseDPAPI = s.V.HasDPAPI()
	s.mu.Unlock()
	s.changed()
	return s.save()
}

// ChangeMaster ändert das Master-Passwort (newPw leer = bleibt) und schaltet
// das Entsperren per Windows-Anmeldung (DPAPI) ein oder aus. Beides nur mit
// dem bisherigen Passwort.
func (s *Store) ChangeMaster(oldPw, newPw []byte, dpapi bool) error {
	s.Fresh()
	if err := s.V.CheckPassword(oldPw); err != nil {
		return err
	}
	if len(newPw) > 0 {
		if err := s.V.ChangePassword(oldPw, newPw); err != nil {
			return err
		}
	}
	if dpapi != s.V.HasDPAPI() {
		if err := s.V.SetDPAPI(dpapi); err != nil {
			return err
		}
	}
	s.mu.Lock()
	if s.data != nil {
		s.data.Settings.UseDPAPI = s.V.HasDPAPI()
	}
	s.mu.Unlock()
	s.changed()
	return s.save()
}

// Fresh lädt die Daten neu, wenn ein anderes sshTermy (zweites Fenster,
// zweiter Start) die Datei inzwischen geschrieben hat. Jede ändernde Methode
// ruft das zuerst auf, die Oberfläche zusätzlich im Sekundentakt: so baut
// eine Änderung immer auf dem aktuellen Stand auf, statt die des anderen
// Programms still zu überschreiben. true = es wurde neu geladen.
func (s *Store) Fresh() bool {
	if s.V == nil || !s.V.ChangedOnDisk() { // V fehlt nur in Tests
		return false
	}
	d := domain.NewData()
	if err := s.V.Load(d); err != nil {
		return false // gerade unlesbar (z. B. anderes Passwort): Stand im Speicher behalten
	}
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return false
	}
	s.data = d
	s.mu.Unlock()
	s.takeLate() // Vorgemerktes galt dem alten Stand
	s.changed()
	if s.OnReload != nil {
		s.OnReload()
	}
	return true
}

// AfterUnlock lädt die Daten, nachdem der Vault entsperrt wurde.
func (s *Store) AfterUnlock() error {
	d := domain.NewData()
	if err := s.V.Load(d); err != nil {
		return err
	}
	// Früher lokale Einstellungen, die jetzt mit dem Sync gehen: eigene
	// Werte einmal mit frischer Zeit versehen (syncx.StampPromoted).
	stamped := syncx.StampPromoted(d, time.Now().UTC())
	s.mu.Lock()
	s.data = d
	s.mu.Unlock()
	s.changed()
	s.SweepSide()
	if stamped {
		return s.save()
	}
	return nil
}

// UpgradeKDF: nach dem Entsperren mit Passwort einen Passwort-Wrap mit
// älteren, schwächeren Argon2id-Werten nachziehen und gleich speichern.
// true = nachgezogen.
func (s *Store) UpgradeKDF(password []byte) (bool, error) {
	up, err := s.V.UpgradeKDF(password)
	if err != nil || !up {
		return false, err
	}
	s.changed()
	return true, s.save()
}

// Lock sperrt und verwirft die entschlüsselten Daten.
func (s *Store) Lock() {
	_ = s.Flush()
	s.mu.Lock()
	s.data = nil
	s.mu.Unlock()
	s.changed()
	s.forgetStats()
	s.V.Lock()
}

func (s *Store) save() error {
	s.takeLate() // dieses Speichern nimmt Vorgemerktes mit
	if err := s.persist(); err != nil {
		if s.OnSaveError != nil && !errors.Is(err, vault.ErrLocked) {
			s.OnSaveError(err)
		}
		return err
	}
	s.mu.Lock()
	s.rev++
	s.mu.Unlock()
	if s.OnChange != nil {
		s.OnChange()
	}
	return nil
}

func (s *Store) persist() error {
	s.changed()
	if s.V == nil {
		return vault.ErrLocked
	}
	// Sperre über Programme hinweg: zwischen Nachsehen und Schreiben darf
	// kein anderes sshTermy speichern.
	unlock := vault.FileLock(s.V.LockPath())
	defer unlock()
	s.mergeDisk()
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return vault.ErrLocked
	}
	return s.V.Save(s.data)
}

// mergeDisk: Hat ein anderes sshTermy seit unserem Fresh gespeichert (beide
// gleichzeitig geändert), wird dessen Stand wie beim Sync pro Eintrag
// eingearbeitet, statt ihn mit unserem zu überschreiben. Aufrufer hält die
// Dateisperre.
func (s *Store) mergeDisk() {
	if !s.V.ChangedOnDisk() {
		return
	}
	d := domain.NewData()
	if err := s.V.Load(d); err != nil {
		return // unlesbar: eigener Stand gilt (wie Fresh)
	}
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return
	}
	syncx.Merge(syncx.FromData(d, nil), syncx.FromData(s.data, nil), time.Now().UTC()).ApplyTo(s.data)
	s.mu.Unlock()
	if s.OnReload != nil {
		s.OnReload()
	}
}

// tombstone merkt eine gelöschte ID für den Sync (Aufrufer hält s.mu).
func (s *Store) tombstone(id string) {
	if s.data.Deleted == nil {
		s.data.Deleted = map[string]time.Time{}
	}
	s.data.Deleted[id] = time.Now().UTC()
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Connections: sortiert nach Ordner, dann Reihenfolge im Ordner, dann Alias.
// Der Aufrufer bekommt eine eigene Kopie und darf sie verändern.
func (s *Store) Connections() []domain.Connection {
	g := s.gen.Load()
	s.cmu.Lock()
	if c := s.conns; c.ok && c.gen == g {
		s.cmu.Unlock()
		return append([]domain.Connection(nil), c.cs...)
	}
	s.cmu.Unlock()

	s.mu.RLock()
	if s.data == nil {
		s.mu.RUnlock()
		return nil
	}
	out := s.sortedConns()
	s.mu.RUnlock()

	s.cmu.Lock()
	s.conns = connCache{gen: g, ok: true, cs: out}
	s.cmu.Unlock()
	return append([]domain.Connection(nil), out...)
}

// sortedConns (Aufrufer hält s.mu).
func (s *Store) sortedConns() []domain.Connection {
	out := append([]domain.Connection(nil), s.data.Connections...)
	for i := range out {
		out[i] = s.withLocalKey(out[i])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return false
	})
	// innerhalb eines Ordners wie im Baum
	for i := 0; i < len(out); {
		j := i
		for j < len(out) && out[j].Group == out[i].Group {
			j++
		}
		domain.SortConns(out[i:j])
		i = j
	}
	return out
}

func (s *Store) Connection(id string) (domain.Connection, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.Connection{}, false
	}
	for _, c := range s.data.Connections {
		if c.ID == id {
			return s.withLocalKey(c), true
		}
	}
	return domain.Connection{}, false
}

// withLocalKey: Verbindung, wie dieser Rechner sie benutzt (eigener Pfad zur
// Schlüsseldatei statt des synchronisierten). Aufrufer hält s.mu.
func (s *Store) withLocalKey(c domain.Connection) domain.Connection {
	if p := s.data.LocalKeys[c.ID]; p != "" && c.Auth == domain.AuthKeyFile {
		c.KeyPath = p
	}
	h, ok := s.data.ConnHere[c.ID]
	if !ok {
		h, ok = c.ByOS[domain.ThisOS()]
	}
	if ok {
		switch c.Protocol {
		case domain.ProtoLocal:
			c.LocalShell, c.LocalDir = h.LocalShell, h.LocalDir
		case domain.ProtoSerial:
			c.SerialPort = h.SerialPort
		}
	}
	return c
}

// ConnHere: eigene Werte dieses Rechners für eine Verbindung (ok = false,
// wenn sie die synchronisierten Werte nimmt).
func (s *Store) ConnHere(id string) (domain.ConnHere, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.ConnHere{}, false
	}
	h, ok := s.data.ConnHere[id]
	return h, ok
}

// UpsertConnectionHere speichert wie UpsertConnection. here != nil: Shell,
// Startordner bzw. serielle Schnittstelle gelten nur auf diesem Rechner,
// die Verbindung im Sync behält ihre bisherigen Werte. here == nil: die
// Werte gehen mit dem Sync, eine lokale Abweichung entfällt.
func (s *Store) UpsertConnectionHere(c domain.Connection, here *domain.ConnHere) (domain.Connection, error) {
	if here == nil {
		return s.UpsertConnectionScope(c, domain.ScopeAll)
	}
	c.LocalShell, c.LocalDir, c.SerialPort = here.LocalShell, here.LocalDir, here.SerialPort
	return s.UpsertConnectionScope(c, domain.ScopeHere)
}

// ConnScope: wofür Shell, Startordner und Schnittstelle der Verbindung
// gerade gelten (nur hier, je Betriebssystem oder für alle).
func (s *Store) ConnScope(id string) domain.Scope {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil || id == "" {
		return domain.ScopeAll
	}
	if _, ok := s.data.ConnHere[id]; ok {
		return domain.ScopeHere
	}
	for _, c := range s.data.Connections {
		if c.ID == id {
			if _, ok := c.ByOS[domain.ThisOS()]; ok {
				return domain.ScopeOS
			}
		}
	}
	return domain.ScopeAll
}

// UpsertConnectionScope speichert wie UpsertConnection; Shell, Startordner
// und Schnittstelle aus c gelten je nach scope für alle Rechner (die Werte
// dieses Betriebssystems und dieses Rechners entfallen), für alle Rechner
// mit diesem Betriebssystem (Connection.ByOS, geht mit dem Sync) oder nur
// hier (Data.ConnHere). Die übrigen Ebenen behalten ihre Werte.
func (s *Store) UpsertConnectionScope(c domain.Connection, scope domain.Scope) (domain.Connection, error) {
	s.Fresh()
	vals := domain.ConnHere{LocalShell: c.LocalShell, LocalDir: c.LocalDir, SerialPort: c.SerialPort}
	osk := domain.ThisOS()
	s.mu.RLock()
	var old domain.Connection
	if s.data != nil && c.ID != "" {
		for _, o := range s.data.Connections {
			if o.ID == c.ID {
				old = o
			}
		}
	}
	s.mu.RUnlock()
	byOS := map[string]domain.ConnHere{}
	for k, v := range old.ByOS {
		byOS[k] = v
	}
	if scope != domain.ScopeAll {
		c.LocalShell, c.LocalDir, c.SerialPort = old.LocalShell, old.LocalDir, old.SerialPort
	}
	switch scope {
	case domain.ScopeOS:
		byOS[osk] = vals
	case domain.ScopeAll:
		delete(byOS, osk)
	}
	c.ByOS = byOS
	if len(byOS) == 0 {
		c.ByOS = nil
	}
	out, err := s.UpsertConnection(c)
	if err != nil {
		return out, err
	}
	s.mu.Lock()
	if scope != domain.ScopeHere {
		delete(s.data.ConnHere, out.ID)
	} else {
		if s.data.ConnHere == nil {
			s.data.ConnHere = map[string]domain.ConnHere{}
		}
		s.data.ConnHere[out.ID] = vals
	}
	out = s.withLocalKey(out)
	s.mu.Unlock()
	return out, s.persist()
}

// SetLocalKeyPath legt fest, wo die Schlüsseldatei einer Verbindung auf
// diesem Rechner liegt. Der synchronisierte Pfad (für die anderen Rechner)
// bleibt unverändert. Leer = wieder den synchronisierten Pfad nehmen.
func (s *Store) SetLocalKeyPath(id, path string) error {
	s.Fresh()
	home, _ := os.UserHomeDir()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	s.setLocalKey(id, domain.PortableKeyPath(path, home))
	s.mu.Unlock()
	return s.save()
}

// setLocalKey (Aufrufer hält s.mu).
func (s *Store) setLocalKey(id, path string) {
	if path == "" {
		delete(s.data.LocalKeys, id)
		return
	}
	if s.data.LocalKeys == nil {
		s.data.LocalKeys = map[string]string{}
	}
	s.data.LocalKeys[id] = path
}

// keyPathFor: Schlüsselpfad beim Speichern aufteilen. Der synchronisierte
// Pfad gehört dem Rechner, auf dem er gewählt wurde. Gibt es ihn hier nicht
// (z. B. C:\Users\… am Mac) und wird ein anderer gewählt, gilt der neue nur
// lokal, sonst bräche der Sync die Verbindung auf dem anderen Rechner.
// Aufrufer hält s.mu.
func (s *Store) keyPathFor(c *domain.Connection, old domain.Connection, found bool, home string) {
	c.CertPath = domain.PortableKeyPath(c.CertPath, home)
	if c.Auth != domain.AuthKeyFile || c.KeyPath == "" {
		s.setLocalKey(c.ID, "")
		return
	}
	c.KeyPath = domain.PortableKeyPath(c.KeyPath, home)
	if !found {
		return
	}
	local := s.data.LocalKeys[c.ID]
	eff := old.KeyPath
	if local != "" {
		eff = local
	}
	switch {
	case c.KeyPath == domain.PortableKeyPath(eff, home): // Pfad nicht geändert
		c.KeyPath = old.KeyPath
	case old.Auth == domain.AuthKeyFile && old.KeyPath != "" && (local != "" || !fileExists(domain.ExpandKeyPath(old.KeyPath, home))):
		s.setLocalKey(c.ID, c.KeyPath)
		c.KeyPath = old.KeyPath
	default:
		s.setLocalKey(c.ID, "")
	}
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// Validate prüft Pflichtfelder (die Oberfläche zeigt den Text an).
func Validate(c domain.Connection) error {
	switch {
	case strings.TrimSpace(c.Alias) == "":
		return errors.New(i18n.T("Alias fehlt"))
	case strings.TrimSpace(c.Host) == "" && !c.Protocol.NoHost():
		return errors.New(i18n.T("Host fehlt"))
	case c.Port < 0 || c.Port > 65535:
		return errors.New(i18n.T("Port ungültig"))
	case c.Protocol == domain.ProtoSerial && (c.Baud < 0 || c.Baud > 4000000):
		return errors.New(i18n.T("Baudrate ungültig"))
	case c.Protocol == domain.ProtoWinRM && strings.TrimSpace(c.Username) == "":
		return errors.New(i18n.T("Benutzer fehlt"))
	case c.Protocol == domain.ProtoWinRM && c.WinRMAuth == "basic" && !c.WinRMHTTPS:
		return errors.New(i18n.T("Basic-Anmeldung nur über HTTPS (sonst geht das Passwort lesbar übers Netz)"))
	case c.Protocol.Raw(): // Telnet/Konsole: Anmeldung optional, am Gerät
	case strings.TrimSpace(c.Username) == "":
		return errors.New(i18n.T("Benutzer fehlt"))
	case c.Auth == domain.AuthKeyFile && c.KeyPath == "" && !c.KeyPEM.IsSet():
		return errors.New(i18n.T("Keyfile: Pfad oder eingebetteten Key angeben"))
	}
	return nil
}

// UpsertConnection legt an (ID leer) oder ändert.
func (s *Store) UpsertConnection(c domain.Connection) (domain.Connection, error) {
	s.Fresh()
	// Benutzer und Anmeldung dürfen aus dem Ordner kommen (domain/creds.go)
	if err := Validate(s.WithFolderCreds(c)); err != nil {
		return c, err
	}
	c.Group = domain.NormPath(c.Group)
	home, _ := os.UserHomeDir()
	s.mu.Lock()
	c.UpdatedAt = time.Now().UTC()
	if c.ID == "" {
		c.ID, c.CreatedAt = newID(), time.Now()
		c.Order = s.nextOrder(c.Group)
		s.keyPathFor(&c, domain.Connection{}, false, home)
		s.data.Connections = append(s.data.Connections, c)
	} else {
		var old domain.Connection
		found := false
		for _, o := range s.data.Connections {
			if o.ID == c.ID {
				old, found = o, true
			}
		}
		prevLocal := s.data.LocalKeys[c.ID]
		s.keyPathFor(&c, old, found, home)
		// automatisch eingebetteter Key (EmbedKeys) passt nicht mehr, wenn
		// sich Pfad oder Anmeldung geändert haben: neu einbetten lassen
		if c.KeyAuto && (c.Auth != domain.AuthKeyFile || c.KeyPath != old.KeyPath || s.data.LocalKeys[c.ID] != prevLocal) {
			c.KeyPEM, c.KeyAuto = "", false
		}
		for i := range s.data.Connections {
			if s.data.Connections[i].ID == c.ID {
				if s.data.Connections[i].Group != c.Group { // anderer Ordner: hinten anstellen
					c.Order = s.nextOrder(c.Group)
				}
				s.data.Connections[i] = c
			}
		}
		if !found {
			s.data.Connections = append(s.data.Connections, c)
		}
	}
	c = s.withLocalKey(c)
	s.mu.Unlock()
	return c, s.save()
}

// SetProfile speichert nur das Systemprofil einer Verbindung (die übrigen
// Felder bleiben, wie sie im Store stehen, auch wenn sie inzwischen jemand
// bearbeitet hat).
func (s *Store) SetProfile(id string, p domain.SystemProfile) error {
	s.Fresh()
	s.mu.Lock()
	found := false
	for i := range s.data.Connections {
		if s.data.Connections[i].ID == id {
			cp := p
			cp.Failed = append([]string(nil), p.Failed...)
			cp.Learned = append([]domain.Correction(nil), p.Learned...)
			s.data.Connections[i].Profile = &cp
			s.data.Connections[i].UpdatedAt = time.Now().UTC()
			found = true
		}
	}
	s.mu.Unlock()
	if !found {
		return nil
	}
	return s.save()
}

// AddConnections legt mehrere Verbindungen auf einmal an (Import) und
// speichert nur einmal. Vorbelegte IDs bleiben erhalten (damit Jump-Hosts
// innerhalb des Imports aufeinander zeigen können).
func (s *Store) AddConnections(cs []domain.Connection) ([]domain.Connection, error) {
	s.Fresh()
	for _, c := range cs {
		if err := Validate(s.WithFolderCreds(c)); err != nil {
			return nil, errors.New(c.Alias + ": " + err.Error())
		}
	}
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return nil, vault.ErrLocked
	}
	now := time.Now().UTC()
	home, _ := os.UserHomeDir()
	out := make([]domain.Connection, len(cs))
	for i, c := range cs {
		if c.ID == "" {
			c.ID = newID()
		}
		if c.Auth == domain.AuthKeyFile {
			c.KeyPath = domain.PortableKeyPath(c.KeyPath, home)
		}
		c.CertPath = domain.PortableKeyPath(c.CertPath, home)
		c.Group = domain.NormPath(c.Group)
		c.Order = s.nextOrder(c.Group)
		c.CreatedAt, c.UpdatedAt = now, now
		s.data.Connections = append(s.data.Connections, c)
		out[i] = c
	}
	s.mu.Unlock()
	return out, s.save()
}

// NewID: neue, zufällige ID für einen Datensatz.
func NewID() string { return newID() }

// DeleteConnection entfernt auch die Tunnel dieser Verbindung, endgültig:
// Steckbrief, Messverlauf und Inventar gehen mit (ohne Papierkorb).
func (s *Store) DeleteConnection(id string) error {
	err := s.deleteConnection(id)
	if err == nil {
		s.purgeSide(id)
	}
	return err
}

func (s *Store) deleteConnection(id string) error {
	s.Fresh()
	s.mu.Lock()
	cs := s.data.Connections[:0]
	for _, c := range s.data.Connections {
		if c.ID != id {
			cs = append(cs, c)
		}
	}
	s.data.Connections = cs
	delete(s.data.LocalKeys, id)
	delete(s.data.ConnHere, id)
	s.tombstone(id)
	ts := s.data.Tunnels[:0]
	for _, t := range s.data.Tunnels {
		if t.ConnectionID != id {
			ts = append(ts, t)
		} else {
			s.tombstone(t.ID)
		}
	}
	s.data.Tunnels = ts
	s.mu.Unlock()
	s.dropStats(id)
	return s.save()
}

// Touch merkt die letzte Nutzung.
func (s *Store) Touch(id string) {
	s.Fresh()
	s.mu.Lock()
	for i := range s.data.Connections {
		if s.data.Connections[i].ID == id {
			s.data.Connections[i].LastUsed = time.Now()
		}
	}
	s.mu.Unlock()
	s.saveSoon()
}

// Tunnels einer Verbindung ("" = alle).
func (s *Store) Tunnels(connID string) []domain.Tunnel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	var out []domain.Tunnel
	for _, t := range s.data.Tunnels {
		if connID == "" || t.ConnectionID == connID {
			out = append(out, t)
		}
	}
	return out
}

func (s *Store) UpsertTunnel(t domain.Tunnel) (domain.Tunnel, error) {
	s.Fresh()
	if t.BindHost == "" {
		t.BindHost = "127.0.0.1"
	}
	s.mu.Lock()
	t.UpdatedAt = time.Now().UTC()
	if t.ID == "" {
		t.ID = newID()
		s.data.Tunnels = append(s.data.Tunnels, t)
	} else {
		for i := range s.data.Tunnels {
			if s.data.Tunnels[i].ID == t.ID {
				s.data.Tunnels[i] = t
			}
		}
	}
	s.mu.Unlock()
	return t, s.save()
}

func (s *Store) DeleteTunnel(id string) error {
	s.Fresh()
	s.mu.Lock()
	ts := s.data.Tunnels[:0]
	for _, t := range s.data.Tunnels {
		if t.ID != id {
			ts = append(ts, t)
		}
	}
	s.data.Tunnels = ts
	s.tombstone(id)
	s.mu.Unlock()
	return s.save()
}

func (s *Store) LLM() domain.LLMConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.DefaultLLM()
	}
	return s.data.LLM
}

func (s *Store) SetLLM(c domain.LLMConfig) error {
	s.Fresh()
	s.mu.Lock()
	s.data.LLM = c
	s.data.LLMUpdatedAt = time.Now().UTC()
	s.mu.Unlock()
	return s.save()
}

func (s *Store) Settings() domain.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.Settings{}
	}
	return s.data.Settings
}

// ---------------------------------------------------------------- Sync

// SyncConfig: lokale Sync-Einstellungen.
func (s *Store) SyncConfig() domain.SyncConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.SyncConfig{}
	}
	return s.data.Sync
}

// SetSyncConfig speichert die Sync-Einstellungen (löst keinen Abgleich aus).
func (s *Store) SetSyncConfig(c domain.SyncConfig) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	s.data.Sync = c
	s.mu.Unlock()
	return s.persist()
}

// ForgetArchived merkt sich, dass ein Archiv-Eintrag (Sicherung, Protokoll)
// hier gelöscht wurde, damit er auch im Sync-Archiv und auf den anderen
// Rechnern verschwindet. key: syncx.ArchiveTombstone(...).
func (s *Store) ForgetArchived(key string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	s.tombstone(key)
	s.mu.Unlock()
	return s.persist()
}

// Snapshot liefert eine Kopie der Daten und den Änderungszähler.
func (s *Store) Snapshot() (*domain.Data, uint64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil, 0, vault.ErrLocked
	}
	d := *s.data
	d.Connections = append([]domain.Connection(nil), s.data.Connections...)
	d.Tunnels = append([]domain.Tunnel(nil), s.data.Tunnels...)
	d.Runbooks = append([]domain.Runbook(nil), s.data.Runbooks...)
	d.Folders = append([]domain.Folder(nil), s.data.Folders...)
	d.Deleted = map[string]time.Time{}
	for k, v := range s.data.Deleted {
		d.Deleted[k] = v
	}
	return &d, s.rev, nil
}

// ApplySync übernimmt einen Sync-Stand. Gab es seit dem Snapshot (rev)
// lokale Änderungen, wird stattdessen merge auf den aktuellen Stand
// angewendet und changed = true gemeldet (dann bitte erneut abgleichen).
func (s *Store) ApplySync(rev uint64, apply func(d *domain.Data)) (changed bool, err error) {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return false, vault.ErrLocked
	}
	apply(s.data)
	changed = s.rev != rev
	s.mu.Unlock()
	return changed, s.persist()
}

// Update ändert den Stand in einem Schritt und speichert einmal (z. B. bei
// der Übernahme eines Team-Pakets).
func (s *Store) Update(f func(d *domain.Data)) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	f(s.data)
	s.mu.Unlock()
	return s.save()
}

// UpdateSettings ändert die Einstellungen und speichert.
func (s *Store) UpdateSettings(f func(*domain.Settings)) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	before, _ := json.Marshal(s.data.Settings.SyncedPart())
	beforeF := syncx.SettingsFields(s.data.Settings)
	f(&s.data.Settings)
	if after, _ := json.Marshal(s.data.Settings.SyncedPart()); !bytes.Equal(before, after) {
		now := time.Now().UTC()
		// Sync: pro Feld gewinnt die neuere Änderung (syncx/settingsmerge.go)
		s.data.SettingsFieldAt = syncx.StampSettings(s.data.SettingsFieldAt, s.data.SettingsUpdatedAt, beforeF, syncx.SettingsFields(s.data.Settings), now)
		s.data.SettingsUpdatedAt = now
	}
	s.mu.Unlock()
	return s.save()
}

// UpdateSchedules ändert die Zeitpläne. Geänderte Einträge bekommen einen
// neuen UpdatedAt (Sync pro Eintrag), entfernte einen Grabstein.
func (s *Store) UpdateSchedules(f func([]domain.Schedule) []domain.Schedule) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	before := map[string][]byte{}
	for _, x := range s.data.Settings.Schedules {
		before[x.ID], _ = json.Marshal(x)
	}
	list := f(append([]domain.Schedule(nil), s.data.Settings.Schedules...))
	now := time.Now().UTC()
	seen := map[string]bool{}
	changed := false
	for i := range list {
		seen[list[i].ID] = true
		if b, _ := json.Marshal(list[i]); !bytes.Equal(b, before[list[i].ID]) {
			list[i].UpdatedAt, changed = now, true
		}
	}
	for id := range before {
		if !seen[id] {
			s.tombstone(id)
			changed = true
		}
	}
	s.data.Settings.Schedules = list
	s.mu.Unlock()
	if !changed {
		return nil
	}
	return s.save()
}

// Runbooks liefert alle Runbooks, die für connID gelten (eigene und globale),
// zuletzt benutzte zuerst.
func (s *Store) Runbooks(connID string) []domain.Runbook {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	var out []domain.Runbook
	for _, r := range s.data.Runbooks {
		if connID == "" || r.ConnectionID == "" || r.ConnectionID == connID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].LastUsed, out[j].LastUsed
		if a.IsZero() {
			a = out[i].CreatedAt
		}
		if b.IsZero() {
			b = out[j].CreatedAt
		}
		return a.After(b)
	})
	return out
}

func (s *Store) UpsertRunbook(r domain.Runbook) (domain.Runbook, error) {
	s.Fresh()
	r.Name, r.Goal = strings.TrimSpace(r.Name), strings.TrimSpace(r.Goal)
	if r.Goal == "" {
		return r, errors.New(i18n.T("Ziel fehlt"))
	}
	if r.Name == "" {
		r.Name = r.Goal
	}
	s.mu.Lock()
	r.UpdatedAt = time.Now().UTC()
	if r.ID == "" {
		r.ID, r.CreatedAt = newID(), time.Now()
		s.data.Runbooks = append(s.data.Runbooks, r)
	} else {
		for i := range s.data.Runbooks {
			if s.data.Runbooks[i].ID == r.ID {
				s.data.Runbooks[i] = r
			}
		}
	}
	s.mu.Unlock()
	return r, s.save()
}

func (s *Store) DeleteRunbook(id string) error {
	s.Fresh()
	s.mu.Lock()
	rs := s.data.Runbooks[:0]
	for _, r := range s.data.Runbooks {
		if r.ID != id {
			rs = append(rs, r)
		}
	}
	s.data.Runbooks = rs
	s.tombstone(id)
	s.mu.Unlock()
	return s.save()
}

// UseRunbook zählt eine Benutzung (für die Sortierung). Wer es startet, hat
// die Schritte gesehen: die Team-Markierung fällt weg.
func (s *Store) UseRunbook(id string) {
	s.Fresh()
	s.mu.Lock()
	for i := range s.data.Runbooks {
		if s.data.Runbooks[i].ID == id {
			s.data.Runbooks[i].Uses++
			s.data.Runbooks[i].LastUsed = time.Now()
			s.data.Runbooks[i].TeamChanged = false // angesehen und bewusst gestartet
		}
	}
	s.mu.Unlock()
	s.saveSoon()
}

// LogDir: Ordner der verschlüsselten Sitzungsprotokolle (im Sync nur über das
// zuschaltbare Archiv, siehe syncx/archive.go).
func (s *Store) LogDir() string { return filepath.Join(s.Dir, "logs") }

// SessionLogKey: eigener Schlüssel für die Sitzungsprotokolle, abgeleitet aus
// dem Store-Schlüssel (nur bei entsperrtem Store).
func (s *Store) SessionLogKey() ([]byte, error) { return s.V.DeriveKey("sessionlog") }
