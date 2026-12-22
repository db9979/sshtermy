// Package rpglink: Weg der Runde aus Deimelis nach draußen. Das Spiel selbst
// (internal/rpg) kennt weder Netz noch Schlüssel; hier werden die Daten aus
// internal/rpg/round verschlüsselt und über Ordner, WebDAV oder als Text
// („Flaschenpost“) ausgetauscht.
package rpglink

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/syncx"
)

// New: Runde gründen (code leer) oder beitreten. Gleicher Name und gleicher
// Code ergeben dieselbe Kennung: so spielt man auf zwei Rechnern als eine
// Person.
func New(code, name string) (*round.Round, error) {
	if code == "" {
		code = round.NewCode()
	}
	code, err := round.NormCode(code)
	if err != nil {
		return nil, err
	}
	name = round.Clean(name, round.NameLen)
	if name == "" {
		return nil, errors.New(i18n.T("Der Name fehlt."))
	}
	k := syncx.CodeKey(code)
	return &round.Round{Code: code, Key: k.Marshal(), Me: round.Member{V: 1, ID: k.GameID("mitspieler/" + strings.ToLower(name)), Name: name}}, nil
}

// Parse: Runde aus der Ablage dieses Rechners.
func Parse(data []byte) (*round.Round, error) {
	var r round.Round
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if _, err := syncx.ParseKey(r.Key); err != nil || r.Me.ID == "" {
		return nil, round.ErrCode
	}
	return &r, nil
}

// ---------------------------------------------------------------- Ablage

// Open: Ablage zu einem Ort: Ordner (auch ~/…) oder WebDAV-Adresse
// https://name:passwort@rechner/ordner/.
func Open(loc string) (syncx.ArchiveStore, error) {
	loc = strings.TrimSpace(loc)
	if loc == "" {
		return nil, errors.New(i18n.T("Noch kein Ordner gewählt."))
	}
	if !strings.HasPrefix(loc, "https://") && !strings.HasPrefix(loc, "http://") {
		return syncx.Folder{Dir: syncx.ExpandHome(loc)}.Archive(), nil
	}
	u, err := url.Parse(loc)
	if err != nil || u.Host == "" {
		return nil, errors.New(i18n.T("Die Adresse ist ungültig."))
	}
	w := &syncx.WebDAV{}
	if u.User != nil {
		w.User = u.User.Username()
		w.Password, _ = u.User.Password()
		u.User = nil
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	w.URL = u.String()
	return w.Archive(), nil
}

// HideLoc: Ort ohne Passwort, zum Anzeigen.
func HideLoc(loc string) string {
	if u, err := url.Parse(loc); err == nil && u.User != nil {
		u.User = url.User(u.User.Username())
		return u.String()
	}
	return loc
}

// Sync: Dateien der anderen holen, eigene schreiben. Unlesbare Dateien
// (fremde Runde im selben Ordner, halb geschrieben) werden übergangen.
func Sync(ctx context.Context, r round.Round, now time.Time) (round.Round, error) {
	st, err := Open(r.Loc)
	if err != nil {
		return r, err
	}
	k, err := syncx.ParseKey(r.Key)
	if err != nil {
		return r, err
	}
	r.Friends = slices.Clone(r.Friends)
	items, err := syncx.Games(ctx, st, k, round.MaxMembers+1, round.MaxFile)
	if err != nil {
		return r, err
	}
	var theirs *round.Member
	for _, it := range items {
		if m, ok := round.Decode(it.Data); ok && m.ID == it.ID {
			if m.ID == r.Me.ID {
				theirs = &m
			}
			r.Take(m)
		}
	}
	r.Tidy()
	data, err := json.Marshal(r.Me)
	if err != nil {
		return r, err
	}
	if theirs != nil {
		if old, err := json.Marshal(*theirs); err == nil && string(old) == string(data) {
			r.Ran = now
			return r, nil // nichts Neues von mir
		}
	}
	if err := syncx.PutGame(ctx, st, k, r.Me.ID, data, ""); err != nil {
		return r, err
	}
	r.Ran = now
	return r, nil
}

// ---------------------------------------------------------------- Flaschenpost

const bottleMark = "DEIMELIS1:"

// ErrBottle: Text ist keine lesbare Flaschenpost dieser Runde.
var ErrBottle = i18n.NewError("Diese Flaschenpost gehört nicht zu eurer Runde oder ist unvollständig kopiert.")

// Bottle: das Neueste von mir als Text zum Verschicken.
func Bottle(r *round.Round) (string, error) {
	k, err := syncx.ParseKey(r.Key)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(r.Brief())
	if err != nil {
		return "", err
	}
	s, err := k.SealBottle(data)
	return bottleMark + s, err
}

// Uncork: Flaschenpost eines Mitspielers öffnen. Liefert seinen Namen.
func Uncork(r *round.Round, text string) (string, error) {
	text = strings.Join(strings.Fields(text), "") // Chats brechen lange Texte um
	i := strings.Index(text, bottleMark)
	if i < 0 {
		return "", ErrBottle
	}
	k, err := syncx.ParseKey(r.Key)
	if err != nil {
		return "", err
	}
	data, err := k.OpenBottle(text[i+len(bottleMark):], round.MaxFile)
	if err != nil {
		return "", ErrBottle
	}
	m, ok := round.Decode(data)
	if !ok {
		return "", ErrBottle
	}
	r.Take(m)
	r.Tidy()
	return m.Name, nil
}
