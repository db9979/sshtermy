package game

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Beute (Meilenstein 6): Gegenstände mit Seltenheit, Affixen, Haltbarkeit,
// Einzigartige und Sets; Ausrüstung am Helden, Gepäck mit Gewicht,
// Händler in den Siedlungen. Ab „episch“ sind Gegenstände unbekannt, bis
// man sie erkennt (Rolle, Händler oder einen Sieg lang tragen).

// Ausrüstungsplätze des Helden.
const (
	EqWeapon = iota
	EqOffhand
	EqHead
	EqBody
	EqHands
	EqFeet
	EqNeck
	EqRing1
	EqRing2
	NumEquip
)

// EquipSlot: Platz im Inhalt zu einem Ausrüstungsplatz.
var EquipSlot = [NumEquip]string{content.SlotWeapon, content.SlotOffhand, content.SlotHead, content.SlotBody,
	content.SlotHands, content.SlotFeet, content.SlotNeck, content.SlotRing, content.SlotRing}

// Grenzen des Gepäcks.
const (
	MaxInv   = 30 // Plätze (ein Stapel Tränke zählt als einer)
	maxStack = 20
)

// Aff: gewürfeltes Affix.
type Aff struct {
	ID string `json:"id"`
	V  int    `json:"v"`
}

// Item: Gegenstand im Spielstand (nur Kennungen und Zahlen).
type Item struct {
	Base    string   `json:"b"`
	Rar     int      `json:"r,omitempty"`
	Lvl     int      `json:"l,omitempty"`
	Aff     []Aff    `json:"a,omitempty"`
	Uniq    string   `json:"u,omitempty"` // einzigartig oder Set-Teil
	Dur     int      `json:"d,omitempty"`
	MaxDur  int      `json:"md,omitempty"`
	Unknown bool     `json:"x,omitempty"`  // noch nicht erkannt
	N       int      `json:"n,omitempty"`  // Stapel (Verbrauchsgüter)
	Spell   string   `json:"s,omitempty"`  // Zauberrolle, Zauberbuch
	Sock    int      `json:"k,omitempty"`  // Sockel (Handwerk)
	Gems    []string `json:"gm,omitempty"` // eingesetzte Steine ("rubin_2")
	Imp     bool     `json:"im,omitempty"` // eine Kraft wurde eingeprägt
	Need    int      `json:"nd,omitempty"` // Erbstück: tragbar ab dieser Stufe
}

// BaseOf: Grundgegenstand.
func (it Item) BaseOf() content.ItemBase {
	b, _ := content.Get().Base(it.Base)
	return b
}

// Broken: Haltbarkeit aufgebraucht, wirkt nicht mehr.
func (it Item) Broken() bool { return it.MaxDur > 0 && it.Dur <= 0 }

// Count: Anzahl im Stapel (mindestens 1).
func (it Item) Count() int { return max(1, it.N) }

// valid: alle Kennungen bekannt, Werte in Grenzen.
func (it *Item) valid() bool {
	c := content.Get()
	b, ok := c.Base(it.Base)
	if !ok || it.Rar < 0 || it.Rar >= content.NumRarities {
		return false
	}
	if it.Uniq != "" {
		if u, ok := c.Unique(it.Uniq); !ok || u.Base != it.Base {
			return false
		}
	}
	for _, a := range it.Aff {
		if _, ok := c.Affix(a.ID); !ok {
			return false
		}
	}
	if u := b.Use; u != nil && (u.Kind == "spell" || u.Kind == "learn") {
		if _, ok := c.Spell(it.Spell); !ok {
			return false
		}
	} else {
		it.Spell = ""
	}
	it.Sock = min(max(it.Sock, 0), MaxSockets(b))
	gems := it.Gems[:0:0]
	for _, gm := range it.Gems {
		if _, _, ok := c.GemOf(gm); ok && len(gems) < it.Sock {
			gems = append(gems, gm)
		}
	}
	it.Gems = gems
	it.Lvl = min(max(it.Lvl, 1), MaxLevel)
	it.Need = min(max(it.Need, 0), MaxLevel)
	it.MaxDur = max(it.MaxDur, 0)
	it.Dur = min(max(it.Dur, 0), it.MaxDur)
	if b.IsUse() {
		it.N = min(max(it.N, 1), maxStack)
	} else {
		it.N = 0
	}
	return true
}

