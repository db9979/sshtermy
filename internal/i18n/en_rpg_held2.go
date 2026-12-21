package i18n

func init() {
	for de, e := range map[string]string{
		"Heldenbogen, Attributpunkte ausgeben": "hero sheet, spend attribute points",
		"Talente lernen":                       "learn talents",
		"Proben: W20 plus Bonus gegen eine Schwierigkeit. Die Chance steht vorher da, eine 20 gelingt immer, eine 1 nie.": "Checks: d20 plus bonus against a difficulty. The chance is shown first; a 20 always succeeds, a 1 never.",
		"Dörfer und Städte: ausruhen, Lebenspunkte voll. Neue Orte bringen Erfahrung.":                                    "Villages and towns: rest, hit points full. New places grant experience.",
	} {
		en[de] = e
	}
}
