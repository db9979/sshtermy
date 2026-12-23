package view

import (
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Ereignisbilder: besondere Augenblicke malt eine Bild-KI, aus Spieldaten
// beschrieben. Die Bilder liegen neben dem Spielstand (ui/rpgpics.go) und
// stehen hier unter „eigen/…“.

// Größe eines Ereignisbilds in Zeichen.
const (
	eventCols = 44
	eventRows = 13
)

// EventPicKey: Kennung des Bilds zu einem Augenblick im Leben des Helden.
func EventPicKey(run string, e game.Entry) string {
	return fmt.Sprintf("%s-%d-%s", run, e.Turn, e.Kind)
}

// DeathPicKey: Bild zum Ende eines Laufs.
func DeathPicKey(run string) string { return run + "-ende" }

const eventStyle = " Painterly digital fantasy illustration in the tradition of classic tabletop roleplaying rulebook art, visible brush strokes, " +
	"strong key light with cool rim light, rich colours, wide cinematic composition, no text, no watermark, no frame."

func heroEn(race, class string) string {
	c := content.Get()
	r, k := "human", "adventurer"
	for _, x := range c.Races {
		if x.ID == race {
			r = x.Name.En
		}
	}
	for _, x := range c.Classes {
		if x.ID == class {
			k = x.Name.En
		}
	}
	return strings.ToLower(r + " " + k)
}

func foeEn(id string) string {
	if e, ok := content.Get().Enemy(content.Kind(id)); ok {
		return strings.ToLower(e.Name.En)
	}
	return "monster"
}

// EventPicture: Beschreibung für die Bild-KI, false = dieser Augenblick
// bekommt kein eigenes Bild.
func EventPicture(g *game.Game, e game.Entry) (string, bool) {
	h := &g.S.Hero
	who := heroEn(h.Race, h.Class)
	if it := h.Equip[game.EqWeapon]; it != nil {
		if d, ok := content.Get().Base(it.Base); ok {
			who += " wielding a " + strings.ToLower(d.Name.En)
		}
	}
	t := ""
	switch e.Kind {
	case game.EvBossDown, game.EvDeepLord, game.EvAbyssLord:
		t = fmt.Sprintf("In a dark crypt a victorious %s stands over the slain %s, dust and torch light.", who, foeEn(e.Arg))
	case game.EvVictoryRun:
		t = fmt.Sprintf("A %s has defeated the final enemy, %s, and stands exhausted in the first light of dawn.", who, foeEn(e.Arg2))
	case game.EvNemesisDown:
		foe := "scarred old enemy"
		if n := g.S.World.Nemesis; n != nil {
			foe = "scarred " + foeEn(n.Enemy)
		}
		t = fmt.Sprintf("A %s has finally beaten a %s, the arch enemy, after a long duel.", who, foe)
	case game.EvDuelWon:
		t = fmt.Sprintf("A %s wins a duel against a pale revenant hero who crumbles into white salt.", who)
	case game.EvFind:
		it, ok := game.ItemOfKey(e.Arg)
		d, ok2 := content.Get().Base(it.Base)
		if !ok || !ok2 || it.Uniq == "" {
			return "", false
		}
		t = fmt.Sprintf("A %s lifts a radiant legendary %s out of an old chest, the light of the treasure on the face.", heroEn(h.Race, h.Class), strings.ToLower(d.Name.En))
	case game.EvPalDead:
		t = fmt.Sprintf("A %s kneels beside a fallen companion after a battle, quiet grief.", who)
	default:
		return "", false
	}
	when := "by day"
	if g.Night() {
		when = "by night"
	}
	return t + " " + [...]string{"Autumn", "Winter", "Spring", "Summer"}[int(g.Season())&3] + ", " + when + "." + eventStyle, true
}

// DeathPicture: Beschreibung zum Tod des Helden.
func DeathPicture(r game.Report) string {
	return fmt.Sprintf("The last stand of a %s: the fallen hero lies in the grass at dusk, the hand lets go of the weapon, ravens circle above a lonely grave marker.", heroEn(r.Race, r.Class)) + eventStyle
}

// EventPrompt lässt das Sprachmodell die Szene ausschmücken; pic ist die
// Beschreibung, die sonst allein gilt.
func EventPrompt(g *game.Game, pic string) Prompt {
	return Prompt{System: "You write one image description for a painter, in English, two sentences, at most 60 words. Keep every fact of the scene, add light, weather, posture and place. No names, no text in the picture, no gore. Answer only with the description.",
		User: "Scene: " + strings.TrimSuffix(pic, eventStyle) + "\nFacts from the game:\n" + worldFacts(g) + lifeFacts(g, 3), Tokens: 160, Limit: 600}
}

// EventStyled hängt den Malstil an eine Beschreibung.
func EventStyled(s string) string { return strings.TrimSpace(s) + eventStyle }

// momentScene: fest gemalte Szene, wenn der Augenblick kein eigenes Bild hat.
func momentScene(e game.Entry) string {
	switch e.Kind {
	case game.EvBossDown, game.EvDeepLord, game.EvAbyssLord, game.EvVictoryRun, game.EvDuelWon:
		return "sieg"
	case game.EvNemesisDown:
		return "erzfeind"
	case game.EvFind:
		if it, ok := game.ItemOfKey(e.Arg); ok && it.Uniq != "" {
			return "mythisch"
		}
	}
	return ""
}

// deathScene: feste Szene zum Ende eines Laufs.
func deathScene(r game.Report) string {
	switch r.End {
	case game.EndDeath:
		return "tod"
	case game.EndVictory:
		return "sieg"
	}
	return ""
}

// eventPic: eigenes Bild als Zeilen, sonst die feste Szene, nil = keins.
func eventPic(key, scene string, st sty) []string {
	a := Art{ID: "eigen/" + key, Cols: eventCols, Rows: eventRows}
	if !paint.Has(a.ID) {
		if a.ID = "e/" + scene; !paint.Has("szene/e_" + scene) {
			return nil
		}
	}
	return a.lines(st.base)
}

// lifePic: das jüngste Bild bis zum Augenblick sel; any: das Leben hat welche.
func lifePic(h *game.Hero, sel int, st sty) (pic []string, any bool) {
	for i := len(h.Life) - 1; i >= 0; i-- {
		key, scene := EventPicKey(h.Run, h.Life[i]), momentScene(h.Life[i])
		if !paint.Has("eigen/"+key) && !paint.Has("szene/e_"+scene) {
			continue
		}
		any = true
		if i <= sel {
			return eventPic(key, scene, st), true
		}
	}
	return nil, any
}
