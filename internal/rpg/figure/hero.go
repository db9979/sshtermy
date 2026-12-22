package figure

import "github.com/db9979/sshtermy/internal/rpg/content"

// Helden: Volk, Kleidung der Klasse und die getragene Ausrüstung.

var heroWeapon = map[string]string{
	"dolch": "kurz", "sichel": "sichel", "kurzschwert": "kurz", "speer": "speer", "knueppel": "keule",
	"langschwert": "schwert", "streitaxt": "axt", "kriegshammer": "hammer", "morgenstern": "stern", "saebel": "saebel",
	"rapier": "degen", "bastardschwert": "schwert", "flegel": "flegel", "hellebarde": "hellebarde", "zweihaender": "gross",
	"grossaxt": "grossaxt", "kriegssense": "sense", "kampfstab": "stab", "runenstab": "runenstab", "sternenstab": "sternenstab",
	"schleuder": "schleuder", "kurzbogen": "bogen", "langbogen": "langbogen", "armbrust": "armbrust", "kompositbogen": "komposit",
}

var raceBuild = map[string]build{
	"mensch":       {skin: m("#e3b491", skin), eye: "#4a6a9a", hair: "#6b4426"},
	"zwerg":        {h: 0.94, w: 1.25, limb: 1.2, short: 0.35, skin: m("#dda583", skin), eye: "#4a3a2a", hair: "#a8562a", beard: "#a8562a", nose: 0.3},
	"elf":          {h: 1.03, w: 0.93, skin: m("#edd2bd", skin), eye: "#3f8a4a", hair: "#e8c766", long: true, ears: 1},
	"kleinvolk":    {h: 0.84, head: 1.15, short: 0.25, skin: m("#e6b490", skin), eye: "#5a3a1c", hair: "#8a5a2c"},
	"drachenblut":  {h: 1.06, w: 1.12, skin: m("#b5402f", scale), eye: "#ffd040", eyeGlow: true, ears: 2, snout: 0.45, tail: pm(m("#b5402f", scale))},
	"hoellenblut":  {skin: m("#a8456a", skin), eye: "#ffe050", eyeGlow: true, ears: 2, hair: "#2a1a2c", tail: pm(m("#a8456a", skin))},
	"orkblut":      {h: 1.06, w: 1.18, limb: 1.15, skin: m("#6f9a4a", warty), eye: "#a02818", ears: 3, hair: "#241c18"},
	"tueftler":     {h: 0.84, head: 1.18, short: 0.30, skin: m("#e8b896", skin), eye: "#3a8a9a", hair: "#e07a3c", nose: 0.45},
	"moorvolk":     {skin: m("#6f8f6a", scale), eye: "#e8e060", eyeGlow: true, ears: 1, hair: "#3a5a3c"},
	"steingeboren": {h: 1.06, w: 1.2, limb: 1.2, skin: m("#8b8f98", stone), eye: "#60d0ff", eyeGlow: true},
	"federvolk":    {w: 0.95, skin: m("#d9bb95", fur), eye: "#e09020", snout: 0.30, hair: "#7a5a3c", wings: pm(m("#8a6a48", fur))},
	"salzgeboren":  {skin: m("#c9d8e2", skin), eye: "#70c8ff", eyeGlow: true, hair: "#f4f8fc"},
}

type dress struct {
	torso        string
	c1, c2, trim mat
	legs, boots  mat
	gloves, cape *mat
	pauld, belt  *mat
	hat          string
	hatC         mat
}

