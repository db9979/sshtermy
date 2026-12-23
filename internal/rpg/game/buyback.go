package game

import "strconv"

// Rückkauf: jeder Händler hebt auf, was man ihm verkauft hat, und gibt es
// teurer zurück. Nach einer Woche ist es weiterverkauft.

// Sold: ein verkauftes Stück.
type Sold struct {
	Place int  `json:"place"`
	Day   int  `json:"day"`
	Item  Item `json:"item"`
	Paid  int  `json:"paid"` // was der Händler für ein Stück gezahlt hat
}

const (
	SoldDays = 7  // so lange liegt es bereit
	SoldKeep = 12 // so viel hebt ein Händler auf
)

// SoldHere: beim Händler am Standort zurückzukaufen, das Neueste zuerst.
// idx sind die Stellen in State.Sold.
func (g *Game) SoldHere() (items []Item, idx []int) {
	if g.S.Shop == nil {
		return nil, nil
	}
	for i := len(g.S.Sold) - 1; i >= 0; i-- {
		if s := g.S.Sold[i]; s.Place == g.S.Shop.Place && g.Day()-s.Day < SoldDays {
			items, idx = append(items, s.Item), append(idx, i)
		}
	}
	return items, idx
}

// BackPrice: Rückkauf je Stück: anderthalbmal der gezahlte Preis, und immer
// ein Viertel über dem, was der Händler heute zahlen würde. So lohnt sich
// Hin- und Herhandeln auch mit besseren Preisen nie.
func (g *Game) BackPrice(i int) int {
	s := g.S.Sold[i]
	return max((s.Paid*3+1)/2, (g.SellPrice(s.Item)*5+3)/4, s.Paid+1)
}

// keepSold merkt sich ein verkauftes Stück.
func (g *Game) keepSold(it Item, paid int) {
	place := g.S.Shop.Place
	if it.BaseOf().IsUse() {
		for i := range g.S.Sold { // Stapel wachsen wieder zusammen
			s := &g.S.Sold[i]
			if s.Place == place && s.Item.Base == it.Base && s.Item.Spell == it.Spell && g.Day()-s.Day < SoldDays && s.Item.Count() < maxStack {
				s.Item.N, s.Paid, s.Day = s.Item.Count()+1, max(s.Paid, paid), g.Day()
				return
			}
		}
	}
	g.S.Sold = append(g.S.Sold, Sold{Place: place, Day: g.Day(), Item: it, Paid: paid})
	g.pruneSold()
}

// pruneSold: Weiterverkauftes und das Älteste über dem Vorrat weg.
func (g *Game) pruneSold() {
	n := map[int]int{}
	var kept []Sold
	for i := len(g.S.Sold) - 1; i >= 0; i-- {
		s := g.S.Sold[i]
		if g.Day()-s.Day < SoldDays && n[s.Place] < SoldKeep && s.Item.valid() && s.Paid > 0 {
			n[s.Place]++
			kept = append(kept, s)
		}
	}
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		kept[i], kept[j] = kept[j], kept[i]
	}
	g.S.Sold = kept
}

// buyBack: Zeile sel zurückkaufen.
func (g *Game) buyBack(sel int) bool {
	_, idx := g.SoldHere()
	if sel < 0 || sel >= len(idx) {
		return false
	}
	i, h := idx[sel], &g.S.Hero
	one, p := g.S.Sold[i].Item, g.BackPrice(i)
	if one.BaseOf().IsUse() {
		one.N = 1
	}
	switch {
	case h.Salt < p:
		g.log(EvNoSalt, strconv.Itoa(p), "")
	case !h.addItem(one):
		g.log(EvInvFull, "", "")
	default:
		h.Salt -= p
		if s := &g.S.Sold[i]; s.Item.Count() > 1 {
			s.Item.N--
		} else {
			g.S.Sold = append(g.S.Sold[:i:i], g.S.Sold[i+1:]...)
			g.S.UI.Sel = min(sel, max(0, len(idx)-2))
		}
		g.log(EvBuy, one.Key(), strconv.Itoa(p))
	}
	return true
}
