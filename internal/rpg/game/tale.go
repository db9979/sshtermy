package game

import (
	"cmp"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Wählbare Hauptgeschichten (Dominik 2026-12-22). story.go trägt „Das
// verlorene Salz“ und verteilt, was jede Geschichte braucht: Akt, Ziel, Tor,
// Endgegner und Ende. winter.go, crime.go, deep.go und blood.go sind die
// anderen.

// Kennungen der Geschichten.
const (
	TaleSalt   = content.TaleSalt
	TaleWinter = "winter"
	TaleCrime  = "mord"
	TaleDeep   = "hinab"
	TaleBlood  = "blut"
	TaleWar    = "banner"
	TaleOwn    = content.TaleOwn
)

// Schwierigkeit, unabhängig vom Todesmodus.
const (
	HardTale   = -1 // Erzählung: schwächere Gegner
	HardNormal = 0
	HardHard   = 1 // zähere und klügere Gegner, bessere Beute
)

// Tale: Geschichte dieses Laufs.
func (g *Game) Tale() string { return cmp.Or(g.S.World.Story.ID, TaleSalt) }

// ChooseTale: Geschichte und Schwierigkeit für den nächsten Helden, vor
// SetHero.
func (g *Game) ChooseTale(id string, hard int) bool {
	if _, ok := content.Get().Tale(id); !ok || !g.NeedsHero() || (id == TaleOwn) != (g.Story() != nil) {
		return false
	}
	if id != g.Tale() {
		g.S.World.Story.Pages, g.S.World.Story.Blood = nil, nil
	}
	if id == TaleSalt {
		id = "" // wie in alten Spielständen
	}
	g.S.World.Story.ID = id
	g.S.Hard = min(max(hard, HardTale), HardMax)
	return true
}

// beginTale: die Geschichte fängt für einen neuen Helden von vorn an.
// Chronikseiten des Königs bleiben der Welt erhalten.
func (g *Game) beginTale() {
	st := &g.S.World.Story
	if g.Tale() != TaleSalt {
		st.Pages = nil // Erinnerungen und Zettel gehören zum Lauf
	}
	blood := st.Blood
	*st = StoryState{ID: st.ID, Pages: st.Pages, Day: g.Day(), Roll: splitmix(g.S.Seed.Value() ^ hashText(g.S.Hero.Run))}
	switch g.Tale() {
	case TaleCrime:
		g.beginCrime()
	case TaleBlood:
		g.beginBlood(blood)
	case TaleWar:
		g.beginWar()
	case TaleOwn:
		g.ownPass() // wer schon am Ziel steht, muss nicht erst weggehen
	case TaleDeep:
		g.S.World.Found = []int{g.Camp()} // ringsum nur Nebel
		for y := -campRange; y <= campRange; y++ {
			for x := -campRange; x <= campRange; x++ {
				g.see(g.W.Start.X+x, g.W.Start.Y+y)
			}
		}
	}
}

func hashText(s string) uint64 {
	h := uint64(14695981039346656037)
	for _, b := range []byte(s) {
		h = (h ^ uint64(b)) * 1099511628211
	}
	return h
}

// weakestLord: Ort des schwächsten unbesiegten Herrn, bei gleicher Stufe der
// nähere zum Start (−1: keiner mehr).
func (g *Game) weakestLord() int {
	best, bl, bd := -1, 0, 0
	for i := range g.W.Places {
		if !g.SealPlace(i) || g.BossDown(i) {
			continue
		}
		e, _ := g.BossOf(i)
		if d := g.startDist(i); best < 0 || e.Level < bl || e.Level == bl && d < bd {
			best, bl, bd = i, e.Level, d
		}
	}
	return best
}

// settlements: Dörfer und Städte.
func (g *Game) settlements() []int {
	var out []int
	for i, pl := range g.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			out = append(out, i)
		}
	}
	return out
}

