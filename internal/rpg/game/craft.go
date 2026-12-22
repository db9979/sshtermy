package game

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Handwerk (Meilenstein 9): Zerlegen füllt den Beutel mit Werkstoffen und
// lehrt Rezepte, an der Werkbank (w) entstehen Tränke, Würfe und Steine,
// am Amboss einer Siedlung Ausrüstung. Steine kommen in Sockel; der Schmied
// bohrt Sockel, löst Steine, schmiedet um und wertet auf.

// Arten im Protokoll.
const (
	EvSalvage  = "salvage"  // Arg: Gegenstand, Arg2: Werkstoffe (matsText)
	EvRecipe   = "recipe"   // Arg: Rezept
	EvCraft    = "craft"    // Arg: Rezept, Arg2: Ergebnis (Item.Key oder Stein)
	EvCraftNo  = "craft_no" // Arg: mats, forge, kettle, salt, full, known, sockets, gem, kind
	EvGather   = "gather"   // Arg: Werkstoff
	EvMats     = "mats"     // Arg: Werkstoffe aus dem Kampf
	EvSocket   = "socket"   // Arg: Gegenstand
	EvGemSet   = "gem_set"  // Arg: Stein, Arg2: Gegenstand
	EvGemOut   = "gem_out"  // Arg: Gegenstand, Arg2: Zahl
	EvReforge  = "reforge"  // Arg: Gegenstand
	EvUpgrade  = "upgrade"  // Arg: Gegenstand (danach)
	maxMat     = 99         // je Werkstoff im Beutel
	gatherOdds = 6          // Rasten im Grünen: 1 zu 6 ein Heilkraut
	learnOdds  = 2          // Zerlegen: 1 zu 2, ein passendes Rezept zu lernen
	ScrCraft   = "craft"    // Werkbank
	craftTabs  = 4          // Rezepte, Sockel, Beutel, Runenworte
)

// MaxSockets: so viele Sockel kann ein Grundgegenstand tragen.
func MaxSockets(b content.ItemBase) int {
	switch {
	case b.IsUse() || b.Slot == "":
		return 0
	case b.Slot == content.SlotWeapon && b.Two, b.Slot == content.SlotBody:
		return 3
	case b.Slot == content.SlotWeapon, b.Slot == content.SlotOffhand:
		return 2
	}
	return 1
}

// rollSockets: Sockel eines gewürfelten Gegenstands. Aus den Werten des
// Gegenstands abgeleitet, damit der Beutezufall unverändert bleibt.
func rollSockets(it Item) int {
	mx := MaxSockets(it.BaseOf())
	if mx == 0 || it.Rar < content.RarRare || it.Rar > content.RarLegendary {
		return 0
	}
	h := uint64(it.Rar)<<8 ^ uint64(it.Lvl)<<16 ^ uint64(len(it.Base))<<24
	for _, c := range it.Base {
		h = h*131 + uint64(c)
	}
	for _, a := range it.Aff {
		h = h*31 + uint64(a.V)
		for _, c := range a.ID {
			h = h*131 + uint64(c)
		}
	}
	x := splitmix(h)
	switch it.Rar {
	case content.RarRare:
		if x%4 == 0 {
			return 1
		}
	case content.RarEpic:
		if x%3 == 0 {
			return 1 + int(x>>8%2)
		}
	default:
		if x%2 == 0 {
			return 1 + int(x>>8%uint64(mx))
		}
	}
	return 0
}

// GemEffect: Wirkung (Schlüssel, Wert) eines Steins in einem Platz.
func GemEffect(id, slot string) (string, int) {
	g, grade, ok := content.Get().GemOf(id)
	if !ok {
		return "", 0
	}
	e := g.Effects[content.GemGroup(slot)]
	return e.Key, e.V[grade-1]
}

// gemEffect: Summe der Steine für Wirkung k.
func (it Item) gemEffect(k string) int {
	v := 0
	slot := it.BaseOf().Slot
	for _, gm := range it.Gems {
		if key, x := GemEffect(gm, slot); key == k {
			v += x
		}
	}
	return v
}

// ---------------------------------------------------------------- Beutel

// addMat: Werkstoff oder Stein in den Beutel (höchstens maxMat).
func (h *Hero) addMat(id string, n int) {
	if n <= 0 || !content.Get().Pouch(id) {
		return
	}
	if h.Mats == nil {
		h.Mats = map[string]int{}
	}
	h.Mats[id] = min(maxMat, h.Mats[id]+n)
}