// Effect: Wirkung k dieses Gegenstands. Zerbrochenes wirkt nicht;
// Unbekanntes nur mit dem Grundgegenstand (Rüstung eines Schilds …).
func (it Item) Effect(k string) int {
	if it.Broken() {
		return 0
	}
	c := content.Get()
	b := it.BaseOf()
	v := b.Effects[k]
	if it.Unknown {
		return v + it.gemEffect(k) + it.wordEffect(k)
	}
	for _, a := range it.Aff {
		if x, ok := c.Affix(a.ID); ok && x.Key == k {
			v += a.V
		}
	}
	if u, ok := c.Unique(it.Uniq); ok {
		if u.Mythic {
			v += grown(k, u.Effects[k], it.Lvl, u.Level)
		} else {
			v += u.Effects[k]
		}
	}
	return v + it.gemEffect(k) + it.wordEffect(k)
}

// EffectKeys: alle Wirkungen (für Anzeige und Vergleich), unbekannte Affixe
// nur, wenn known.
func (it Item) EffectKeys(known bool) []string {
	c := content.Get()
	var keys []string
	add := func(k string) {
		if !contains(keys, k) {
			keys = append(keys, k)
		}
	}
	b := it.BaseOf()
	for _, k := range sortedKeys(b.Effects) {
		add(k)
	}
	if it.Unknown && !known {
		return keys
	}
	for _, a := range it.Aff {
		if x, ok := c.Affix(a.ID); ok {
			add(x.Key)
		}
	}
	if u, ok := c.Unique(it.Uniq); ok {
		for _, k := range sortedKeys(u.Effects) {
			add(k)
		}
	}
	for _, gm := range it.Gems {
		if k, _ := GemEffect(gm, b.Slot); k != "" {
			add(k)
		}
	}
	if w, _, ok := it.Word(); ok {
		for _, k := range wordKeys(w) {
			add(k)
		}
	}
	return keys
}

// Value: Grundwert in Salz (Händler rechnen davon ab).
func (it Item) Value() int {
	b := it.BaseOf()
	v := b.Value * (100 + 40*it.Rar) / 100 * (9 + it.Lvl) / 10
	return max(1, v) * it.Count()
}

// Weight: Gewicht in 100 g.
func (it Item) Weight() int { return it.BaseOf().Weight * it.Count() }

// SetID: Set dieses Gegenstands ("" = keins).
func (it Item) SetID() string {
	if u, ok := content.Get().Unique(it.Uniq); ok {
		return u.Set
	}
	return ""
}

// Key: Gegenstand als Text fürs Protokoll (Namen entstehen in der Ansicht).
func (it Item) Key() string {
	b, _ := json.Marshal(it)
	return string(b)
}

// ItemOfKey: Gegenstück zu Key.
func ItemOfKey(s string) (Item, bool) {
	var it Item
	if json.Unmarshal([]byte(s), &it) != nil || !it.valid() {
		return Item{}, false
	}
	return it, true
}

// ---------------------------------------------------------------- Held

// gearEffect: Wirkung aus Ausrüstung und Set-Boni.
func (h *Hero) gearEffect(k string) int {
	t := 0
	var sets map[string]int
	for _, it := range h.Equip {
		if it == nil {
			continue
		}
		t += it.Effect(k)
		if s := it.SetID(); s != "" && !it.Unknown && !it.Broken() {
			if sets == nil {
				sets = map[string]int{}
			}
			sets[s]++
		}
	}
	for id, n := range sets {
		if s, ok := content.Get().ItemSet(id); ok {
			for need, eff := range s.Bonus {
				if x, err := strconv.Atoi(need); err == nil && n >= x {
					t += eff[k]
				}
			}
		}
	}
	return t
}

// SetCount: getragene, erkannte Teile eines Sets.
func (h *Hero) SetCount(id string) int {
	n := 0
	for _, it := range h.Equip {
		if it != nil && it.SetID() == id && !it.Unknown && !it.Broken() {
			n++
		}
	}
	return n
}

// Weapon: angelegte, heile Waffe.
func (h *Hero) Weapon() (content.ItemBase, bool) {
	it := h.Equip[EqWeapon]
	if it == nil || it.Broken() {
		return content.ItemBase{}, false
	}
	return it.BaseOf(), true
}

// MeleeDice: Nahkampfschaden (Anzahl, Würfel, Attribut).
func (h *Hero) MeleeDice() (n, die int, attr string) {
	if b, ok := h.Weapon(); ok && (b.Kind == "melee" || b.Kind == "staff") {
		return b.N, b.Die, h.weaponAttr(b.Attr)
	}
	a := h.class().Attack.Melee
	return 1, a.Die, a.Attr
}

func (h *Hero) weaponAttr(a string) string {
	if a == "finesse" {
		if h.Attr(1) > h.Attr(0) {
			return "dex"
		}
		return "str"
	}
	return a
}

