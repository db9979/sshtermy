package i18n

// Deimelis: Orte, Häuser und Leute auf der Straße.
var enRPGOrt = map[string]string{
	"In eine fremde Kiste gegriffen: +%s Salz, und der Ort redet darüber.": "Reached into somebody else's chest: +%s salt, and the whole place is talking about it.",
	"draußen":     "outside",
	"Ebene %d/%d": "Level %d/%d",
	"schläft":     "asleep",
	"@ Du  < zurück  > weiter  □ Truhe  ● Feind": "@ You  < back  > onward  □ Chest  ● Foe",
	"Karte · o":                            "Map · o",
	"Tropfsteinhöhle":                      "Dripstone Cave",
	"Alter Stollen":                        "Old Mine",
	"Kellergewölbe":                        "Cellar Vaults",
	"Eisgruft":                             "Ice Crypt",
	"Glutgrube":                            "Ember Pit",
	"Zwergenhalle":                         "Dwarven Hall",
	"Versunkene Gruft":                     "Sunken Crypt",
	"Beinhaus":                             "Ossuary",
	"Alte Gruft":                           "Old Crypt",
	"Wasser tropft, Pilze leuchten.":       "Water drips, mushrooms glow.",
	"Balken ächzen über leeren Loren.":     "Beams groan above empty carts.",
	"Backstein, Fässer und faules Wasser.": "Brick, barrels and foul water.",
	"Unter dem Eis liegt jemand.":          "Somebody lies beneath the ice.",
	"Der Fels glüht noch immer.":           "The rock is still glowing.",
	"Säulen aus einer besseren Zeit.":      "Pillars from a better age.",
	"Das Moor holt sich die Kammern.":      "The bog is reclaiming the chambers.",
	"Die Wände haben Gesichter.":           "The walls have faces.",
	"Kalter Stein, alte Namen.":            "Cold stone, old names.",
	"hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Ziffer: zur Person gehen · Esc oder Tür: auf die Straße":           "hjkl walk · walk up to a person or Enter: talk · digit: go to that person · Esc or door: back to the street",
	"hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Tür: eintreten · Ziffer: zur Person gehen · Esc oder Rand: hinaus": "hjkl walk · walk up to a person or Enter: talk · door: go in · digit: go to that person · Esc or edge: leave",
}

func init() {
	for k, v := range enRPGOrt {
		en[k] = v
	}
}
