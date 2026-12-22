// Package round: Runde in Deimelis (Mehrspieler Stufe 1), der Teil ohne
// Netz und Schlüssel: Daten, Prüfen, Zusammenführen. Verschlüsselung und
// Transport liegen in internal/rpglink. Mitspieler
// teilen kleine verschlüsselte Dateien über einen gemeinsamen Ordner oder
// WebDAV, oder schicken sie sich als Text („Flaschenpost“). Jeder schreibt
// nur seine eigene Datei. Es gibt keinen Server, und hinein kommen nur
// Spieldaten: nie Verbindungen, Zugangsdaten oder der Name des Rechners.
package round

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Grenzen: fremde Dateien sind fremde Eingaben.
const (
	NameLen    = 20
	TextLen    = 90
	SagaLen    = 1600 // Zeichen einer Heldengeschichte
	maxShades  = 12
	maxNotes   = 5
	MaxParcels = 5 // unterwegs, von einem Mitspieler
	maxDaily   = 31
	maxGot     = 200
	MaxMarks   = 60 // Sterne und Bestenlisten eigener Abenteuer
	MaxMembers = 20
	MaxFile    = 256 << 10
)

// Parcel: ein Gegenstand auf dem Weg zu einem Mitspieler.
type Parcel struct {
	ID   string    `json:"id"`
	To   string    `json:"to"`   // Kennung des Empfängers
	From string    `json:"from"` // Name des Absenders (setzt der Empfänger)
	Item game.Item `json:"item"`
	At   time.Time `json:"at"`
}

// Result: Ergebnis eines Tageslaufs.
type Result struct {
	Date  string    `json:"date"`
	Score int       `json:"score"`
	End   string    `json:"end"`
	Day   int       `json:"day"`
	Level int       `json:"level"`
	At    time.Time `json:"at"`
}

// Member: alles, was ein Mitspieler teilt (eine Datei).
type Member struct {
	V        int          `json:"v"`
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	At       time.Time    `json:"at"`
	Now      *game.Shade  `json:"now,omitempty"` // Held, der gerade lebt
	Trophies int          `json:"trophies,omitempty"`
	Shades   []game.Shade `json:"shades,omitempty"`
	Notes    []game.Note  `json:"notes,omitempty"`
	Parcels  []Parcel     `json:"parcels,omitempty"`
	Daily    []Result     `json:"daily,omitempty"`
	Got      []string     `json:"got,omitempty"`  // angekommene Pakete
	Read     []string     `json:"read,omitempty"` // gelesene Steine, geehrte Gräber
	Sent     time.Time    `json:"sent,omitzero"`  // letztes Paket (eines je Tag)
	// Marks: Sterne und beste Läufe in eigenen Abenteuern
	Marks []adventure.Mark `json:"marks,omitempty"`
}

// Round: Stand auf diesem Rechner (verschlüsselt abgelegt).
type Round struct {
	Code    string    `json:"code"`
	Key     string    `json:"key"`
	Loc     string    `json:"loc,omitempty"` // Ordner oder WebDAV-Adresse
	Me      Member    `json:"me"`
	Friends []Member  `json:"friends,omitempty"`
	Ran     time.Time `json:"ran,omitzero"`
	Err     string    `json:"err,omitempty"`
}

const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// NewCode: Rundencode mit rund 79 Bit Zufall. Er ist zugleich das Passwort,
// darum wird er nie selbst gewählt.
func NewCode() string {
	var sb strings.Builder
	for i := 0; i < 16; {
		var b [1]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic(err)
		}
		if int(b[0]) >= 256/len(codeAlphabet)*len(codeAlphabet) {
			continue // gleichmäßig verteilt
		}
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteByte(codeAlphabet[int(b[0])%len(codeAlphabet)])
		i++
	}
	return sb.String()
}

// ErrCode: so sieht kein Rundencode aus.
var ErrCode = i18n.NewError("Das ist kein Rundencode (16 Zeichen, z. B. K7QF-3MWA-9XTC-R2HD).")

