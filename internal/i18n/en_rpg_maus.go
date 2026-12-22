package i18n

// Deimelis: Maus
func init() {
	for de, e := range map[string]string{
		"In Fenstern wählt ein Klick eine Zeile, ein Klick auf die gewählte wirkt wie Enter. Das Mausrad blättert, ein Rechtsklick geht zurück. Klick auf dich selbst: eintreten, Treppe nehmen oder warten.": "In windows a click selects a row, a click on the selected row works like Enter. The mouse wheel scrolls, a right click goes back. Click on yourself: enter, take the stairs or wait.",
	} {
		en[de] = e
	}
}
