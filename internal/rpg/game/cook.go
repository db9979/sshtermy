package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Kochen: Zutaten liegen in der Gegend (rasten) oder laufen darin herum. Ein
// Gericht kostet Zeit und Vorrat und wirkt einige Kämpfe; mehr als eines
// passt nicht in den Bauch. Neue Rezepte verraten die Wirte der Orte, deren
// Leibspeise es ist; sie bleiben allen späteren Helden erhalten.

const (
	ScrCook   = "cook"
	EvForage  = "forage"   // Arg: Zutat, Arg2: Zahl
	EvCook    = "cook"     // Arg: Gericht
	EvCookNo  = "cook_no"  // Arg: food, known, crypt
	EvMealEnd = "meal_end" // Arg: Gericht

	mealFights = 3
	cookTime   = 30 // Minuten
	maxFood    = 20
	forageOdds = 5 // Rasten: 1 zu 5

	dishPrefix = "gericht:"
)

// Meal: Gericht im Bauch.
type Meal struct {
	ID   string `json:"id"`
	Left int    `json:"left"` // Kämpfe
}

// DishEffect: Wirkung k eines Gerichts auf Stufe lvl.
func DishEffect(d content.Dish, k string, lvl int) int {
	if lvl >= MutLate {
		return d.Effects[k][1]
	}
	return d.Effects[k][0]
}

func (h *Hero) mealEffect(k string) int {
	if h.Meal == nil {
		return 0
	}
	d, _ := content.Get().Dish(h.Meal.ID)
	return DishEffect(d, k, h.Level)
}

func isDish(key string) bool {
	id, ok := strings.CutPrefix(key, dishPrefix)
	if ok {
		_, ok = content.Get().Dish(id)
	}
	return ok
}

// KnowsDish: Rezept bekannt?
func (g *Game) KnowsDish(d content.Dish) bool {
	_, ok := g.S.Finds[dishPrefix+d.ID]
	return ok || d.Start
}

// FoodCount: Vorrat einer Zutat (Heilkraut liegt bei den Werkstoffen).
func (h *Hero) FoodCount(id string) int {
	if id == "kraut" {
		return h.Mats[id]
	}
	return h.Food[id]
}

func (h *Hero) addFood(id string, n int) {
	if h.Food == nil {
		h.Food = map[string]int{}
	}
	h.Food[id] = min(maxFood, h.Food[id]+n)
}

// forage: beim Rasten findet sich, was in der Gegend wächst.
func (g *Game) forage() {
	if g.InCrypt() || g.S.Battle != nil || g.S.Town != nil {
		return
	}
	fs := content.Get().Kitchen.Forage[biomeKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)]
	r := g.craftRng(0xf00d)
	if len(fs) == 0 || pick(r, g.forageChance()) != 0 {
		return
	}
	id := fs[pick(r, len(fs))]
	g.S.Hero.addFood(id, 1)
	g.log(EvForage, id, "1")
}

// foodDrop: Tiere geben Fleisch.
func (g *Game) foodDrop(e content.Enemy) {
	k := content.Get().Kitchen
	for _, f := range k.Foods {
		if n := k.Kills[e.ID][f.ID]; n > 0 {
			g.S.Hero.addFood(f.ID, n)
			g.log(EvForage, f.ID, strconv.Itoa(n))
		}
	}
}

// CookBlock: warum das Gericht gerade nicht geht ("" = geht).
func (g *Game) CookBlock(d content.Dish) string {
	switch {
	case !g.KnowsDish(d):
		return "known"
	case g.InCrypt():
		return "crypt"
	}
	for id, n := range d.In {
		if g.S.Hero.FoodCount(id) < n {
			return "food"
		}
	}
	return ""
}

// Cook: Feuer machen, kochen, essen.
func (g *Game) Cook(id string) bool {
	d, ok := content.Get().Dish(id)
	if !ok || g.S.Battle != nil {
		return false
	}
	if why := g.CookBlock(d); why != "" {
		g.log(EvCookNo, why, "")
		return true
	}
	h := &g.S.Hero
	for f, n := range d.In {
		m := h.Food
		if f == "kraut" {
			m = h.Mats
		}
		if m[f] -= n; m[f] <= 0 {
			delete(m, f)
		}
	}
	g.S.Turn++
	g.pass(cookTime)
	g.eat(d)
	return true
}

