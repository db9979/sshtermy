package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/keychain"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Geheimnisse im Sync, nur auf Wunsch (Standard aus, gilt für alle Rechner):
//
//   - Schlüsseldateien mitnehmen (Settings.EmbedKeys): vor jedem Abgleich
//     bettet ein Rechner die Keys ein, die bei ihm als Datei liegen. Andere
//     Rechner nehmen ihre eigene Datei, wenn es sie gibt, sonst den Key aus
//     dem Sync.
//   - Schlüsselbund mitnehmen (Settings.SyncKeychain): Passwörter und
//     Passphrasen aus dem Schlüsselbund des Systems gehen verschlüsselt mit
//     und landen auf jedem Rechner in dessen Schlüsselbund.

// keychainKinds: welche Einträge je Verbindung mitgehen.
var keychainKinds = []string{sshx.SecretPassword, sshx.SecretPassphrase, sshx.SecretSudo}

func secretSum(v string) string {
	h := sha256.Sum256([]byte("sshtermy-keychain\x00" + v))
	return hex.EncodeToString(h[:8])
}

// claimSecrets läuft vor jedem Abgleich: eingebettete Keys und geänderte
// Schlüsselbund-Einträge dieses Rechners in den Store.
func (a *App) claimSecrets() {
	set := a.st.Settings()
	if set.EmbedKeys {
		if n, _ := a.st.EmbedKeyFiles(sshx.KeyFileBytes); n > 0 {
			a.flash(i18n.F("%d Schlüsseldateien gehen jetzt verschlüsselt mit dem Sync mit", n))
		}
	}
	if !set.SyncKeychain || !keychain.Available() {
		return
	}
	cfg := a.st.SyncConfig()
	seen := map[string]string{}
	for k, v := range cfg.KeychainSeen {
		seen[k] = v
	}
	inSync := map[string]bool{}
	for _, x := range a.st.Secrets() {
		inSync[x.Account] = true
	}
	now := time.Now().UTC()
	var put []domain.SyncSecret
	for _, c := range a.st.Connections() {
		if !c.Keychain {
			continue
		}
		for _, kind := range keychainKinds {
			acct := sshx.KeychainAccount(c.ID, kind)
			v := sshx.KeychainSecret(c.ID, kind)
			if v == "" || seen[acct] == secretSum(v) {
				continue // nichts da oder unverändert seit dem letzten Blick
			}
			if seen[acct] == "" && inSync[acct] {
				continue // erster Blick, der Sync hat schon einen Wert: der kommt hierher
			}
			seen[acct] = secretSum(v)
			put = append(put, domain.SyncSecret{Account: acct, Value: domain.Secret(v), At: now})
		}
	}
	if len(put) == 0 {
		return
	}
	if _, err := a.st.PutSecrets(put); err != nil {
		return
	}
	cfg = a.st.SyncConfig()
	cfg.KeychainSeen = seen
	_ = a.st.SetSyncConfig(cfg)
}

// applySecrets läuft nach jedem Abgleich: Einträge aus dem Sync in den
// Schlüsselbund dieses Rechners, wenn sie dort fehlen oder anders sind.
func (a *App) applySecrets() {
	set := a.st.Settings()
	if !set.SyncKeychain || !keychain.Available() {
		return
	}
	cfg := a.st.SyncConfig()
	seen := map[string]string{}
	for k, v := range cfg.KeychainSeen {
		seen[k] = v
	}
	conns := map[string]domain.Connection{}
	for _, c := range a.st.Connections() {
		conns[c.ID] = c
	}
	n, dirty := 0, false
	for _, x := range a.st.Secrets() {
		c, ok := conns[x.ConnID()]
		if !ok || !c.Keychain {
			continue
		}
		kind := x.Account[len(c.ID)+1:]
		v := x.Value.Reveal()
		if sshx.KeychainSecret(c.ID, kind) == v {
			if seen[x.Account] != secretSum(v) {
				seen[x.Account], dirty = secretSum(v), true
			}
			continue
		}
		if err := sshx.SetKeychainSecret(c, kind, v); err != nil {
			continue // bleibt beim alten Stand, der zählt dann nicht als Änderung
		}
		seen[x.Account], dirty = secretSum(v), true
		n++
	}
	if dirty {
		cfg = a.st.SyncConfig()
		cfg.KeychainSeen = seen
		_ = a.st.SetSyncConfig(cfg)
	}
	if n > 0 {
		a.flash(i18n.F("%d Passwörter aus dem Sync %s abgelegt", n, keychainIn()))
	}
}

// toggleEmbedKeys: Schlüsseldateien verschlüsselt im Sync mitnehmen.
func (a *App) toggleEmbedKeys() tea.Cmd {
	on := !a.st.Settings().EmbedKeys
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.EmbedKeys = on }); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	if on {
		a.flash(i18n.T("Schlüsseldateien gehen ab dem nächsten Sync verschlüsselt mit (alle Rechner)"))
	} else {
		a.flash(i18n.T("Schlüsseldateien gehen nicht mehr mit · mitgenommene Keys fallen beim nächsten Sync heraus"))
	}
	return nil
}

// toggleSyncKeychain: Schlüsselbund-Passwörter verschlüsselt im Sync.
func (a *App) toggleSyncKeychain() tea.Cmd {
	on := !a.st.Settings().SyncKeychain
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.SyncKeychain = on }); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	if on {
		cfg := a.st.SyncConfig()
		cfg.KeychainSeen = nil // alles einmal neu ansehen
		_ = a.st.SetSyncConfig(cfg)
		a.flash(i18n.F("Passwörter %s gehen ab dem nächsten Sync verschlüsselt mit (alle Rechner)", keychainIn()))
	} else {
		_ = a.st.ClearSecrets()
		a.flash(i18n.T("Schlüsselbund geht nicht mehr mit · Einträge in den Schlüsselbunden der Rechner bleiben"))
	}
	return nil
}
