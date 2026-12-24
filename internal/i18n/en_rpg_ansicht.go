package i18n

func init() {
	for de, e := range map[string]string{
		"Ansicht: Zeichen in wenigen Farben oder gemalte Bilder": "view: tiles in a few colors or painted pictures",
		"Ansicht: gemalte Bilder. V schaltet zurück.":            "View: painted pictures. V switches back.",
		"Ansicht: Zeichen. V schaltet zurück.":                   "View: tiles. V switches back.",
	} {
		en[de] = e
	}
}