var classDress = map[string]dress{
	"krieger":      {torso: "platte", c1: steel, c2: m("#a83232", cloth), trim: gold, legs: iron, boots: iron, gloves: pm(iron), pauld: pm(steel), cape: pm(m("#7a2430", cloth)), belt: pm(hide)},
	"waldlaeufer":  {torso: "leder", c1: m("#4a7a3e", leather), c2: m("#8a7a50", cloth), trim: gold, legs: m("#5b4a34", cloth), boots: hide, gloves: pm(hide), cape: pm(m("#2f5230", cloth)), belt: pm(hide), hat: "kapuze", hatC: m("#2f5a34", cloth)},
	"schurke":      {torso: "leder", c1: m("#35303f", leather), c2: m("#7a2f3f", cloth), trim: iron, legs: m("#2b2935", cloth), boots: dark, gloves: pm(dark), cape: pm(m("#2a2735", cloth)), belt: pm(hide), hat: "kapuze", hatC: m("#33313d", cloth)},
	"magier":       {torso: "robe", c1: m("#3c52b4", cloth), c2: m("#2a2d62", cloth), trim: gold, legs: m("#2a2d62", cloth), boots: hide, gloves: pm(hide), cape: pm(m("#2f3f8e", cloth)), pauld: pm(m("#8a5a34", leather)), belt: pm(hide), hat: "spitzhut", hatC: m("#3c52b4", cloth)},
	"priester":     {torso: "robe", c1: m("#e4dfd0", cloth), c2: m("#d9b45a", cloth), trim: gold, legs: m("#b8b2a0", cloth), boots: hide, belt: pm(gold)},
	"druide":       {torso: "robe", c1: m("#5d7a45", cloth), c2: m("#8a6b44", cloth), trim: m("#8a6b44", fur), legs: brownC, boots: hide, pauld: pm(m("#7a6248", fur)), belt: pm(hide), hat: "kranz"},
	"barde":        {torso: "tunika", c1: m("#c2543c", cloth), c2: m("#5a3f7a", cloth), trim: gold, legs: m("#5a3f7a", cloth), boots: hide, cape: pm(m("#3f6a8a", cloth)), belt: pm(gold), hat: "federhut", hatC: m("#3f6a8a", cloth)},
	"eidritter":    {torso: "platte", c1: m("#cdd4de", metal), c2: m("#3f6ab0", cloth), trim: gold, legs: steel, boots: steel, gloves: pm(steel), pauld: pm(m("#cdd4de", metal)), cape: pm(m("#2f4f8a", cloth)), belt: pm(gold)},
	"faustmoench":  {torso: "tunika", c1: m("#d9913c", cloth), c2: m("#7a2f2f", cloth), trim: m("#7a2f2f", cloth), legs: m("#7a2f2f", cloth), boots: hide, gloves: pm(m("#e8e0d0", cloth)), belt: pm(m("#7a2f2f", cloth))},
	"paktierer":    {torso: "robe", c1: m("#5a2a6a", cloth), c2: m("#3a2a4a", cloth), trim: m("#a050d0", cloth), legs: blackC, boots: dark, belt: pm(gold), hat: "kapuze", hatC: m("#3a2a4a", cloth)},
	"wildmagier":   {torso: "robe", c1: m("#2f8a8a", cloth), c2: m("#d0566a", cloth), trim: gold, legs: m("#2a3146", cloth), boots: hide, belt: pm(gold)},
	"berserker":    {torso: "nackt", c1: m("#6a5038", fur), trim: gold, legs: m("#5a4030", cloth), boots: m("#6a5038", fur), gloves: pm(hide), pauld: pm(m("#8a7258", fur)), belt: pm(hide)},
	"runenschmied": {torso: "leder", c1: m("#7a5233", leather), c2: m("#6b707d", metal), trim: gold, legs: m("#3a3a42", cloth), boots: iron, gloves: pm(iron), pauld: pm(iron), belt: pm(gold)},
	"klingensturm": {torso: "kette", c1: m("#8a8f98", mail), c2: m("#8a2f3f", cloth), trim: gold, legs: m("#3a3f4a", cloth), boots: dark, gloves: pm(dark), cape: pm(m("#5a2430", cloth)), belt: pm(gold)},
}

func heroBuild(l content.Look) build {
	b, ok := raceBuild[l.Race]
	if !ok {
		b = raceBuild["mensch"]
	}
	d, ok := classDress[l.Class]
	if !ok {
		d = classDress["krieger"]
	}
	b.torso, b.c1, b.c2, b.trim, b.legs, b.boots = d.torso, d.c1, d.c2, d.trim, d.legs, d.boots
	b.gloves, b.cape, b.pauld, b.belt, b.hat, b.hatC = d.gloves, d.cape, d.pauld, d.belt, d.hat, d.hatC
	if l.Worn {
		b.wear(l, d)
	}
	b.mw, b.mo, b.mh = finishOf(l.Marks[content.MarkWeapon]), finishOf(l.Marks[content.MarkOffhand]), finishOf(l.Marks[content.MarkHead])
	hat := func(k string, c mat) {
		b.hat = k
		b.hatC, _, _ = b.mh.or(c, c, c)
	}
	switch l.Head {
	case "lederkappe":
		hat("lederkappe", hide)
	case "kapuze":
		hat("kapuze", m("#4f5a48", cloth))
	case "eisenhelm":
		hat("helm", steel)
	case "visierhelm":
		hat("visier", steel)
	case "stirnreif":
		b.hat = "stirnreif"
	}
	b.weapon, b.off = heroWeapon[l.Weapon], l.Offhand
	return b
}