// NormCode: Eingabe auf die Form XXXX-XXXX-XXXX-XXXX bringen.
func NormCode(s string) (string, error) {
	var sb strings.Builder
	n := 0
	for _, c := range strings.ToUpper(s) {
		if c == '-' || unicode.IsSpace(c) {
			continue
		}
		if !strings.ContainsRune(codeAlphabet, c) || n >= 16 {
			return "", ErrCode
		}
		if n > 0 && n%4 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteRune(c)
		n++
	}
	if n != 16 {
		return "", ErrCode
	}
	return sb.String(), nil
}

// Clean: fremder Text ohne Steuerzeichen und Richtungswechsel, höchstens n
// Zeichen.
func Clean(s string, n int) string {
	var sb strings.Builder
	left, space := n, false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = sb.Len() > 0
			continue
		}
		if !unicode.IsGraphic(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r == unicode.ReplacementChar {
			continue
		}
		if space {
			if left <= 1 {
				break
			}
			sb.WriteByte(' ')
			left--
			space = false
		}
		if left <= 0 {
			break
		}
		sb.WriteRune(r)
		left--
	}
	return sb.String()
}

func cleanID(s string) string { return Clean(s, 80) }

// sane: fremden Stand prüfen und beschneiden.
func sane(m Member) (Member, bool) {
	m.ID, m.Name = cleanID(m.ID), Clean(m.Name, NameLen)
	if m.ID == "" || m.Name == "" {
		return m, false
	}
	m.Trophies = min(max(m.Trophies, 0), 999)
	shade := func(s game.Shade) (game.Shade, bool) {
		s.ID, s.Name, s.Place, s.Player = cleanID(s.ID), Clean(s.Name, 24), Clean(s.Place, 40), m.Name
		s.End, s.Cause, s.CauseArg = Clean(s.End, 20), Clean(s.Cause, 20), Clean(s.CauseArg, 40)
		s.Day = min(max(s.Day, 1), 99999)
		s.Saga = CleanText(s.Saga, SagaLen)
		return s, s.Valid()
	}
	if m.Now != nil {
		n := *m.Now
		n.ID = "jetzt"
		if n, ok := shade(n); ok {
			m.Now = &n
		} else {
			m.Now = nil
		}
	}
	m.Shades = keep(m.Shades, maxShades, shade)
	m.Notes = keep(m.Notes, maxNotes, func(n game.Note) (game.Note, bool) {
		n.ID, n.Text, n.Hero, n.Player = cleanID(n.ID), Clean(n.Text, TextLen), Clean(n.Hero, 24), m.Name
		return n, n.ID != "" && n.Text != ""
	})
	m.Parcels = keep(m.Parcels, MaxParcels, func(p Parcel) (Parcel, bool) {
		var ok bool
		p.ID, p.To, p.From = cleanID(p.ID), cleanID(p.To), m.Name
		p.Item, ok = game.CleanItem(p.Item)
		return p, ok && p.ID != "" && p.To != ""
	})
	m.Daily = keep(m.Daily, maxDaily, func(r Result) (Result, bool) {
		_, err := time.Parse(time.DateOnly, r.Date)
		r.End = Clean(r.End, 20)
		r.Score, r.Day, r.Level = min(max(r.Score, 0), 99999), min(max(r.Day, 1), 99), min(max(r.Level, 1), game.MaxLevel)
		return r, err == nil
	})
	m.Marks = keep(m.Marks, MaxMarks, adventure.Mark.Clean)
	id := func(s string) (string, bool) { s = cleanID(s); return s, s != "" }
	m.Got, m.Read = keep(m.Got, maxGot, id), keep(m.Read, maxGot, id)
	return m, true
}

// keep: die letzten n Einträge, die fn gelten lässt.
func keep[T any](xs []T, n int, fn func(T) (T, bool)) []T {
	var out []T
	for _, x := range xs[max(0, len(xs)-4*n):] {
		if y, ok := fn(x); ok {
			out = append(out, y)
		}
	}
	return out[max(0, len(out)-n):]
}