// RangedAttack: Fernangriff mit f. Zauberklassen zaubern immer; sonst
// ersetzt ein Bogen (oder eine Schleuder) den Wurf der Klasse.
type RangedAttack struct {
	content.Ranged
	N int
}

// Ranged: aktueller Fernangriff.
func (h *Hero) Ranged() RangedAttack {
	r := h.class().Attack.Ranged
	if b, ok := h.Weapon(); ok && b.Kind == "bow" && r.Kind != "spell" {
		return RangedAttack{Ranged: content.Ranged{Kind: "bow", Die: b.Die, Attr: h.weaponAttr(b.Attr), Range: b.Range}, N: b.N}
	}
	return RangedAttack{Ranged: r, N: 1}
}

// AvgMelee und AvgRanged: Durchschnittsschaden je Treffer (Anzeige, Vergleich).
func (h *Hero) AvgMelee() float64 {
	n, die, attr := h.MeleeDice()
	return float64(n*(die+1))/2 + float64(h.mod(attr)+h.Effect("dmg"))
}

func (h *Hero) AvgRanged() float64 {
	r := h.Ranged()
	extra := h.Effect("dmg")
	if r.Kind == "spell" {
		extra = h.Effect("spell_dmg")
	}
	return float64(r.N*(r.Die+1))/2 + float64(h.mod(r.Attr)+extra)
}

// Carry: Traglast in 100 g; Load: getragenes Gewicht (Gepäck und Ausrüstung).
func (h *Hero) Carry() int { return 150 + 20*h.Attr(0) + Beasts[h.Mount].Carry }

func (h *Hero) Load() int {
	t := 0
	for _, it := range h.Inv {
		t += it.Weight()
	}
	for _, it := range h.Equip {
		if it != nil {
			t += it.Weight()
		}
	}
	return t
}

// Overloaded: mehr als die Traglast: Schritte dauern doppelt so lang.
func (h *Hero) Overloaded() bool { return h.Load() > h.Carry() }

// canTake: passt der Gegenstand noch ins Gepäck (Platz und höchstens
// anderthalbfache Traglast)?
func (h *Hero) canTake(it Item) bool {
	if h.Load()+it.Weight() > h.Carry()*3/2 {
		return false
	}
	if it.BaseOf().IsUse() {
		for _, x := range h.Inv {
			if x.Base == it.Base && x.Spell == it.Spell && x.Count()+it.Count() <= maxStack {
				return true
			}
		}
	}
	return len(h.Inv) < MaxInv
}

// addItem: ins Gepäck (Tränke stapeln sich).
func (h *Hero) addItem(it Item) bool {
	if !h.canTake(it) {
		return false
	}
	if it.BaseOf().IsUse() {
		for i := range h.Inv {
			if h.Inv[i].Base == it.Base && h.Inv[i].Spell == it.Spell && h.Inv[i].Count()+it.Count() <= maxStack {
				h.Inv[i].N = h.Inv[i].Count() + it.Count()
				return true
			}
		}
		it.N = it.Count()
	}
	h.Inv = append(h.Inv, it)
	return true
}

// takeOne: einen aus dem Stapel bzw. den Gegenstand aus dem Gepäck nehmen.
func (h *Hero) takeOne(i int) Item {
	it := h.Inv[i]
	if it.Count() > 1 {
		h.Inv[i].N--
		it.N = 1
		return it
	}
	h.Inv = append(h.Inv[:i:i], h.Inv[i+1:]...)
	return it
}

// newItem: Gegenstand mit voller Haltbarkeit.
func newItem(base string, rar, lvl int) Item {
	b, _ := content.Get().Base(base)
	it := Item{Base: base, Rar: rar, Lvl: max(1, lvl)}
	if b.Dur > 0 {
		it.MaxDur = b.Dur + 5*rar
		it.Dur = it.MaxDur
	}
	if b.IsUse() {
		it.N = 1
	}
	return it
}

// giveKit: Startausrüstung der Klasse (auch für Helden aus älteren Ständen).
func (h *Hero) giveKit() {
	if h.Kit {
		return
	}
	h.Kit = true
	for _, id := range h.class().Kit {
		it := newItem(id, content.RarCommon, 1)
		if s := h.freeSlot(it); s >= 0 && !it.BaseOf().IsUse() {
			h.Equip[s] = &it
			continue
		}
		h.addItem(it)
	}
	h.HP, h.MP, h.SP = min(h.HP, h.MaxHP()), min(h.MP, h.MaxMP()), min(h.SP, h.MaxSP())
}

