package figure

// Leute in den Orten (p/…, Kennung der Rolle), Gefährten (c/…) und Wild.
var folk = map[string]maker{
	"p/wirt":      hum(build{h: 0.99, w: 1.25, skin: flesh, eye: "#5a4030", hair: "#5a3a22", beard: "#5a3a22", torso: "tunika", c1: m("#b8a888", cloth), c2: m("#7a5a3c", cloth), trim: hide, legs: brownC, boots: bootsD, belt: pm(m("#d8d0bc", cloth))}),
	"p/schmied":   hum(build{h: 1.02, w: 1.25, limb: 1.25, skin: m("#c08a68", skin), eye: "#4a3a2a", beard: "#2c2420", torso: "leder", c1: m("#5a3c26", leather), c2: m("#6a625c", cloth), trim: iron, legs: m("#3e3a3a", cloth), boots: bootsD, gloves: pm(hide), belt: pm(hide), weapon: "hammer"}),
	"p/kraemer":   hum(build{h: 0.95, skin: flesh, eye: "#3f6a4a", hair: "#a8602c", long: true, torso: "robe", c1: m("#3f6a5a", cloth), c2: m("#c8a868", cloth), trim: gold, legs: brownC, boots: bootsD, belt: pm(gold)}),
	"p/priester":  hum(build{h: 0.98, skin: m("#e8c4a8", skin), eye: "#5a6a8a", hair: "#d8c8a0", long: true, torso: "robe", c1: m("#e0dccf", cloth), c2: m("#8aa8c0", cloth), trim: gold, legs: m("#b8b2a0", cloth), boots: hide, belt: pm(gold), hat: "stirnreif"}),
	"p/wache":     hum(build{h: 1.04, w: 1.08, skin: flesh, eye: "#4a4a5a", torso: "kette", c1: m("#8a8f98", mail), c2: m("#5a6a3c", cloth), trim: iron, legs: m("#4a4034", cloth), boots: bootsD, gloves: pm(hide), belt: pm(hide), hat: "helm", hatC: steel, weapon: "speer", off: "rundschild"}),
	"p/bauer":     hum(build{h: 0.97, w: 1.05, skin: m("#cf9a78", skin), eye: "#5a4a2a", hair: "#8a6a3c", long: true, torso: "tunika", c1: m("#8a7a4c", cloth), c2: m("#6a4a34", cloth), trim: hide, legs: m("#6a5a44", cloth), boots: bootsD, belt: pm(hide), weapon: "sense"}),
	"p/barde":     hum(build{skin: flesh, eye: "#3a6a8a", hair: "#3a2a1c", torso: "tunika", c1: m("#9a3a3c", cloth), c2: m("#4a3a6a", cloth), trim: gold, legs: m("#4a3a6a", cloth), boots: hide, cape: pm(m("#3f6a8a", cloth)), belt: pm(gold), hat: "federhut", hatC: m("#3f5a7a", cloth)}),
	"p/gelehrter": hum(build{h: 0.96, hunch: 0.35, skin: m("#d8b498", skin), eye: "#4a4a4a", beard: "#d8d4cc", hair: "#d8d4cc", torso: "robe", c1: m("#4a4a62", cloth), c2: m("#7a6a4a", cloth), trim: gold, legs: blackC, boots: bootsD, belt: pm(hide), off: "zauberbuch"}),
	"p/lehrerin":  hum(build{h: 1.0, skin: m("#d8ac8c", skin), eye: "#7a5ac0", hair: "#2a2230", long: true, torso: "robe", c1: m("#4a3a7a", cloth), c2: m("#a890c8", cloth), trim: gold, legs: blackC, boots: bootsD, belt: pm(gold), hat: "spitzhut", hatC: m("#4a3a7a", cloth), weapon: "sternenstab"}),
	"p/hehler":    hum(build{h: 0.95, w: 0.92, hunch: 0.3, skin: pale, eye: "#8a7a3a", torso: "leder", c1: m("#34303a", leather), c2: m("#4a3a3a", cloth), trim: iron, legs: blackC, boots: bootsD, gloves: pm(dark), cape: pm(m("#26242e", cloth)), belt: pm(hide), hat: "kapuze", hatC: m("#2c2a34", cloth)}),

	"c/schild": hum(build{h: 1.04, w: 1.12, skin: flesh, eye: "#4a6a8a", hair: "#a86a34", long: true, torso: "kette", c1: m("#8a8f98", mail), c2: m("#7a3a2c", cloth), trim: gold, legs: m("#4a4034", cloth), boots: iron, gloves: pm(iron), pauld: pm(steel), belt: pm(hide), weapon: "schwert", off: "turmschild"}),
	"c/jaeger": hum(build{skin: flesh, eye: "#3f7a4a", hair: "#6a4a2c", beard: "#6a4a2c", torso: "leder", c1: m("#5a5a34", leather), c2: m("#6a5a3c", cloth), trim: hide, legs: brownC, boots: hide, gloves: pm(hide), cape: pm(m("#3a4a2c", cloth)), belt: pm(hide), weapon: "langbogen"}),
	"c/heiler": hum(build{h: 0.97, skin: m("#c89878", skin), eye: "#4a7a5a", hair: "#3a2a24", long: true, torso: "robe", c1: m("#c8c4b0", cloth), c2: m("#5a8a6a", cloth), trim: gold, legs: brownC, boots: hide, belt: pm(hide), weapon: "stab"}),
	"c/dieb":   hum(build{h: 0.94, w: 0.93, skin: flesh, eye: "#6a8a3a", torso: "leder", c1: m("#3a3440", leather), c2: m("#6a2f3a", cloth), trim: iron, legs: blackC, boots: dark, gloves: pm(dark), belt: pm(hide), hat: "kapuze", hatC: m("#3a3440", cloth), weapon: "kurz"}),
	"c/funke":  hum(build{h: 0.90, head: 1.1, skin: flesh, eye: "#e08030", eyeGlow: true, hair: "#d8602c", torso: "robe", c1: m("#8a3a24", cloth), c2: m("#d8a04a", cloth), trim: gold, legs: brownC, boots: hide, belt: pm(gold), weapon: "stab"}),
	"c/hund":   qua(beast{l: 0.60, h: 0.56, girth: 0.165, leg: 0.044, c: m("#7a5a3c", fur), belly: m("#d0b890", fur), head: 0.155, snout: 0.13, ears: 0.11, tail: 0.50, bushy: 0.055, eye: "#3a2a1a"}),
	"reh":      func(p Pose) *model { return deer(p) },
	"hase":     qua(beast{l: 0.26, h: 0.20, girth: 0.105, leg: 0.026, c: m("#8a745c", fur), belly: m("#d8ccb8", fur), head: 0.085, snout: 0.03, ears: 0.24, tail: 0.06, bushy: 0.045, eye: "#20140c"}),
}
