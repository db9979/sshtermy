package i18n

// Deimelis: Orte, Häuser und Leute auf der Straße.
var enRPGOrt = map[string]string{
	"In eine fremde Kiste gegriffen: +%s Salz, und der Ort redet darüber.": "Reached into somebody else's chest: +%s salt, and the whole place is talking about it.",
	"draußen": "outside",
	"schläft": "asleep",
	"hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Ziffer: zur Person gehen · Esc oder Tür: auf die Straße":           "hjkl walk · walk up to a person or Enter: talk · digit: go to that person · Esc or door: back to the street",
	"hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · Tür: eintreten · Ziffer: zur Person gehen · Esc oder Rand: hinaus": "hjkl walk · walk up to a person or Enter: talk · door: go in · digit: go to that person · Esc or edge: leave",
}

func init() {
	for k, v := range enRPGOrt {
		en[k] = v
	}
}
