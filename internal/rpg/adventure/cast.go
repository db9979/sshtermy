package adventure

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Werkstatt: eigene Figuren und Gegenstände eines Abenteuers. Der Verfasser
// bestimmt Aussehen, Stufe und Art, die Werte rechnet das Spiel aus
// (content/own.go).

// Grenzen der Werkstatt.
const (
	MaxBeasts = 24
	MaxRelics = 16
	MaxLore   = 240
)

// Beast: eine eigene Figur. Ref steht nur in diesem Abenteuer (w1, w2 …).
type Beast struct {
	Ref string `json:"ref"`
	content.Design
}

// Relic: ein eigener Gegenstand (g1, g2 …).
type Relic struct {
	Ref string `json:"ref"`
	content.Relic
	At world.Point `json:"at,omitzero"` // Gruft, deren Herr ihn hütet; leer: überall zu finden
}

// Cast: alles Eigene eines Abenteuers.
type Cast struct {
	Beasts []Beast `json:"beasts,omitempty"`
	Relics []Relic `json:"relics,omitempty"`
	Plans  []Plan  `json:"plans,omitempty"` // gebaute Grüfte (dig.go)
}

// Clone: unabhängige Kopie.
func (c Cast) Clone() Cast {
	c.Beasts, c.Relics, c.Plans = slices.Clone(c.Beasts), slices.Clone(c.Relics), slices.Clone(c.Plans)
	for i := range c.Plans {
		c.Plans[i] = c.Plans[i].Clone()
	}
	for i := range c.Beasts {
		c.Beasts[i].Homes = slices.Clone(c.Beasts[i].Homes)
	}
	for i := range c.Relics {
		c.Relics[i].Effects = slices.Clone(c.Relics[i].Effects)
	}
	return c
}

func validRef(ref string, kind byte) bool {
	if len(ref) < 2 || len(ref) > 5 || ref[0] != kind {
		return false
	}
	n, err := strconv.Atoi(ref[1:])
	return err == nil && n > 0 && strconv.Itoa(n) == ref[1:]
}

// Clean prüft alles Eigene. Falsche Angaben werden zurechtgerückt, eine
// Gestalt, die es nicht gibt, führt zu ErrFile.
func (c *Cast) Clean() error {
	if len(c.Beasts) > MaxBeasts || len(c.Relics) > MaxRelics {
		return ErrFile
	}
	*c = c.Clone()
	seen := map[string]bool{}
	for i := range c.Beasts {
		b := &c.Beasts[i]
		b.Name, b.Lore = Line(b.Name, MaxName), Line(b.Lore, MaxLore)
		if !validRef(b.Ref, 'w') || seen[b.Ref] || b.Name == "" || !b.Tidy() {
			return ErrFile
		}
		seen[b.Ref] = true
	}
	for i := range c.Relics {
		r := &c.Relics[i]
		r.Name, r.Desc = Line(r.Name, MaxName), Line(r.Desc, MaxLore)
		if !validRef(r.Ref, 'g') || seen[r.Ref] || r.Name == "" || !r.Tidy() {
			return ErrFile
		}
		seen[r.Ref] = true
	}
	return c.cleanPlans()
}

// Learn macht alles Eigene im Spiel bekannt.
func (c Cast) Learn() {
	es, us := c.Enemies(), make([]content.Unique, len(c.Relics))
	for i, r := range c.Relics {
		us[i] = r.Unique()
	}
	if len(es)+len(us) > 0 {
		content.Learn(es, us)
	}
}

// Enemies: die fertigen Figuren.
func (c Cast) Enemies() []content.Enemy {
	out := make([]content.Enemy, len(c.Beasts))
	for i, b := range c.Beasts {
		out[i] = b.Enemy()
	}
	return out
}

func (c Cast) beast(ref string) int {
	return slices.IndexFunc(c.Beasts, func(b Beast) bool { return b.Ref == ref })
}

func (c Cast) relic(ref string) int {
	return slices.IndexFunc(c.Relics, func(r Relic) bool { return r.Ref == ref })
}

// Foe: Figur zu einer Angabe der Geschichte, eigene oder aus dem Spiel.
func (c Cast) Foe(ref string) (content.Enemy, bool) {
	if i := c.beast(ref); i >= 0 {
		return c.Beasts[i].Enemy(), true
	}
	return content.Get().Enemy(ref)
}

// Relic: eigener Gegenstand zu einer Angabe der Geschichte.
func (c Cast) Relic(ref string) (Relic, bool) {
	if i := c.relic(ref); i >= 0 {
		return c.Relics[i], true
	}
	return Relic{}, false
}