// Merge: zwei Stände desselben Mitspielers (Ordner und Flaschenpost, oder
// zwei Rechner). Listen werden vereinigt, der Rest kommt vom neueren.
func Merge(a, b Member) Member {
	if b.At.After(a.At) {
		a, b = b, a
	}
	out := a
	out.Trophies = max(a.Trophies, b.Trophies)
	if b.Sent.After(a.Sent) {
		out.Sent = b.Sent
	}
	out.Shades = union(b.Shades, a.Shades, maxShades, func(s game.Shade) string { return s.ID }, func(s game.Shade) time.Time { return s.At })
	for i := range out.Shades { // die Saga kommt oft erst später dazu
		s := &out.Shades[i]
		for _, x := range append(slices.Clone(a.Shades), b.Shades...) {
			if x.ID == s.ID && s.Saga == "" {
				s.Saga = x.Saga
			}
		}
	}
	out.Notes = union(b.Notes, a.Notes, maxNotes, func(s game.Note) string { return s.ID }, func(s game.Note) time.Time { return s.At })
	out.Parcels = union(b.Parcels, a.Parcels, MaxParcels, func(s Parcel) string { return s.ID }, func(s Parcel) time.Time { return s.At })
	// je Tag zählt der erste Versuch
	out.Daily = union(b.Daily, a.Daily, 2*maxDaily, func(r Result) string { return r.Date + r.At.UTC().String() }, func(r Result) time.Time { return r.At })
	seen := map[string]bool{}
	out.Daily = slices.DeleteFunc(out.Daily, func(r Result) bool { d := seen[r.Date]; seen[r.Date] = true; return d })
	out.Daily = out.Daily[max(0, len(out.Daily)-maxDaily):]
	out.Marks = JoinMarks(b.Marks, a.Marks)
	none := func(string) time.Time { return time.Time{} }
	self := func(s string) string { return s }
	out.Got, out.Read = union(b.Got, a.Got, maxGot, self, none), union(b.Read, a.Read, maxGot, self, none)
	return out
}

func union[T any](a, b []T, n int, id func(T) string, at func(T) time.Time) []T {
	seen := map[string]bool{}
	var out []T
	for _, x := range append(slices.Clone(a), b...) {
		if k := id(x); !seen[k] {
			seen[k] = true
			out = append(out, x)
		}
	}
	slices.SortStableFunc(out, func(x, y T) int { return at(x).Compare(at(y)) })
	return out[max(0, len(out)-n):]
}