// freeSlot: freier Platz für diesen Gegenstand (−1: keiner frei oder
// nicht anlegbar).
func (h *Hero) freeSlot(it Item) int {
	for s, name := range EquipSlot {
		if name == it.BaseOf().Slot && h.Equip[s] == nil {
			if s == EqOffhand && h.twoHanded() {
				continue
			}
			return s
		}
	}
	return -1
}

// TwoHanded: die Waffe braucht beide Hände.
func (h *Hero) TwoHanded() bool { return h.twoHanded() }

func (h *Hero) twoHanded() bool {
	w := h.Equip[EqWeapon]
	return w != nil && w.BaseOf().Two
}

// slotFor: Platz, an den ein Gegenstand beim Anlegen kommt.
func (h *Hero) slotFor(it Item) int {
	slot := it.BaseOf().Slot
	if slot == content.SlotRing {
		if h.Equip[EqRing1] != nil && h.Equip[EqRing2] == nil {
			return EqRing2
		}
		return EqRing1
	}
	for s, name := range EquipSlot {
		if name == slot {
			return s
		}
	}
	return -1
}

// SlotFor: Platz, auf den it käme (-1: nichts zum Anlegen).
func (h *Hero) SlotFor(it Item) int { return h.slotFor(it) }

// sanitizeGear: nach dem Laden (unbekannte Kennungen fallen weg, alles am
// richtigen Platz, Gepäck begrenzt).
func (h *Hero) sanitizeGear() {
	for s := range h.Equip {
		it := h.Equip[s]
		if it == nil {
			continue
		}
		if !it.valid() || it.BaseOf().Slot != EquipSlot[s] {
			h.Equip[s] = nil
		}
	}
	if h.twoHanded() && h.Equip[EqOffhand] != nil {
		h.Inv = append(h.Inv, *h.Equip[EqOffhand])
		h.Equip[EqOffhand] = nil
	}
	kept := h.Inv[:0:0]
	for _, it := range h.Inv {
		if it.valid() && len(kept) < MaxInv {
			kept = append(kept, it)
		}
	}
	h.Inv = kept
}

// ---------------------------------------------------------------- Würfeln

// rarWeight: Häufigkeit der Seltenheit i auf der Stufe lvl. Starke Gegner
// lassen Besseres fallen: aus gut der Hälfte Gewöhnlichem wird ein Drittel.
func rarWeight(i, w, lvl int) int {
	lvl = min(lvl, 14)
	switch i {
	case content.RarCommon:
		return w - 18*lvl
	case content.RarRare:
		return w + 8*lvl
	case content.RarEpic:
		return w + 5*lvl
	case content.RarLegendary, content.RarUnique, content.RarSet:
		return w + 2*lvl
	}
	return w
}

// rollItem: Gegenstand der Stufe lvl, mindestens Seltenheit minRar.
// Höchstens maxRar (Händler verkaufen nichts Unbekanntes).
func rollItem(r *rand.PCG, lvl, minRar, maxRar int) Item {
	c := content.Get()
	lvl = min(max(lvl, 1), MaxLevel)
	total := 0
	for i, x := range c.Items.Rarities {
		if i >= minRar && i <= maxRar && x.MinLvl <= lvl {
			total += rarWeight(i, x.Weight, lvl)
		}
	}
	rar := minRar
	if total > 0 {
		n := pick(r, total)
		for i, x := range c.Items.Rarities {
			if i >= minRar && i <= maxRar && x.MinLvl <= lvl {
				if n < rarWeight(i, x.Weight, lvl) {
					rar = i
					break
				}
				n -= rarWeight(i, x.Weight, lvl)
			}
		}
	}
	if rar == content.RarUnique || rar == content.RarSet {
		var us []content.Unique
		for _, u := range c.Items.Uniques {
			if !u.Mythic && u.Level <= lvl+2 && (u.Set != "") == (rar == content.RarSet) {
				us = append(us, u)
			}
		}
		if len(us) > 0 {
			u := us[pick(r, len(us))]
			it := newItem(u.Base, rar, max(lvl, u.Level))
			it.Uniq, it.Unknown = u.ID, true
			return it
		}
		rar = content.RarRare
	}
	var bases []content.ItemBase
	for _, b := range c.Items.Bases {
		if !b.IsUse() && b.Level <= lvl+1 {
			bases = append(bases, b)
		}
	}
	b := bases[pick(r, len(bases))]
	it := newItem(b.ID, rar, lvl)
	for range c.Rarity(rar).Affixes {
		if !it.addAffix(r) {
			break
		}
	}
	it.Unknown = rar >= content.RarEpic
	it.Sock = rollSockets(it)
	return it
}