// Prey und Bosses: wen eine Geschichte jagen lassen oder ans Ende stellen
// kann, Eigenes zuerst.
func (c Cast) Prey() []string {
	var out []string
	for _, b := range c.Beasts {
		if !b.Final && slices.ContainsFunc(b.Homes, outdoors) {
			out = append(out, b.Ref)
		}
	}
	return append(out, ids(Prey())...)
}

func (c Cast) Bosses() []string {
	var out []string
	for _, b := range c.Beasts {
		if b.Final {
			out = append(out, b.Ref)
		}
	}
	return append(out, ids(Bosses())...)
}

func outdoors(b string) bool { return b != "gruft" }

// Cast setzt in eine Geschichte die Kennungen ein, unter denen das Spiel
// alles Eigene kennt.
func (s *Story) Cast(c Cast) *Story {
	if s == nil {
		return nil
	}
	s = s.Clone()
	foe := func(ref *string) {
		if i := c.beast(*ref); i >= 0 {
			*ref = c.Beasts[i].Enemy().ID
		}
	}
	foe(&s.Final.Boss)
	for i := range s.Steps {
		foe(&s.Steps[i].Enemy)
	}
	return s
}

// ---------------------------------------------------------------- Editor

// ShopID: Angabe zu einer eigenen Figur oder einem eigenen Gegenstand.
type ShopID int

const (
	ShopName ShopID = iota
	ShopText
	ShopLike // Gestalt bzw. Grundgegenstand
	ShopTint
	ShopRank // gewöhnlich oder Endgegner
	ShopLevel
	ShopRole
	ShopElement
	ShopCond
	ShopHome
	ShopNight
	ShopEffect
	ShopWhere
)

// ShopField: eine Angabe, Opt ist der Platz (Heimat, Wirkung).
type ShopField struct {
	ID  ShopID
	Opt int
}

// Typed: wird getippt (sonst mit ←→ gewählt).
func (f ShopField) Typed() bool { return f.ID == ShopName || f.ID == ShopText }

// Shop: Stand der Werkstatt.
type Shop struct {
	Row   int
	Field int
	Right bool // Auswahl rechts
}

// ShopRows: Zeilen: Figuren, dann Gegenstände.
func (e *Editor) ShopRows() int { return len(e.A.Beasts) + len(e.A.Relics) }

// ShopRow: was in Zeile i steht (beides nil: nichts).
func (e *Editor) ShopRow(i int) (*Beast, *Relic) {
	n := len(e.A.Beasts)
	switch {
	case i < 0 || i >= e.ShopRows():
		return nil, nil
	case i < n:
		return &e.A.Beasts[i], nil
	}
	return nil, &e.A.Relics[i-n]
}

// ShopFields: Angaben der gewählten Zeile.
func (e *Editor) ShopFields() []ShopField {
	b, r := e.ShopRow(e.Shop.Row)
	switch {
	case r != nil:
		out := []ShopField{{ID: ShopName}, {ID: ShopText}, {ID: ShopLike}, {ID: ShopTint}, {ID: ShopLevel}}
		for i := range content.RelicEffects {
			out = append(out, ShopField{ShopEffect, i})
		}
		return append(out, ShopField{ID: ShopWhere})
	case b == nil:
		return nil
	}
	out := []ShopField{{ID: ShopName}, {ID: ShopText}, {ID: ShopLike}, {ID: ShopTint}, {ID: ShopRank}, {ID: ShopLevel}, {ID: ShopRole}, {ID: ShopElement}, {ID: ShopCond}}
	if !b.Final {
		for i := range content.OwnHomesMax {
			out = append(out, ShopField{ShopHome, i})
		}
		out = append(out, ShopField{ID: ShopNight})
	}
	return out
}

func (e *Editor) clampShop() {
	if e.Shop == nil {
		return
	}
	e.Shop.Row = min(max(e.Shop.Row, 0), max(e.ShopRows()-1, 0))
	e.Shop.Field = min(max(e.Shop.Field, 0), max(len(e.ShopFields())-1, 0))
	if e.ShopRows() == 0 {
		e.Shop.Right = false
	}
}

// ShopPick wählt eine Zeile links bzw. eine Angabe rechts.
func (e *Editor) ShopPick(right bool, i int) {
	if right {
		e.Shop.Right, e.Shop.Field = true, i
	} else {
		e.Shop.Right, e.Shop.Row, e.Shop.Field = false, i, 0
	}
	e.clampShop()
}

func (e *Editor) shopString() *string {
	b, r := e.ShopRow(e.Shop.Row)
	name := e.ShopFields()[e.Shop.Field].ID == ShopName
	switch {
	case b != nil && name:
		return &b.Name
	case b != nil:
		return &b.Lore
	case name:
		return &r.Name
	}
	return &r.Desc
}

