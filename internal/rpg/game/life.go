package game

import "slices"

// Lebenslauf (L): die großen Augenblicke eines Helden, aus dem Protokoll
// abgezweigt, solange sie passieren.

const (
	ScrLife = "life"
	EvFirst = "first" // Arg: Ort, Arg2: Art; zum ersten Mal betreten
	// EvMaster: Arg: Gegner, das Bestiarium kennt die Art jetzt genau
	EvMaster = "master"

	maxLife = 200
)

// lifeKinds: was im Lebenslauf steht.
var lifeKinds = []string{EvHero, EvLevel, EvBossDown, EvGuardDown, EvNemesisDown, EvLeadDown, EvFind, EvWord, EvQuestDone,
	EvAct, EvChapter, EvSide, EvShrine, EvWake, EvInherit, EvTaken, EvEmberLit, EvHanged, EvUnmasked, EvDuel, EvDuelWon, EvDeepLord, EvFirst, EvMaster, EvMutate, EvMutCure, EvVictoryRun, EvAbyssOpen, EvAbyssLord, EvAbyssBest, EvPalJoin, EvPalDead, EvFate, EvFateLater, EvTrophy}

// remember: Augenblick merken. Ist das Leben zu lang, verblasst das Älteste
// nach dem Aufbruch.
func (g *Game) remember(e Entry) {
	if !slices.Contains(lifeKinds, e.Kind) || g.NeedsHero() {
		return
	}
	h := &g.S.Hero
	h.Life = append(h.Life, e)
	if len(h.Life) > maxLife {
		h.Life = slices.Delete(h.Life, 1, 1+len(h.Life)-maxLife)
	}
}

// LifeLevel: Stufe des Helden beim Augenblick i.
func (h *Hero) LifeLevel(i int) int {
	lvl := h.Level
	for j := len(h.Life) - 1; j > i; j-- {
		if h.Life[j].Kind == EvLevel {
			lvl--
		}
	}
	return max(1, lvl)
}