// addAffix: ein weiteres Affix aus einer noch freien Gruppe (false: keins passt).
func (it *Item) addAffix(r *rand.PCG) bool {
	c := content.Get()
	b := it.BaseOf()
	used := map[string]bool{}
	for _, a := range it.Aff {
		if x, ok := c.Affix(a.ID); ok {
			used[x.Group] = true
		}
	}
	var cand []content.Affix
	for _, a := range c.Items.Affixes {
		if !used[a.Group] && a.Fits(b.Slot) && a.TierFor(it.Lvl) >= 0 {
			cand = append(cand, a)
		}
	}
	if len(cand) == 0 {
		return false
	}
	a := cand[pick(r, len(cand))]
	t := a.Tiers[a.TierFor(it.Lvl)]
	it.Aff = append(it.Aff, Aff{ID: a.ID, V: t[1] + pick(r, t[2]-t[1]+1)})
	return true
}

// rollUse: Verbrauchsgut der Stufe lvl.
func rollUse(r *rand.PCG, lvl int) Item {
	var bs []content.ItemBase
	if pick(r, 8) == 0 {
		return scrollItem(r, lvl+1, false, "")
	}
	for _, b := range content.Get().Items.Bases {
		if b.IsUse() && b.Level <= lvl && b.Use.Kind != "spell" && b.Use.Kind != "learn" && b.ID != "verband" {
			bs = append(bs, b)
		}
	}
	// Heiltränke sind häufiger
	if pick(r, 2) == 0 {
		for _, b := range bs {
			if b.Use.Kind == "heal" && b.Level <= lvl {
				return newItem(b.ID, 0, lvl)
			}
		}
	}
	return newItem(bs[pick(r, len(bs))].ID, 0, lvl)
}

// dropFrom: Beute eines besiegten Gegners (landet im Kampf, kommt beim Sieg ins Gepäck).
func (g *Game) dropFrom(e content.Enemy) {
	b := g.S.Battle
	chance, floor := 22+3*e.Level, content.RarCommon
	if g.S.Hero.Blessed("gluecksfund") {
		chance, floor = chance+15, content.RarUncommon
	}
	if g.S.Hard >= HardHard { // mehr Gefahr, mehr Beute
		chance += 12 + 2*g.Grade()
		if e.Level%2 == 0 {
			floor = max(floor, content.RarUncommon)
		}
	}
	if !g.InCrypt() && !e.Boss {
		z := g.HeroZone()
		chance += ZoneLoot[z]
		if z == ZoneDead {
			floor = max(floor, content.RarUncommon)
		}
	}
	if pick(g.rng, 100) < chance {
		b.Loot = append(b.Loot, g.ownLoot(rollItem(g.rng, e.Level, floor, content.RarSet)))
	}
	if it, ok := g.mythic(mythFoe, uint64(g.S.Hero.Stats.Kills)); ok {
		b.Loot = append(b.Loot, it)
	}
	if pick(g.rng, 100) < 15 {
		b.Loot = append(b.Loot, rollUse(g.rng, e.Level))
	}
}

// gain: Beute ins Gepäck, sonst bleibt sie liegen.
func (g *Game) gain(it Item) {
	if it.Mythic() {
		g.log(EvMythic, it.Key(), "")
	}
	if g.looting != nil { // nach dem Kampf nimmt man selbst auf
		g.looting.Loot = append(g.looting.Loot, it)
		return
	}
	if g.S.Hero.addItem(it) {
		g.log(EvLoot, it.Key(), "")
		return
	}
	g.log(EvLootLost, it.Key(), "")
}

// chest: Truhe in Ruine oder Turm beim ersten Besuch.
func (g *Game) chest(pl world.Place) {
	if pl.Kind != world.Ruin && pl.Kind != world.Tower {
		return
	}
	g.log(EvChest, pl.Name, "")
	lvl := g.S.Hero.Level
	if pl.Kind == world.Tower {
		lvl++
	}
	g.gain(g.ownLoot(rollItem(g.rng, lvl, content.RarUncommon, content.RarSet)))
	if pick(g.rng, 2) == 0 {
		g.gain(rollUse(g.rng, lvl))
	}
	g.gainMythic(mythChest)
}

// gainMythic: vielleicht ein mythisches Stück aus einer Quelle mit Gewicht w.
func (g *Game) gainMythic(w int) {
	if it, ok := g.mythic(w, uint64(w)); ok {
		g.gain(it)
	}
}

// identifyWorn: getragene unbekannte Gegenstände erkennt man nach einem Sieg.
func (g *Game) identifyWorn() {
	for _, it := range g.S.Hero.Equip {
		if it != nil && it.Unknown {
			it.Unknown = false
			g.log(EvIdent, it.Key(), "")
		}
	}
}