func (e *Editor) shopLimit() int {
	if e.Shop != nil && e.ShopFields()[e.Shop.Field].ID == ShopName {
		return MaxName
	}
	return MaxLore
}

func (e *Editor) setShop(text string) {
	if p := e.shopString(); *p != text && (text != "" || e.shopLimit() != MaxName) {
		e.change(func() { *e.shopString() = text })
	}
}

// crypts: Orte mit einem Herrn, dazu die leere Angabe.
func (e *Editor) crypts() []world.Point {
	return append([]world.Point{{}}, e.places(GoalLord.Suits)...)
}

// slot wählt in Platz i einer Liste den nächsten freien Wert (leer: keiner).
func slot(list []string, i int, all []string, d int) []string {
	cur := ""
	if i < len(list) {
		cur = list[i]
	}
	free := []string{""}
	for _, v := range all {
		if v == cur || !slices.Contains(list, v) {
			free = append(free, v)
		}
	}
	v := turn(free, cur, d)
	out := slices.Clone(list)
	switch {
	case i < len(out) && v == "":
		return slices.Delete(out, i, i+1)
	case i < len(out):
		out[i] = v
	case v != "":
		out = append(out, v)
	}
	return out
}

// Likes: Gestalten für eigene Figuren, nach Stufe.
func Likes() []string {
	var list []content.Enemy
	for _, x := range content.Get().Enemies {
		if x.Tale != "blut" {
			list = append(list, x)
		}
	}
	slices.SortStableFunc(list, func(a, b content.Enemy) int { return a.Level - b.Level })
	return ids(list)
}

func relicBases() []string {
	var out []string
	for _, b := range content.RelicBases() {
		out = append(out, b.ID)
	}
	return out
}

// shopTurn: ←→ ändert die gewählte Angabe.
func (e *Editor) shopTurn(d int) {
	fs := e.ShopFields()
	if len(fs) == 0 {
		return
	}
	f := fs[e.Shop.Field]
	if f.Typed() {
		return
	}
	e.change(func() {
		b, r := e.ShopRow(e.Shop.Row)
		if r != nil {
			switch f.ID {
			case ShopLike:
				r.Base = turn(relicBases(), r.Base, d)
			case ShopTint:
				r.Tint = turn(content.Tints, r.Tint, d)
			case ShopLevel:
				r.Level += d
			case ShopEffect:
				keys, _ := content.RelicChoice(r.Base, r.Level)
				r.Effects = slot(r.Effects, f.Opt, keys, d)
			case ShopWhere:
				r.At = turn(e.crypts(), r.At, d)
			}
			r.Tidy()
			return
		}
		switch f.ID {
		case ShopLike:
			b.Like = turn(Likes(), b.Like, d)
		case ShopTint:
			b.Tint = turn(content.Tints, b.Tint, d)
		case ShopRank:
			b.Final = !b.Final
			if !b.Final {
				b.Homes = []string{"wiese"}
			}
			e.dropFoe(b.Ref) // passt nicht mehr zu seinem Platz in der Geschichte
		case ShopLevel:
			b.Level += d
		case ShopRole:
			roles := content.OwnRoles
			if b.Final {
				roles = []string{"", "schuetze"}
			}
			b.Role = turn(roles, b.Role, d)
		case ShopElement:
			b.Element = turn(content.OwnElements, b.Element, d)
		case ShopCond:
			b.Cond = turn(content.OwnConds, b.Cond, d)
		case ShopHome:
			b.Homes = slot(b.Homes, f.Opt, content.OwnHomes, d)
			if !slices.ContainsFunc(b.Homes, outdoors) {
				e.dropPrey(b.Ref)
			}
		case ShopNight:
			b.Night = !b.Night
		}
		b.Tidy()
	})
	e.clampShop()
}

// dropFoe nimmt eine Figur ganz aus Geschichte und Grüften, dropPrey nur aus
// Jagden.
func (e *Editor) dropFoe(ref string) {
	e.dropPrey(ref)
	for i := range e.A.Plans {
		p := &e.A.Plans[i]
		if p.Lord == ref {
			p.Lord = ""
		}
		for _, l := range p.Levels {
			for k := range l.Foes {
				if l.Foes[k].Kind == ref {
					l.Foes[k].Kind, l.Foes[k].N = "", 0
				}
			}
		}
	}
	if s := e.A.Story; s != nil && s.Final.Boss == ref {
		s.Final.Boss = Bosses()[0].ID
	}
}

func (e *Editor) dropPrey(ref string) {
	if s := e.A.Story; s != nil {
		for i := range s.Steps {
			if s.Steps[i].Enemy == ref {
				s.Steps[i].Enemy = Prey()[0].ID
			}
		}
	}
}