// Take: Stand m übernehmen (eigener: vereinigen, fremder: in die Liste).
func (r *Round) Take(m Member) {
	if m.ID == r.Me.ID {
		name := r.Me.Name
		r.Me = Merge(r.Me, m)
		r.Me.Name = name
		return
	}
	for i := range r.Friends {
		if r.Friends[i].ID == m.ID {
			r.Friends[i] = Merge(r.Friends[i], m)
			return
		}
	}
	if len(r.Friends) < MaxMembers {
		r.Friends = append(r.Friends, m)
		slices.SortStableFunc(r.Friends, func(a, b Member) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	}
}

// Tidy: Pakete, die angekommen sind, vergessen.
func (r *Round) Tidy() {
	// Kopie: der Abgleich läuft neben der Oberfläche
	r.Me.Parcels = slices.DeleteFunc(slices.Clone(r.Me.Parcels), func(p Parcel) bool {
		return slices.ContainsFunc(r.Friends, func(f Member) bool { return f.ID == p.To && slices.Contains(f.Got, p.ID) })
	})
}

// Incoming: Pakete für mich, noch nicht geöffnet.
func (r *Round) Incoming() []Parcel {
	var out []Parcel
	for _, f := range r.Friends {
		for _, p := range f.Parcels {
			if p.To == r.Me.ID && !slices.Contains(r.Me.Got, p.ID) {
				out = append(out, p)
			}
		}
	}
	return out
}

// Shades, Notes: Spuren aller anderen, neueste zuerst, ohne schon besuchte.
func (r *Round) Shades() []game.Shade {
	var out []game.Shade
	for _, f := range r.Friends {
		out = append(out, f.Shades...)
	}
	return fresh(out, r.Me.Read, func(s game.Shade) (string, time.Time) { return s.ID, s.At })
}

func (r *Round) Notes() []game.Note {
	var out []game.Note
	for _, f := range r.Friends {
		out = append(out, f.Notes...)
	}
	return fresh(out, r.Me.Read, func(s game.Note) (string, time.Time) { return s.ID, s.At })
}

func fresh[T any](xs []T, read []string, key func(T) (string, time.Time)) []T {
	xs = slices.DeleteFunc(xs, func(x T) bool { id, _ := key(x); return slices.Contains(read, id) })
	slices.SortStableFunc(xs, func(a, b T) int { _, x := key(a); _, y := key(b); return y.Compare(x) })
	return xs
}

// Readers: wie viele Mitspieler die Spur id gefunden haben.
func (r *Round) Readers(id string) int {
	n := 0
	for _, f := range r.Friends {
		if slices.Contains(f.Read, id) {
			n++
		}
	}
	return n
}

// Reports: Tagesläufe der anderen für die Bestenliste.
func (r *Round) Reports() []game.Report {
	var out []game.Report
	for _, f := range r.Friends {
		for _, d := range f.Daily {
			out = append(out, game.Report{Daily: d.Date, Score: d.Score, End: d.End, Day: d.Day, Level: d.Level, Player: f.Name, At: d.At})
		}
	}
	return out
}

// Share: eigene Läufe eintragen.
func (r *Round) Share(halls []game.Report) {
	add := Member{At: r.Me.At}
	for _, h := range halls {
		switch {
		case h.Player != "":
		case h.Daily != "":
			add.Daily = append(add.Daily, Result{Date: h.Daily, Score: h.Score, End: h.End, Day: h.Day, Level: h.Level, At: h.At})
		default:
			add.Shades = append(add.Shades, game.ShadeOf(h))
		}
	}
	id, name, v, now := r.Me.ID, r.Me.Name, r.Me.V, r.Me.Now
	r.Me = Merge(r.Me, add)
	r.Me.ID, r.Me.Name, r.Me.V, r.Me.Now = id, name, v, now
}

// Adopt: Ergebnis eines Abgleichs übernehmen, der neben dem Spiel lief.
// Was seither dazukam, bleibt.
func (r *Round) Adopt(o Round) {
	if o.Me.ID != r.Me.ID || o.Key != r.Key {
		return // Runde inzwischen gewechselt
	}
	r.Take(o.Me)
	for _, f := range o.Friends {
		r.Take(f)
	}
	r.Tidy()
	r.Ran, r.Err = o.Ran, o.Err
}

// Friend: Mitspieler mit Kennung id.
func (r *Round) Friend(id string) (Member, bool) {
	for _, f := range r.Friends {
		if f.ID == id {
			return f, true
		}
	}
	return Member{}, false
}

// Send: Paket auf den Weg bringen.
func (r *Round) Send(it game.Item, to string, now time.Time) {
	r.Me.Parcels = append(r.Me.Parcels, Parcel{ID: randomID(), To: to, From: r.Me.Name, Item: it, At: now})
	r.Me.Sent, r.Me.At = now, now
}

// CanSend: ein Paket je Kalendertag, höchstens MaxParcels unterwegs.
func (r *Round) CanSend(now time.Time) error {
	switch {
	case len(r.Friends) == 0:
		return errors.New(i18n.T("Noch ist niemand außer dir in der Runde."))
	case len(r.Me.Parcels) >= MaxParcels:
		return errors.New(i18n.T("Deine Raben sind alle unterwegs. Erst muss jemand ein Paket öffnen."))
	case !r.Me.Sent.IsZero() && r.Me.Sent.Local().Format(time.DateOnly) == now.Local().Format(time.DateOnly):
		return errors.New(i18n.T("Heute ist schon ein Rabe geflogen. Morgen wieder."))
	}
	return nil
}

// Write: Nachricht auf einen Stein.
func (r *Round) Write(text, hero string, now time.Time) bool {
	text = Clean(text, TextLen)
	if text == "" {
		return false
	}
	r.Me.Notes = append(r.Me.Notes, game.Note{ID: randomID(), Player: r.Me.Name, Hero: hero, Text: text, At: now})
	r.Me.Notes = r.Me.Notes[max(0, len(r.Me.Notes)-maxNotes):]
	r.Me.At = now
	return true
}

// MarkRead: besuchte Spuren merken. true, wenn etwas neu war.
func (r *Round) MarkRead(ids []string, now time.Time) bool {
	neu := false
	for _, id := range ids[max(0, len(ids)-20):] {
		if !slices.Contains(r.Me.Read, id) {
			r.Me.Read = append(r.Me.Read, id)
			neu = true
		}
	}
	if neu {
		r.Me.Read = r.Me.Read[max(0, len(r.Me.Read)-maxGot):]
		r.Me.At = now
	}
	return neu
}

func randomID() string {
	var b [9]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// Marshal: Ablage auf diesem Rechner.
func (r *Round) Marshal() ([]byte, error) { return json.Marshal(r) }

// CleanText: wie Clean, aber Absätze bleiben (eine Leerzeile dazwischen).
func CleanText(s string, n int) string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if p = Clean(p, n); p != "" && n > 0 {
			out = append(out, p)
			n -= len([]rune(p)) + 2
		}
	}
	return strings.Join(out, "\n\n")
}