// wear: Haltbarkeit eines angelegten Gegenstands sinkt (Chance 1 zu n).
func (g *Game) wear(slot, n int) {
	it := g.S.Hero.Equip[slot]
	if it == nil || it.MaxDur == 0 || it.Dur <= 0 || pick(g.rng, n) != 0 {
		return
	}
	if d := g.S.Hero.Effect("durability"); d > 0 && pick(g.rng, 100+d) >= 100 {
		return // gehärtet
	}
	it.Dur--
	if it.Dur == 0 {
		g.log(EvBroken, it.Key(), "")
	}
}

// wearArmor: ein Treffer am Helden nutzt ein zufälliges Rüstungsteil ab.
func (g *Game) wearArmor() {
	var worn []int
	for _, s := range []int{EqOffhand, EqHead, EqBody, EqHands, EqFeet} {
		if it := g.S.Hero.Equip[s]; it != nil && it.MaxDur > 0 && it.Dur > 0 {
			worn = append(worn, s)
		}
	}
	if len(worn) > 0 {
		g.wear(worn[pick(g.rng, len(worn))], 3)
	}
}

// ---------------------------------------------------------------- Inventar

// Filter im Inventar.
const (
	FilterAll = iota
	FilterWeapons
	FilterArmor
	FilterJewels
	FilterUse
	NumFilters
)

func filterOf(slot string) int {
	switch slot {
	case content.SlotWeapon, content.SlotOffhand:
		return FilterWeapons
	case content.SlotNeck, content.SlotRing:
		return FilterJewels
	case content.SlotUse:
		return FilterUse
	}
	return FilterArmor
}

// InvRow: Zeile im Inventar: Ausrüstungsplatz (Slot ≥ 0) oder Gepäck (Idx).
type InvRow struct {
	Slot int
	Idx  int
}

// InvRows: Zeilen im Inventar unter dem Filter. „Alle“ zeigt zuerst die
// Ausrüstung (auch leere Plätze), dann das Gepäck.
func (g *Game) InvRows() []InvRow {
	h := &g.S.Hero
	f := g.S.UI.Filter
	var rows []InvRow
	if f == FilterAll {
		for s := range NumEquip {
			rows = append(rows, InvRow{Slot: s, Idx: -1})
		}
	}
	for i, it := range h.Inv {
		if f == FilterAll || filterOf(it.BaseOf().Slot) == f {
			rows = append(rows, InvRow{Slot: -1, Idx: i})
		}
	}
	if g.S.Battle != nil {
		// im Kampf nur Verbrauchsgüter
		var use []InvRow
		for _, r := range rows {
			if r.Idx >= 0 && h.Inv[r.Idx].BaseOf().IsUse() {
				use = append(use, r)
			}
		}
		rows = use
	}
	return rows
}

// SelItem: Gegenstand unter der Auswahl (nil: leerer Platz).
func (g *Game) SelItem() (*Item, InvRow) {
	rows := g.InvRows()
	if len(rows) == 0 {
		return nil, InvRow{Slot: -1, Idx: -1}
	}
	r := rows[min(max(g.S.UI.Sel, 0), len(rows)-1)]
	if r.Slot >= 0 {
		return g.S.Hero.Equip[r.Slot], r
	}
	return &g.S.Hero.Inv[r.Idx], r
}

// invKey: Tasten im Inventar.
func (g *Game) invKey(k string) bool {
	ui := &g.S.UI
	confirm := ui.Confirm
	ui.Confirm = ""
	rows := g.InvRows()
	switch k {
	case "esc", "i", "q":
		ui.Screen, ui.Sel = "", 0
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, len(rows)-1), ui.Sel+1)
		return true
	case "tab", "shift+tab":
		if g.S.Battle != nil {
			return confirm != ""
		}
		d := 1
		if k == "shift+tab" {
			d = NumFilters - 1
		}
		ui.Filter, ui.Sel = (ui.Filter+d)%NumFilters, 0
		return true
	case "enter", "e", "space":
		it, r := g.SelItem()
		if it == nil {
			return confirm != ""
		}
		if r.Slot >= 0 {
			return g.Unequip(r.Slot) || confirm != ""
		}
		if it.BaseOf().IsUse() {
			return g.Use(r.Idx) || confirm != ""
		}
		return g.Equip(r.Idx) || confirm != ""
	case "x":
		it, r := g.SelItem()
		if it == nil || r.Idx < 0 || g.S.Battle != nil {
			return confirm != ""
		}
		if confirm != "salvage" {
			ui.Confirm = "salvage"
			return true
		}
		return g.Salvage(r.Idx)
	case "d":
		it, r := g.SelItem()
		if it == nil || r.Idx < 0 || g.S.Battle != nil {
			return confirm != ""
		}
		if confirm != "drop" {
			ui.Confirm = "drop"
			return true
		}
		x := g.S.Hero.takeOne(r.Idx)
		g.log(EvDrop, x.Key(), "")
		ui.Sel = min(ui.Sel, max(0, len(g.InvRows())-1))
		return true
	}
	return confirm != ""
}