func (e *Editor) dropGift(ref string) {
	if s := e.A.Story; s != nil {
		for i := range s.Steps {
			if s.Steps[i].Gift == ref {
				s.Steps[i].Gift = ""
			}
		}
	}
}

// freeRef: nächste freie Nummer.
func freeRef(kind string, used func(string) int) string {
	for n := 1; ; n++ {
		if ref := kind + strconv.Itoa(n); used(ref) < 0 {
			return ref
		}
	}
}

func (e *Editor) addBeast(b Beast) {
	if len(e.A.Beasts) >= MaxBeasts {
		return
	}
	b.Ref = freeRef("w", e.A.beast)
	e.change(func() { e.A.Beasts = append(e.A.Beasts, b) })
	e.Shop.Row, e.Shop.Field, e.Shop.Right = len(e.A.Beasts)-1, 0, true
}

func (e *Editor) addRelic(r Relic) {
	if len(e.A.Relics) >= MaxRelics {
		return
	}
	r.Ref = freeRef("g", e.A.relic)
	e.change(func() { e.A.Relics = append(e.A.Relics, r) })
	e.Shop.Row, e.Shop.Field, e.Shop.Right = e.ShopRows()-1, 0, true
}

func (e *Editor) shopKey(key string) bool {
	sh := e.Shop
	b, r := e.ShopRow(sh.Row)
	switch key {
	case "esc", "w":
		if sh.Right && key == "esc" {
			sh.Right = false
			return true
		}
		e.Shop = nil
	case "tab", "shift+tab":
		sh.Right = !sh.Right
		e.clampShop()
	case "up", "k", "down", "j":
		d := 1
		if key == "up" || key == "k" {
			d = -1
		}
		if sh.Right {
			sh.Field += d
		} else {
			sh.Row, sh.Field = sh.Row+d, 0
		}
		e.clampShop()
	case "left", "h", "right", "l":
		d := 1
		if key == "left" || key == "h" {
			d = -1
		}
		if !sh.Right {
			sh.Right = d > 0
			e.clampShop()
			return true
		}
		e.shopTurn(d)
	case "enter", "space":
		switch {
		case b == nil && r == nil:
		case !sh.Right:
			sh.Right = true
		case e.ShopFields()[sh.Field].Typed():
			e.open(FieldShop, *e.shopString())
		default:
			e.shopTurn(1)
		}
	case "n":
		e.addBeast(Beast{Design: content.Design{Name: e.Words.Beast, Like: "wolf", Tint: "rot", Level: 3, Role: "rudel", Homes: []string{"wald", "heide"}}})
	case "g":
		nr := Relic{Relic: content.Relic{Name: e.Words.Relic, Base: "langschwert", Tint: "blau", Level: 4, Effects: []string{"dmg", "str"}}}
		nr.Tidy()
		e.addRelic(nr)
	case "c":
		one := e.A.Cast.Clone()
		switch {
		case b != nil:
			e.addBeast(one.Beasts[sh.Row])
		case r != nil:
			e.addRelic(one.Relics[sh.Row-len(one.Beasts)])
		}
	case "x":
		switch {
		case b != nil:
			e.change(func() {
				e.dropFoe(b.Ref)
				e.A.Beasts = slices.Delete(e.A.Beasts, sh.Row, sh.Row+1)
			})
		case r != nil:
			i := sh.Row - len(e.A.Beasts)
			e.change(func() {
				e.dropGift(r.Ref)
				e.A.Relics = slices.Delete(e.A.Relics, i, i+1)
			})
		}
		sh.Right = false
		e.clampShop()
	case "z", "ctrl+z", "y", "ctrl+y":
		e.Shop = nil
		e.Key(key)
		e.Shop = sh
		e.clampShop()
	default:
		return false
	}
	return true
}

// checkCast: Mängel in der Werkstatt.
func checkCast(w *world.World, c Cast) []Finding {
	var out []Finding
	for i, b := range c.Beasts {
		if !b.Final && len(b.Homes) == 0 && !c.housed(b.Ref) {
			out = append(out, Finding{Kind: Homeless, Place: -1, Own: i + 1})
		}
	}
	for i, r := range c.Relics {
		own := len(c.Beasts) + i + 1
		if len(r.Effects) == 0 {
			out = append(out, Finding{Kind: Plain, Place: -1, Own: own})
		}
		if at := w.PlaceAt(r.At.X, r.At.Y); r.At != (world.Point{}) && (at < 0 || !GoalLord.Suits(w.Places[at].Kind)) {
			out = append(out, Finding{Kind: NoHoard, Place: -1, Own: own})
		}
	}
	return append(out, checkPlans(w, c)...)
}
