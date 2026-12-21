package ui

// Ruhige Fenster mit Reitern: Beim Wechsel des Reiters (Einstellungen in der
// Befehlspalette, F1-Hilfe) oder beim Tippen eines Suchtexts änderte sich die
// Höhe des Fensters. overlay setzt es mittig, also sprang der Rahmen bei
// jedem Wechsel hoch und runter. Jetzt bleibt das Fenster stehen, solange es
// offen ist: die Oberkante bleibt, wo sie beim Öffnen war, und die Höhe
// wächst höchstens (auf die des höchsten Reiters). Nur der Inhalt wechselt.

// steadyBox: gemerkte Lage und Höhe des offenen Popups.
type steadyBox struct {
	seq  uint64 // a.popSeq beim Merken: anderes Popup = neu anfangen
	w, h int    // Fenstergröße beim Merken
	sub  string // Teil des Popups (Untermenü der Palette); eigene Höhe
	minH int    // größte bisher gezeigte Außenhöhe in sub
	y    int    // gemerkte Oberkante, -1 = noch keine
	used bool   // dieses Bild hat steadyMinH aufgerufen (overlay hält y)
}

// steadyMinH: kleinste Außenhöhe fürs offene Popup im Teil sub (0 = noch
// unbekannt). Ein anderes Popup oder eine neue Fenstergröße fängt neu an.
func (a *App) steadyMinH(sub string) int {
	st := &a.steady
	if st.seq != a.popSeq || st.w != a.w || st.h != a.h {
		*st = steadyBox{seq: a.popSeq, w: a.w, h: a.h, sub: sub, y: -1}
	}
	if st.sub != sub {
		st.sub, st.minH = sub, 0
	}
	st.used = true
	return st.minH
}

// steadyNote merkt sich die gezeigte Höhe; kleiner wird das Fenster nicht.
func (a *App) steadyNote(h int) {
	a.steady.minH = max(a.steady.minH, h)
}

// steadyY: Oberkante fürs Popup der Höhe bh. Beim ersten Bild mittig (y),
// danach bleibt sie stehen; nur wenn das Fenster unten nicht mehr passt,
// rückt sie nach oben.
func (a *App) steadyY(y, bh int) int {
	st := &a.steady
	if !st.used {
		return y
	}
	st.used = false
	if st.y >= 0 {
		y = st.y
	}
	y = max(0, min(y, a.h-bh))
	st.y = y
	return y
}