func (g *Game) eat(d content.Dish) {
	h := &g.S.Hero
	hp, mp, sp := h.MaxHP(), h.MaxMP(), h.MaxSP()
	h.Meal = &Meal{ID: d.ID, Left: mealFights}
	if g.AtCamp() && h.Camp.Hearth {
		h.Meal.Left += hearthMeals
	}
	h.HP += max(0, h.MaxHP()-hp)
	h.MP += max(0, h.MaxMP()-mp)
	h.SP += max(0, h.MaxSP()-sp)
	g.clampPools()
	g.log(EvCook, d.ID, "")
}

// mealFight: nach jedem Kampf ist der Bauch etwas leerer.
func (g *Game) mealFight() {
	h := &g.S.Hero
	if h.Meal == nil {
		return
	}
	if h.Meal.Left--; h.Meal.Left <= 0 {
		g.log(EvMealEnd, h.Meal.ID, "")
		h.Meal = nil
		g.clampPools()
	}
}

func (g *Game) cookKey(k string) bool {
	ds := content.Get().Kitchen.Dishes
	if k == "enter" || k == "space" {
		return g.Cook(ds[min(max(g.S.UI.Sel, 0), len(ds)-1)].ID)
	}
	return g.listKey(k, "K", len(ds))
}

// ---------------------------------------------------------------- im Ort

// TownDish: die Leibspeise des Orts, in dem der Held gerade ist.
func (g *Game) TownDish() (content.Dish, bool) {
	p := g.TownPlanNow()
	ds := content.Get().Kitchen.Dishes
	if p == nil || p.Dish >= len(ds) {
		return content.Dish{}, false
	}
	return ds[p.Dish], true
}

// DishCost: ein Teller beim Wirt, BasketCost: Zutaten beim Bauern.
func (g *Game) DishCost() int   { return 8 + 2*g.S.Hero.Level }
func (g *Game) BasketCost() int { return 6 + g.S.Hero.Level }

func (g *Game) orderDish(p *TownPlan, pay func(int) bool) {
	d, ok := g.TownDish()
	if !ok || !pay(g.DishCost()) {
		return
	}
	fresh := ""
	if !g.KnowsDish(d) {
		fresh = "1"
		if g.S.Finds == nil {
			g.S.Finds = map[string]Find{}
		}
		g.S.Finds[dishPrefix+d.ID] = Find{Hero: g.S.Hero.Name, Day: g.Day(), Lvl: g.S.Hero.Level}
	}
	g.eat(d)
	g.say("dish", d.ID, fresh)
}

// buyBasket: einmal am Tag je Ort.
func (g *Game) buyBasket(t *TownVisit, pay func(int) bool) {
	key := "korb:" + strconv.Itoa(t.Place)
	if d, ok := g.S.World.Talked[key]; ok && d == g.Day() {
		g.say("again")
		return
	}
	if !pay(g.BasketCost()) {
		return
	}
	g.talked(key, g.Day())
	h := &g.S.Hero
	h.addFood("korn", 2)
	h.addFood("ruebe", 2)
	h.addFood("honig", 1)
	g.say("basket")
}

func (g *Game) sanitizeFood() {
	h := &g.S.Hero
	fs := content.Get().Kitchen.Foods
	for id, n := range h.Food {
		if n <= 0 || id == "kraut" || !slices.ContainsFunc(fs, func(f content.Food) bool { return f.ID == id }) {
			delete(h.Food, id)
		} else {
			h.Food[id] = min(n, maxFood)
		}
	}
	if m := h.Meal; m != nil {
		if _, ok := content.Get().Dish(m.ID); !ok || m.Left <= 0 {
			h.Meal = nil
		} else {
			m.Left = min(m.Left, mealFights+hearthMeals)
		}
	}
}