// Equip: Gegenstand i aus dem Gepäck anlegen; was dort war, kommt ins Gepäck.
func (g *Game) Equip(i int) bool {
	h := &g.S.Hero
	if g.S.Battle != nil || i < 0 || i >= len(h.Inv) {
		return false
	}
	it := h.Inv[i]
	s := h.slotFor(it)
	if s < 0 {
		return false
	}
	if h.Locked(it) {
		return g.lockedNote(it)
	}
	both := s == EqWeapon && it.BaseOf().Two && h.Equip[EqWeapon] != nil && h.Equip[EqOffhand] != nil
	if both && len(h.Inv) >= MaxInv {
		g.log(EvInvFull, "", "") // Waffe und Nebenhand müssten beide zurück
		return true
	}
	h.Inv = append(h.Inv[:i:i], h.Inv[i+1:]...)
	var back []Item
	if old := h.Equip[s]; old != nil {
		back = append(back, *old)
	}
	if s == EqWeapon && it.BaseOf().Two && h.Equip[EqOffhand] != nil {
		back = append(back, *h.Equip[EqOffhand])
		h.Equip[EqOffhand] = nil
	}
	if s == EqOffhand && h.twoHanded() {
		back = append(back, *h.Equip[EqWeapon])
		h.Equip[EqWeapon] = nil
	}
	hp, mp, sp := h.MaxHP(), h.MaxMP(), h.MaxSP()
	x := it
	h.Equip[s] = &x
	h.Inv = append(h.Inv, back...)
	g.afterGear(hp, mp, sp)
	g.log(EvEquip, it.Key(), "")
	return true
}

// Unequip: ablegen ins Gepäck (wenn Platz ist).
func (g *Game) Unequip(s int) bool {
	h := &g.S.Hero
	if g.S.Battle != nil || s < 0 || s >= NumEquip || h.Equip[s] == nil {
		return false
	}
	if len(h.Inv) >= MaxInv {
		g.log(EvInvFull, "", "")
		return true
	}
	hp, mp, sp := h.MaxHP(), h.MaxMP(), h.MaxSP()
	it := *h.Equip[s]
	h.Equip[s] = nil
	h.Inv = append(h.Inv, it)
	g.afterGear(hp, mp, sp)
	g.log(EvUnequip, it.Key(), "")
	return true
}

// afterGear: Höchstwerte geändert: Zuwachs sofort, nie über den Höchstwert.
func (g *Game) afterGear(hp, mp, sp int) {
	h := &g.S.Hero
	h.HP = min(max(1, h.HP+max(0, h.MaxHP()-hp)), h.MaxHP())
	h.MP = min(h.MP+max(0, h.MaxMP()-mp), h.MaxMP())
	h.SP = min(h.SP+max(0, h.MaxSP()-sp), h.MaxSP())
}

// Use: Verbrauchsgut i benutzen. Im Kampf kostet das den Zug.
func (g *Game) Use(i int) bool {
	h := &g.S.Hero
	if i < 0 || i >= len(h.Inv) {
		return false
	}
	b := h.Inv[i].BaseOf()
	u := b.Use
	if u == nil {
		return false
	}
	roll := func() int {
		t := u.Bonus
		for range max(1, u.N) {
			if u.Die > 0 {
				t += dice.D(g.rng, u.Die)
			}
		}
		return t
	}
	switch u.Kind {
	case "heal":
		if h.HP >= h.MaxHP() {
			g.log(EvUseNo, b.ID, "full")
			return true
		}
		n := roll()
		if g.Grade() >= 4 {
			n = max(1, n*4/5)
		}
		h.HP = min(h.MaxHP(), h.HP+n)
		g.log(EvUse, h.takeOne(i).Key(), strconv.Itoa(n))
	case "mana":
		if h.MaxMP() == 0 || h.MP >= h.MaxMP() {
			g.log(EvUseNo, b.ID, "full")
			return true
		}
		n := roll()
		h.MP = min(h.MaxMP(), h.MP+n)
		g.log(EvUse, h.takeOne(i).Key(), strconv.Itoa(n))
	case "identify":
		x := g.firstUnknown()
		if x == nil {
			g.log(EvUseNo, b.ID, "nothing")
			return true
		}
		x.Unknown = false
		h.takeOne(i)
		g.log(EvIdent, x.Key(), "")
	case "repair":
		w := h.Equip[EqWeapon]
		if w == nil || w.MaxDur == 0 || w.Dur >= w.MaxDur {
			g.log(EvUseNo, b.ID, "nothing")
			return true
		}
		w.Dur = min(w.MaxDur, w.Dur+u.Bonus)
		g.log(EvUse, h.takeOne(i).Key(), strconv.Itoa(u.Bonus))
	case "throw":
		return g.throw(i, u, roll)
	case "spell", "learn":
		return g.readScroll(i, u.Kind == "learn")
	default:
		return false
	}
	if g.S.Battle != nil {
		g.S.UI.Screen = ""
		g.endHeroTurn()
	}
	return true
}