// hasMats: genug im Beutel?
func (h *Hero) hasMats(in map[string]int) bool {
	for id, n := range in {
		if h.Mats[id] < n {
			return false
		}
	}
	return true
}

func (h *Hero) takeMats(in map[string]int) {
	for id, n := range in {
		h.Mats[id] -= n
		if h.Mats[id] <= 0 {
			delete(h.Mats, id)
		}
	}
}

// matsText: "eisen:2,runenstaub:1" (sortiert, fürs Protokoll).
func matsText(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k, n := range m {
		if n > 0 {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ":" + strconv.Itoa(m[k])
	}
	return strings.Join(parts, ",")
}

// MatsOf: Gegenstück zu matsText (für die Anzeige), in fester Reihenfolge.
func MatsOf(s string) [][2]string {
	var out [][2]string
	for _, p := range strings.Split(s, ",") {
		if id, n, ok := strings.Cut(p, ":"); ok {
			out = append(out, [2]string{id, n})
		}
	}
	return out
}

// PouchRows: Inhalt des Beutels in Inhaltsreihenfolge (Werkstoffe, dann Steine).
func (g *Game) PouchRows() []string {
	c := content.Get()
	h := &g.S.Hero
	var out []string
	for _, m := range c.Craft.Mats {
		if h.Mats[m.ID] > 0 {
			out = append(out, m.ID)
		}
	}
	for _, gm := range c.Craft.Gems {
		for grade := 1; grade <= content.GemGrades; grade++ {
			if id := gm.ID + "_" + strconv.Itoa(grade); h.Mats[id] > 0 {
				out = append(out, id)
			}
		}
	}
	return out
}

// PouchGems: Steine im Beutel (für die Auswahl beim Sockeln).
func (g *Game) PouchGems() []string {
	var out []string
	for _, id := range g.PouchRows() {
		if _, _, ok := content.Get().GemOf(id); ok {
			out = append(out, id)
		}
	}
	return out
}

// sanitizeCraft: nach dem Laden.
func (h *Hero) sanitizeCraft() {
	c := content.Get()
	for id, n := range h.Mats {
		if !c.Pouch(id) || n <= 0 {
			delete(h.Mats, id)
		} else {
			h.Mats[id] = min(n, maxMat)
		}
	}
	kept := h.Recipes[:0:0]
	for _, id := range h.Recipes {
		if r, ok := c.Recipe(id); ok && !r.Start && !slices.Contains(kept, id) {
			kept = append(kept, id)
		}
	}
	h.Recipes = kept
}

// craftRng: eigener Zufall fürs Handwerk (lässt Kampf- und Beutezufall in
// Ruhe), aus Seed, Zug und Zähler.
func (g *Game) craftRng(salt uint64) *rand.PCG {
	h := &g.S.Hero
	return rand.NewPCG(splitmix(g.S.Seed.Value()^g.S.Turn<<12^uint64(h.Stats.Salvaged)<<40^uint64(h.Stats.Crafted)<<52^salt), 0x3c1d)
}

// ---------------------------------------------------------------- Zerlegen

// salvageYield: Werkstoffe aus einem Gegenstand.
func salvageYield(it Item, r *rand.PCG) map[string]int {
	c := content.Get()
	out := map[string]int{}
	bonus := it.Lvl / 10
	for id, n := range c.Craft.Salvage[it.Base] {
		out[id] += (n + bonus) * it.Count()
	}
	if it.BaseOf().IsUse() {
		return out
	}
	rar := it.Rar
	if rar >= content.RarUnique {
		rar = content.RarLegendary
	}
	if it.Mythic() {
		out["seelensplitter"] += 2
	}
	for i, m := range []string{"runenstaub", "essenz", "sternmetall", "seelensplitter"} {
		if rar >= i+1 {
			out[m]++
		}
	}
	if rar >= content.RarRare && pick(r, 3) == 0 {
		gems := c.Craft.Gems
		out[gems[pick(r, len(gems))].ID+"_1"]++
	}
	for _, gm := range it.Gems {
		out[gm]++ // eingesetzte Steine bleiben heil
	}
	return out
}

// Salvage: Gegenstand i aus dem Gepäck zerlegen (Stapel ganz).
func (g *Game) Salvage(i int) bool {
	h := &g.S.Hero
	if g.S.Battle != nil || i < 0 || i >= len(h.Inv) {
		return false
	}
	it := h.Inv[i]
	if h.Locked(it) {
		return g.lockedNote(it)
	}
	if len(content.Get().Craft.Salvage[it.Base]) == 0 {
		g.log(EvCraftNo, "kind", it.Key())
		return true
	}
	r := g.craftRng(0x5a1)
	got := salvageYield(it, r)
	h.Inv = append(h.Inv[:i:i], h.Inv[i+1:]...)
	for id, n := range got {
		h.addMat(id, n)
	}
	h.Stats.Salvaged++
	g.log(EvSalvage, it.Key(), matsText(got))
	g.learnFrom(it.BaseOf().Kind, r)
	g.S.UI.Sel = min(g.S.UI.Sel, max(0, len(g.InvRows())-1))
	return true
}

// learnFrom: Zerlegen lehrt manchmal ein Rezept zu dieser Art.
func (g *Game) learnFrom(kind string, r *rand.PCG) {
	var cand []string
	for _, rc := range content.Get().Craft.Recipes {
		if slices.Contains(rc.From, kind) && !g.KnowsRecipe(rc.ID) {
			cand = append(cand, rc.ID)
		}
	}
	if len(cand) == 0 || pick(r, learnOdds) != 0 {
		return
	}
	g.LearnRecipe(cand[pick(r, len(cand))])
}

// LearnRecipe: Rezept merken.
func (g *Game) LearnRecipe(id string) bool {
	if _, ok := content.Get().Recipe(id); !ok || g.KnowsRecipe(id) {
		return false
	}
	g.S.Hero.Recipes = append(g.S.Hero.Recipes, id)
	g.log(EvRecipe, id, "")
	return true
}

// KnowsRecipe: Rezept bekannt (Grundrezepte kennt jeder)?
func (g *Game) KnowsRecipe(id string) bool {
	r, ok := content.Get().Recipe(id)
	return ok && (r.Start || slices.Contains(g.S.Hero.Recipes, id))
}

// KnownRecipes: bekannte Rezepte in Inhaltsreihenfolge.
func (g *Game) KnownRecipes() []content.Recipe {
	var out []content.Recipe
	for _, r := range content.Get().Craft.Recipes {
		if g.KnowsRecipe(r.ID) {
			out = append(out, r)
		}
	}
	return out
}

// RecipeTotal: Zahl aller Rezepte.
func RecipeTotal() int { return len(content.Get().Craft.Recipes) }

// ---------------------------------------------------------------- Sammeln, Beute

// gather: Rasten im Grünen bringt manchmal ein Heilkraut.
func (g *Game) gather() {
	if g.InCrypt() || g.S.Battle != nil {
		return
	}
	switch g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome {
	case world.Plain, world.Steppe, world.Forest, world.Swamp:
	default:
		return
	}
	odds := gatherOdds
	if g.S.Hero.Effect("herbs") > 0 {
		odds /= 3
	}
	if pick(g.craftRng(0x6a7), odds) != 0 {
		return
	}
	g.S.Hero.addMat("kraut", 1)
	g.log(EvGather, "kraut", "")
}

// matDrop: Werkstoffe eines besiegten Gegners (kommen beim Sieg in den Beutel).
func (g *Game) matDrop(e content.Enemy) {
	b := g.S.Battle
	r := g.craftRng(uint64(len(e.ID))<<4 ^ uint64(b.XP))
	add := func(id string, n int) {
		if b.Mats == nil {
			b.Mats = map[string]int{}
		}
		b.Mats[id] += n
	}
	if e.Boss {
		add("seelensplitter", 1)
		gems := content.Get().Craft.Gems
		add(gems[pick(r, len(gems))].ID+"_2", 1)
		return
	}
	d := content.Get().Craft.Drops[content.Kind(e.ID)]
	if len(d) == 0 || pick(r, 2) != 0 {
		return
	}
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	k := keys[pick(r, len(keys))]
	add(k, d[k])
}

// takeBattleMats: nach dem Sieg in den Beutel.
func (g *Game) takeBattleMats(m map[string]int) {
	if len(m) == 0 {
		return
	}
	for id, n := range m {
		g.S.Hero.addMat(id, n)
	}
	g.log(EvMats, matsText(m), "")
}

// ---------------------------------------------------------------- Werkbank

// AtForge: Amboss in Reichweite?
func (g *Game) AtForge() bool { return g.StationHere(StAnvil) != "" }

// CraftBlock: warum ein Rezept gerade nicht geht ("" = geht).
func (g *Game) CraftBlock(r content.Recipe) string {
	h := &g.S.Hero
	switch {
	case !g.KnowsRecipe(r.ID):
		return "known"
	case r.Station == StAnvil && !g.AtForge():
		return "forge"
	case r.Station == StKettle && g.StationHere(StKettle) == "":
		return "kettle"
	case !h.hasMats(r.In):
		return "mats"
	case h.Salt < r.Salt:
		return "salt"
	}
	return ""
}

// Craft: Rezept ausführen.
func (g *Game) Craft(id string) bool {
	r, ok := content.Get().Recipe(id)
	if !ok || g.S.Battle != nil {
		return false
	}
	if why := g.CraftBlock(r); why != "" {
		g.log(EvCraftNo, why, id)
		return true
	}
	h := &g.S.Hero
	glow := r.Station != "" && g.Glowing(r.Station)
	var out string
	switch r.Kind {
	case "make":
		it := newItem(r.Out, 0, h.Level)
		it.N = max(1, r.N)
		if n := h.Effect("craft"); n > 0 && pick(g.craftRng(0x2b0), 8) < n {
			it.N++ // geschickte Hände: eine Portion mehr
		}
		if glow {
			it.N += potBrews
		}
		if !h.canTake(it) {
			g.log(EvCraftNo, "full", id)
			return true
		}
		h.addItem(it)
		out = it.Key()
	case "gear":
		it, ok := g.craftGear(r, glow)
		if !ok || !h.canTake(it) {
			g.log(EvCraftNo, "full", id)
			return true
		}
		h.addItem(it)
		h.Forged = h.Forged || h.Effect("masterwork") > 0
		out = it.Key()
	case "gem":
		h.addMat(r.Out, 1)
		out = r.Out
	default:
		return false
	}
	h.takeMats(r.In)
	h.Salt -= r.Salt
	h.Stats.Crafted++
	g.log(EvCraft, id, out)
	if glow {
		g.spendGlow(r.Station)
	}
	if r.Station == StAnvil {
		g.worked()
	}
	return true
}

// craftGear: Ausrüstung einer der Arten des Rezepts, auf Stufe des Helden,
// mindestens ungewöhnlich (glow: mindestens selten), mit einem Sockel, gleich
// bekannt.
func (g *Game) craftGear(r content.Recipe, glow bool) (Item, bool) {
	c := content.Get()
	h := &g.S.Hero
	var bases []content.ItemBase
	for _, k := range strings.Split(r.Out, ",") {
		kind, slot, _ := strings.Cut(k, ":")
		for _, b := range c.Items.Bases {
			if b.Kind == kind && (slot == "" || b.Slot == slot) && b.Level <= h.Level+1 {
				bases = append(bases, b)
			}
		}
	}
	if len(bases) == 0 {
		return Item{}, false
	}
	rng := g.craftRng(0x9e4)
	b := bases[pick(rng, len(bases))]
	rar := content.RarUncommon
	if pick(rng, 8) < 2+h.Effect("craft") || glow {
		rar = content.RarRare
	}
	if h.Effect("masterwork") > 0 && !h.Forged {
		rar = content.RarEpic // das Meisterwerk, einmal im Leben
	}
	it := newItem(b.ID, rar, h.Level)
	for range c.Rarity(rar).Affixes {
		if !it.addAffix(rng) {
			break
		}
	}
	it.Sock = min(1, MaxSockets(b))
	return it, true
}

// ---------------------------------------------------------------- Sockel und Amboss

// GearRow: Ausrüstung für die Sockel-Seite (Slot ≥ 0 angelegt, sonst Gepäck).
type GearRow struct{ Slot, Idx int }

// GearRows: alles Anlegbare, Angelegtes zuerst.
func (g *Game) GearRows() []GearRow {
	h := &g.S.Hero
	var out []GearRow
	for s, it := range h.Equip {
		if it != nil {
			out = append(out, GearRow{Slot: s, Idx: -1})
		}
	}
	for i, it := range h.Inv {
		if !it.BaseOf().IsUse() {
			out = append(out, GearRow{Slot: -1, Idx: i})
		}
	}
	return out
}

// GearAt: Gegenstand einer Zeile.
func (g *Game) GearAt(r GearRow) *Item {
	h := &g.S.Hero
	if r.Slot >= 0 && r.Slot < NumEquip {
		return h.Equip[r.Slot]
	}
	if r.Idx >= 0 && r.Idx < len(h.Inv) {
		return &h.Inv[r.Idx]
	}
	return nil
}

// SelGear: gewählte Zeile der Sockel-Seite.
func (g *Game) SelGear() (*Item, bool) {
	rows := g.GearRows()
	if len(rows) == 0 {
		return nil, false
	}
	r := rows[min(max(g.S.UI.Sel, 0), len(rows)-1)]
	return g.GearAt(r), r.Slot >= 0
}

// service: Kosten eines Amboss-Dienstes prüfen und abziehen.
func (g *Game) service(id string) bool {
	sv := content.Get().Craft.Services[id]
	h := &g.S.Hero
	switch {
	case !g.AtForge():
		g.log(EvCraftNo, "forge", id)
	case !h.hasMats(sv.In):
		g.log(EvCraftNo, "mats", id)
	case h.Salt < sv.Salt:
		g.log(EvCraftNo, "salt", id)
	default:
		h.takeMats(sv.In)
		h.Salt -= sv.Salt
		g.worked()
		return true
	}
	return false
}

// ServiceBlock: warum ein Dienst am gewählten Gegenstand nicht geht.
func (g *Game) ServiceBlock(id string, it *Item) string {
	if it == nil {
		return "kind"
	}
	sv := content.Get().Craft.Services[id]
	h := &g.S.Hero
	switch id {
	case "bohren":
		if it.Sock >= MaxSockets(it.BaseOf()) {
			return "sockets"
		}
	case "loesen":
		if len(it.Gems) == 0 {
			return "gem"
		}
	case "umschmieden":
		if len(it.Aff) == 0 || it.Uniq != "" || it.Unknown {
			return "kind"
		}
	case "ziehen":
		if _, ok := it.bestAff(); !ok || h.wears(it) {
			return "kind"
		}
		if h.Vial != nil {
			return "vial"
		}
	case "praegen":
		if h.Vial == nil {
			return "novial"
		}
		if !h.canImprint(it) {
			return "kind"
		}
	case "aufwerten":
		if it.Uniq != "" || it.Unknown || it.Rar >= content.RarEpic {
			return "kind"
		}
	}
	switch {
	case !g.AtForge():
		return "forge"
	case !h.hasMats(sv.In):
		return "mats"
	case h.Salt < sv.Salt:
		return "salt"
	}
	return ""
}

// Drill: einen Sockel bohren.
func (g *Game) Drill(it *Item) bool {
	if why := g.ServiceBlock("bohren", it); why != "" {
		g.log(EvCraftNo, why, "bohren")
		return true
	}
	if !g.service("bohren") {
		return true
	}
	it.Sock++
	g.log(EvSocket, it.Key(), "")
	return true
}

// Unsocket: alle Steine heil zurück in den Beutel.
func (g *Game) Unsocket(it *Item) bool {
	if why := g.ServiceBlock("loesen", it); why != "" {
		g.log(EvCraftNo, why, "loesen")
		return true
	}
	if !g.service("loesen") {
		return true
	}
	n := len(it.Gems)
	for _, gm := range it.Gems {
		g.S.Hero.addMat(gm, 1)
	}
	it.Gems = nil
	g.clampPools()
	g.log(EvGemOut, it.Key(), strconv.Itoa(n))
	return true
}

// Reforge: Werte der Affixe neu würfeln (Gruppen bleiben).
func (g *Game) Reforge(it *Item) bool {
	if why := g.ServiceBlock("umschmieden", it); why != "" {
		g.log(EvCraftNo, why, "umschmieden")
		return true
	}
	if !g.service("umschmieden") {
		return true
	}
	c := content.Get()
	r := g.craftRng(0x7f2)
	for i, a := range it.Aff {
		x, ok := c.Affix(a.ID)
		if t := x.TierFor(it.Lvl); ok && t >= 0 {
			tier := x.Tiers[t]
			it.Aff[i].V = tier[1] + pick(r, tier[2]-tier[1]+1)
		}
	}
	g.S.Hero.Stats.Crafted++
	g.clampPools()
	g.log(EvReforge, it.Key(), "")
	return true
}

// Upgrade: eine Seltenheit höher (bis episch), mit einem Affix mehr.
func (g *Game) Upgrade(it *Item) bool {
	if why := g.ServiceBlock("aufwerten", it); why != "" {
		g.log(EvCraftNo, why, "aufwerten")
		return true
	}
	if !g.service("aufwerten") {
		return true
	}
	c := content.Get()
	r := g.craftRng(0xa5e)
	it.Rar++
	for len(it.Aff) < c.Rarity(it.Rar).Affixes {
		if !it.addAffix(r) {
			break
		}
	}
	if it.MaxDur > 0 {
		it.MaxDur += 5
		it.Dur = it.MaxDur
	}
	g.S.Hero.Stats.Crafted++
	g.clampPools()
	g.log(EvUpgrade, it.Key(), "")
	return true
}

// SetGem: Stein aus dem Beutel in einen freien Sockel, am Amboss.
func (g *Game) SetGem(it *Item, gem string) bool {
	h := &g.S.Hero
	switch {
	case it == nil || it.Unknown:
		g.log(EvCraftNo, "kind", "")
	case len(it.Gems) >= it.Sock:
		g.log(EvCraftNo, "sockets", "")
	case h.Mats[gem] <= 0:
		g.log(EvCraftNo, "gem", "")
	case !g.AtForge():
		g.log(EvCraftNo, "forge", "")
	default:
		h.takeMats(map[string]int{gem: 1})
		it.Gems = append(it.Gems, gem)
		g.log(EvGemSet, gem, it.Key())
		g.formWord(it)
	}
	return true
}

// clampPools: Leben, Mana, Ausdauer nach geänderter Ausrüstung begrenzen.
func (g *Game) clampPools() {
	h := &g.S.Hero
	h.HP, h.MP, h.SP = min(h.HP, h.MaxHP()), min(h.MP, h.MaxMP()), min(h.SP, h.MaxSP())
}

// ---------------------------------------------------------------- Tasten

// craftKey: Werkbank. Tab wechselt Rezepte / Sockel / Beutel.
func (g *Game) craftKey(k, confirm string) bool {
	ui := &g.S.UI
	n := 0
	switch ui.Side {
	case 0:
		n = len(g.KnownRecipes())
	case 1:
		n = len(g.GearRows())
	case 2:
		n = len(g.PouchRows())
	default:
		n = len(content.Get().Craft.Words)
	}
	switch k {
	case "esc", "w", "q":
		ui.Screen, ui.Sel, ui.Side = "", 0, 0
		return true
	case "r":
		return g.CanGo(g.CraftStation()) && g.GoStation(g.CraftStation())
	case "tab", "shift+tab":
		d := 1
		if k == "shift+tab" {
			d = craftTabs - 1
		}
		ui.Side, ui.Sel, ui.Pick = (ui.Side+d)%craftTabs, 0, 0
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, n-1), ui.Sel+1)
		return true
	}
	switch ui.Side {
	case 0:
		if k == "enter" || k == "space" || k == "e" {
			rs := g.KnownRecipes()
			if len(rs) == 0 {
				return confirm != ""
			}
			return g.Craft(rs[min(ui.Sel, len(rs)-1)].ID)
		}
	case 1:
		it, _ := g.SelGear()
		gems := g.PouchGems()
		switch k {
		case "left", "h", "right", "l":
			if len(gems) == 0 {
				return confirm != ""
			}
			d := 1
			if k == "left" || k == "h" {
				d = len(gems) - 1
			}
			ui.Pick = (min(ui.Pick, len(gems)-1) + d) % len(gems)
			return true
		case "enter", "space", "e":
			if len(gems) == 0 {
				g.log(EvCraftNo, "gem", "")
				return true
			}
			return g.SetGem(it, gems[min(ui.Pick, len(gems)-1)])
		case "b":
			return g.Drill(it)
		case "x", "u", "a", "K", "P":
			if confirm != k {
				ui.Confirm = k
				return true
			}
			switch k {
			case "x":
				return g.Unsocket(it)
			case "u":
				return g.Reforge(it)
			case "K":
				return g.Extract(it)
			case "P":
				return g.Imprint(it)
			}
			return g.Upgrade(it)
		}
	}
	return confirm != ""
}
