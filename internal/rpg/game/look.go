package game

import "github.com/db9979/sshtermy/internal/rpg/content"

// Look: die Figur trägt, was der Held trägt.
func (h *Hero) Look() content.Look {
	l := content.Look{Race: h.Race, Class: h.Class, Muts: h.Muts, Worn: true}
	for i, at := range []*string{EqWeapon: &l.Weapon, EqOffhand: &l.Offhand, EqHead: &l.Head, EqBody: &l.Body, EqHands: &l.Hands, EqFeet: &l.Feet} {
		it := h.Equip[i]
		if it == nil {
			continue
		}
		*at = it.Base
		if !it.Unknown { // Unerkanntes verrät sich nicht
			l.Marks[i] = content.Mark{Uniq: it.Uniq, Rar: it.Rar}
		}
	}
	return l
}