// firstUnknown: erster unbekannte Gegenstand (Ausrüstung zuerst).
func (g *Game) firstUnknown() *Item {
	h := &g.S.Hero
	for _, it := range h.Equip {
		if it != nil && it.Unknown {
			return it
		}
	}
	for i := range h.Inv {
		if h.Inv[i].Unknown {
			return &h.Inv[i]
		}
	}
	return nil
}

// throw: Wurfgeschoss auf das Ziel im Kampf (Feuer, Eis, Blitz wirken aufs Gelände).
func (g *Game) throw(i int, u *content.Use, roll func() int) bool {
	b := g.S.Battle
	h := &g.S.Hero
	if b == nil {
		g.log(EvUseNo, h.Inv[i].Base, "battle")
		return true
	}
	t := b.Target
	if t <= 0 || t >= len(b.Units) || !b.Units[t].Alive() {
		g.log(EvNoTarget, "", "")
		return true
	}
	from, to := b.Units[0].pos(), b.Units[t].pos()
	if Dist(from, to) > u.Range {
		g.log(EvNoRange, strconv.Itoa(u.Range), "")
		return true
	}
	if !b.Sight(from, to) {
		g.log(EvNoSight, "", "")
		return true
	}
	g.S.UI.Screen = ""
	it := h.takeOne(i)
	g.log(EvThrow, it.Key(), "")
	g.act(Act{To: to, Kind: ActThrow, El: u.Element})
	ac := b.UnitAC(t, true)
	r := g.check(h.prof()+h.mod("dex")+g.condHit(), ac, g.heroAdv(true))
	if r.OK {
		g.damageUnit(t, max(1, roll()), u.Element, r, ac)
	} else {
		g.fx(t, 0, FxMiss)
		g.log(EvMiss, b.Units[t].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
	}
	if g.S.Battle != nil {
		g.element(u.Element, to, true) // Flasche zerbricht auch daneben
		g.endHeroTurn()
	}
	return true
}

// ---------------------------------------------------------------- Vergleich

// Stat: Kennwert für den Vergleich im Inventar.
type Stat struct {
	Key           string
	Before, After float64
}

// Compare: Kennwerte des Helden jetzt und mit dem Gegenstand i aus dem
// Gepäck angelegt (nichts wird verändert).
func (g *Game) Compare(i int) []Stat {
	if i < 0 || i >= len(g.S.Hero.Inv) {
		return nil
	}
	return g.CompareItem(g.S.Hero.Inv[i])
}

// CompareItem: dasselbe für ein Stück, das noch nicht im Gepäck ist (Beute).
func (g *Game) CompareItem(it Item) []Stat {
	h := g.S.Hero
	if it.BaseOf().IsUse() {
		return nil
	}
	try := h.wearing(it)
	stats := func(x *Hero) []Stat {
		out := []Stat{
			{Key: "melee", Before: x.AvgMelee()},
			{Key: "ranged", Before: x.AvgRanged()},
			{Key: "ac", Before: float64(x.AC())},
			{Key: "hp", Before: float64(x.MaxHP())},
			{Key: "mp", Before: float64(x.MaxMP())},
		}
		for a := range 6 {
			out = append(out, Stat{Key: content.Attrs[a], Before: float64(x.Attr(a))})
		}
		for _, k := range []string{"hit", "spell_dmg", "crit", "leech", "travel", "sight", "initiative", "range", "fire_res", "cold_res", "lightning_res", "dmg_reduce"} {
			out = append(out, Stat{Key: k, Before: float64(x.Effect(k))})
		}
		return out
	}
	a, b := stats(&h), stats(&try)
	var out []Stat
	for j := range a {
		if a[j].Before != b[j].Before || j < 3 {
			out = append(out, Stat{Key: a[j].Key, Before: a[j].Before, After: b[j].Before})
		}
	}
	return out
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