// storyPass: die Zeit in der Geschichte läuft weiter (vorher, jetzt).
func (g *Game) storyPass(before int64) {
	if g.NeedsHero() || g.Won() {
		return // die Geschichte ist erzählt
	}
	switch g.Tale() {
	case TaleWinter:
		g.winterPass(before)
	case TaleCrime:
		g.crimePass()
	case TaleBlood:
		g.bloodPass()
	case TaleOwn:
		g.ownPass()
	case TaleWar:
		g.warPass()
	}
}

// ending: Kennung des Endes, das der Sieg jetzt bringt.
func (g *Game) ending() string {
	switch g.Tale() {
	case TaleWinter:
		return g.winterEnding()
	case TaleCrime:
		return g.crimeEnding()
	case TaleDeep:
		return g.deepEnding()
	case TaleBlood:
		return g.bloodEnding()
	case TaleWar:
		return g.warEnding()
	case TaleOwn:
		return g.ownEnding()
	}
	return g.S.World.Story.Side
}

// sanitizeTale: nach dem Laden.
func (g *Game) sanitizeTale() {
	st := &g.S.World.Story
	if _, ok := content.Get().Tale(st.ID); !ok || st.ID == TaleOwn && (g.S.Module == nil || g.S.Module.Story == nil) {
		st.ID = ""
	}
	g.sanitizeOwn()
	g.S.Hard = min(max(g.S.Hard, HardTale), HardMax)
	st.Saved = slices.DeleteFunc(st.Saved, func(i int) bool { return i < 0 || i >= len(g.W.Places) })
	bad := func(i int) bool { return i < 0 || i >= Suspects }
	st.Asked, st.Dead, st.Wrong = slices.DeleteFunc(st.Asked, bad), slices.DeleteFunc(st.Dead, bad), slices.DeleteFunc(st.Wrong, bad)
	st.Clues = min(max(st.Clues, 0), content.StoryPages)
	if st.Den < 0 || st.Den >= len(g.W.Places) {
		st.Den = 0
	}
	st.Day = max(st.Day, 0)
	g.sanitizeDeep()
	g.sanitizeBlood()
	g.sanitizeWar()
}

// tuned: Werte eines Gegners für Schwierigkeit und Geschichte.
func tuned(e content.Enemy, hard, pct int) content.Enemy {
	switch {
	case hard == HardTale:
		e.HP = max(1, e.HP*3/4)
		e.Hit--
		e.Dmg.Bonus--
	case hard >= HardHard:
		e.HP = e.HP * 5 / 4
		e.Hit++
		e.Dmg.Bonus++
		if n := GradeOf(hard); n > 0 {
			e = graded(e, n)
		}
	}
	if pct != 0 {
		e.HP = max(1, e.HP*(100+pct)/100)
	}
	return e
}

// tuneUnits: neue Figuren im Kampf auf Schwierigkeit und Geschichte stellen.
func (g *Game) tuneUnits(us []Unit) {
	for i := range us {
		u := &us[i]
		if u.Enemy == "" {
			continue
		}
		u.Hard = g.S.Hard
		if g.InAbyss() {
			u.Deep = AbyssLevel(g.AbyssFloor())
			if e, _ := content.Get().Enemy(u.Enemy); e.Boss {
				u.Deep++
			}
		}
		u.Known = g.Mastered(u.Enemy) || g.knowsWeak(u.Enemy)
		if e, ok := content.Get().Enemy(u.Enemy); ok && e.Final {
			switch e.Tale {
			case TaleWinter:
				u.Pct = g.QueenPct()
			case TaleWar:
				u.Pct = g.MongerPct()
			case TaleBlood:
				if u.Echo == 0 {
					u.Pct = g.EchoPct()
				}
			}
		}
		if e, _ := content.Get().Enemy(u.Enemy); e.Boss && g.palNext {
			u.Pct += PalLords
		}
		u.HP = enemyOf(*u).HP
	}
}