// Decode: Datei eines Mitspielers lesen, prüfen und beschneiden.
func Decode(data []byte) (Member, bool) {
	var m Member
	if len(data) > MaxFile || json.Unmarshal(data, &m) != nil {
		return m, false
	}
	return sane(m)
}

// Brief: das Neueste von mir, kurz genug für eine Flaschenpost.
func (r *Round) Brief() Member {
	m := r.Me
	last := func(n, l int) int { return max(0, l-n) }
	m.Shades = slices.Clone(m.Shades[last(3, len(m.Shades)):])
	for i := range m.Shades {
		m.Shades[i].Saga = "" // zu lang für den Chat
	}
	m.Notes = m.Notes[last(3, len(m.Notes)):]
	m.Daily = m.Daily[last(7, len(m.Daily)):]
	m.Marks = m.Marks[last(5, len(m.Marks)):]
	m.Got = m.Got[last(20, len(m.Got)):]
	m.Read = m.Read[last(20, len(m.Read)):]
	return m
}

// JoinMarks: je Abenteuer gelten die neueren Sterne und der beste Lauf.
func JoinMarks(old, now []adventure.Mark) []adventure.Mark {
	out := slices.Clone(old)
	for _, m := range now {
		i := slices.IndexFunc(out, func(x adventure.Mark) bool { return x.ID == m.ID })
		if i < 0 {
			out = append(out, m)
			continue
		}
		if m.Best == nil || out[i].Best != nil && out[i].Best.Better(*m.Best) {
			m.Best = out[i].Best
		}
		out[i] = m
	}
	return out[max(0, len(out)-MaxMarks):]
}

// Table: Bestenliste eines Abenteuers, je Mitspieler der beste Lauf, dazu die
// Sterne der anderen (Summe und Zahl).
func (r *Round) Table(id string) (runs []adventure.Run, stars, votes int) {
	for _, f := range r.Friends {
		for _, m := range f.Marks {
			if m.ID != id {
				continue
			}
			if m.Best != nil {
				x := *m.Best
				x.Player = f.Name
				runs = append(runs, x)
			}
			if m.Stars > 0 {
				stars, votes = stars+m.Stars, votes+1
			}
		}
	}
	return runs, stars, votes
}
