package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Werkstatt des Editors: eigene Figuren und Gegenstände.

// Reiter-Kennungen der Werkstatt für die Maus: Zeilen links, Angaben rechts.
const (
	ShopTab      = 5
	ShopFieldTab = 6
)

func tintName(t string) string {
	switch t {
	case "rot":
		return i18n.T("rot")
	case "gold":
		return i18n.T("golden")
	case "gruen":
		return i18n.T("grün")
	case "blau":
		return i18n.T("blau")
	case "violett":
		return i18n.T("violett")
	case "bleich":
		return i18n.T("bleich")
	case "dunkel":
		return i18n.T("dunkel")
	}
	return i18n.T("wie die Vorlage")
}

func homeName(h string) string {
	if b, ok := game.BiomeOfKey(h); ok {
		return BiomeName(b)
	}
	if h == "gruft" {
		return i18n.T("Gewölbe")
	}
	return i18n.T("keine weitere")
}

func shopLabel(e *adventure.Editor, f adventure.ShopField) string {
	_, r := e.ShopRow(e.Shop.Row)
	switch f.ID {
	case adventure.ShopName:
		return i18n.T("Name")
	case adventure.ShopText:
		return i18n.T("Text")
	case adventure.ShopLike:
		if r != nil {
			return i18n.T("Art")
		}
		return i18n.T("Gestalt")
	case adventure.ShopTint:
		return i18n.T("Farbe")
	case adventure.ShopRank:
		return i18n.T("Rang")
	case adventure.ShopLevel:
		return i18n.T("Stufe")
	case adventure.ShopRole:
		return i18n.T("Kampfart")
	case adventure.ShopElement:
		return i18n.T("Element")
	case adventure.ShopCond:
		return i18n.T("Treffer")
	case adventure.ShopHome:
		return fmt.Sprintf(i18n.T("Heimat %d"), f.Opt+1)
	case adventure.ShopNight:
		return i18n.T("Zeit")
	case adventure.ShopEffect:
		return fmt.Sprintf(i18n.T("Wirkung %d"), f.Opt+1)
	}
	return i18n.T("Zu finden")
}

func shopValue(e *adventure.Editor, f adventure.ShopField) string {
	b, r := e.ShopRow(e.Shop.Row)
	if r != nil {
		return relicValue(e, r, f)
	}
	switch f.ID {
	case adventure.ShopName:
		return b.Name
	case adventure.ShopText:
		return b.Lore
	case adventure.ShopLike:
		return EnemyName(b.Like)
	case adventure.ShopTint:
		return tintName(b.Tint)
	case adventure.ShopRank:
		if b.Final {
			return i18n.T("Endgegner einer Geschichte")
		}
		return i18n.T("gewöhnlich")
	case adventure.ShopLevel:
		return fmt.Sprint(b.Level)
	case adventure.ShopRole:
		if n := roleName(b.Role); n != "" {
			return n
		}
		return i18n.T("ohne Besonderheit")
	case adventure.ShopElement:
		if b.Element == "" {
			return i18n.T("keines")
		}
		return elementName(b.Element)
	case adventure.ShopCond:
		if b.Cond == "" {
			return i18n.T("nur Schaden")
		}
		return i18n.T("Schaden und ") + CondName(b.Cond)
	case adventure.ShopNight:
		if b.Night {
			return i18n.T("nur nachts unterwegs")
		}
		return i18n.T("Tag und Nacht unterwegs")
	}
	if f.Opt < len(b.Homes) {
		return homeName(b.Homes[f.Opt])
	}
	return homeName("")
}

func relicValue(e *adventure.Editor, r *adventure.Relic, f adventure.ShopField) string {
	switch f.ID {
	case adventure.ShopName:
		return r.Name
	case adventure.ShopText:
		return r.Desc
	case adventure.ShopLike:
		base, _ := content.Get().Base(r.Base)
		return base.Name.S()
	case adventure.ShopTint:
		return tintName(r.Tint)
	case adventure.ShopLevel:
		return fmt.Sprint(r.Level)
	case adventure.ShopEffect:
		if f.Opt < len(r.Effects) {
			_, worth := content.RelicChoice(r.Base, r.Level)
			return effectText(r.Effects[f.Opt], worth[r.Effects[f.Opt]])
		}
		return i18n.T("keine")
	}
	if n := giftStep(e, r.Ref); n > 0 {
		return fmt.Sprintf(i18n.T("Dank für Schritt %d der Geschichte"), n)
	}
	if r.At == (world.Point{}) {
		return i18n.T("überall, als seltene Beute")
	}
	if i := e.W.PlaceAt(r.At.X, r.At.Y); i >= 0 {
		return i18n.T("beim Herrn der Gruft ") + e.W.Places[i].Name
	}
	return i18n.T("Gruft fehlt")
}

// giftStep: Schritt der Geschichte, der diesen Gegenstand verschenkt (0: keiner).
func giftStep(e *adventure.Editor, ref string) int {
	if e.A.Story == nil {
		return 0
	}
	return slices.IndexFunc(e.A.Story.Steps, func(p adventure.Step) bool { return p.Gift == ref }) + 1
}

// ownName: Name zur Zeile n der Werkstatt (ab 1).
func ownName(e *adventure.Editor, n int) string {
	switch b, r := e.ShopRow(n - 1); {
	case b != nil:
		return b.Name
	case r != nil:
		return r.Name
	}
	return ""
}

// renderShop: links alles Eigene, rechts die Angaben mit Bild und Werten.
func renderShop(e *adventure.Editor, w, h int, st sty, o Options) string {
	keys := i18n.T("↑↓ wählen · Tab Seite wechseln · ←→ ändern · Enter schreiben · n neue Figur · g neuer Gegenstand · c kopieren · x entfernen · z zurück · y wieder vor · Esc zur Karte")
	full := st.keyRows(st.muted, keys, w-2)
	if e.Field != adventure.NoField {
		keys = i18n.T("Enter übernehmen · Esc abbrechen")
	}
	foot := st.keyRows(st.muted, keys, w-2)
	for len(foot) < len(full) {
		foot = append(foot, "")
	}
	bh := h - len(foot)
	lw := min(44, w*2/5)
	rw := w - lw - 1
	title := i18n.T("Werkstatt")
	if e.Dirty {
		title += " *"
	}
	left := frame(steady(shopList(e, lw-4, bh-2, st, o), nil, bh-2), lw-4, title, st, o)
	var body []string
	if e.Field != adventure.NoField {
		body = editField(e, rw-4, st)
	} else {
		body = shopBody(e, rw-4, bh-2, st, o)
	}
	head := i18n.T("Neu")
	switch b, r := e.ShopRow(e.Shop.Row); {
	case b != nil:
		head = fmt.Sprintf(i18n.T("Figur %d von %d"), e.Shop.Row+1, len(e.A.Beasts))
	case r != nil:
		head = fmt.Sprintf(i18n.T("Gegenstand %d von %d"), e.Shop.Row+1-len(e.A.Beasts), len(e.A.Relics))
	}
	lines := joinH(left, frame(steady(body, nil, bh-2), rw-4, head, st, o), 1)
	for _, l := range foot {
		lines = append(lines, " "+l)
	}
	return fit(lines, w, h)
}

func shopList(e *adventure.Editor, w, h int, st sty, o Options) []string {
	var foot []string
	bad := map[int]bool{}
	for _, f := range e.Found {
		if f.Own == 0 {
			continue
		}
		bad[f.Own-1] = true
		if len(foot) < max(3, h/3) {
			foot = append(foot, wrapStyled(st.text, "! "+troubleText(e, f), w)...)
		}
	}
	if len(foot) == 0 {
		foot = wrapStyled(st.muted, i18n.T("Werte und Wirkungen rechnet das Spiel aus. So bleibt jedes Abenteuer fair."), w)
	}
	at := 0
	section := func(name string, n, most int) string {
		return st.accent.Render(name) + st.muted.Render(fmt.Sprintf(i18n.T(" · %d von höchstens %d"), n, most))
	}
	rows := []string{section(i18n.T("Figuren"), len(e.A.Beasts), adventure.MaxBeasts)}
	if len(e.A.Beasts) == 0 {
		rows = append(rows, st.muted.Render("  "+i18n.T("noch keine")))
	}
	for i := range e.ShopRows() {
		b, r := e.ShopRow(i)
		if i == len(e.A.Beasts) {
			rows = append(rows, "", section(i18n.T("Gegenstände"), len(e.A.Relics), adventure.MaxRelics))
		}
		name, lvl := "", 0
		if b != nil {
			name, lvl = b.Name, b.Level
			if b.Final {
				name = "◆ " + name
			}
		} else {
			name, lvl = r.Name, r.Level
		}
		mark, style := "  ", st.text
		if bad[i] {
			style, name = st.danger, "! "+name
		}
		if i == e.Shop.Row {
			mark, at = "▶ ", len(rows)
			if o.Plain {
				mark = "> "
			}
			if !bad[i] {
				style = st.gold
			}
		}
		tail := fmt.Sprintf(i18n.T("Stufe %d"), lvl)
		room := max(1, w-3-ansi.StringWidth(tail))
		rows = append(rows, st.pick(i == e.Shop.Row, mark+style.Render(padCell(ansi.Truncate(name, room, "…"), room))+" "+st.muted.Render(tail), w, ShopTab, i))
	}
	if len(e.A.Relics) == 0 {
		rows = append(rows, "", section(i18n.T("Gegenstände"), 0, adventure.MaxRelics), st.muted.Render("  "+i18n.T("noch keine")))
	}
	room := max(1, h-len(foot)-1)
	rows = window(rows, at, room)
	for len(rows) < room+1 {
		rows = append(rows, "")
	}
	return append(rows, foot...)
}

// shopStats: was das Spiel aus den Angaben macht.
func shopStats(e *adventure.Editor, w int, st sty) []string {
	b, r := e.ShopRow(e.Shop.Row)
	if r != nil {
		s := i18n.T("Einzigartig, nur einmal im Abenteuer. ") + fmt.Sprintf(i18n.T("Tragbar ab Stufe %d."), r.Level)
		if base, _ := content.Get().Base(r.Base); base.Die > 0 {
			s = fmt.Sprintf(i18n.T("Schaden %dW%d. "), base.N, base.Die) + s
		}
		return wrapStyled(st.muted, s, w)
	}
	x := b.Enemy()
	reach := i18n.T("Nahkampf")
	if x.Range > 1 {
		reach = fmt.Sprintf(i18n.T("schießt bis zu %d Felder weit"), x.Range)
	}
	out := wrapStyled(st.text, fmt.Sprintf(i18n.T("Leben %d · Rüstung %d · Treffer %s · Schaden %s"), x.HP, x.AC, signed(x.Hit), diceText(x.Dmg))+" · "+reach, w)
	var more []string
	if len(x.Vuln) > 0 {
		more = append(more, i18n.T("anfällig für ")+elements(x.Vuln))
	}
	if len(x.Resist) > 0 {
		more = append(more, i18n.T("widersteht ")+elements(x.Resist))
	}
	if x.Telegraph != nil {
		more = append(more, fmt.Sprintf(i18n.T("Holt aus: %s"), x.Telegraph.Name.S()))
	}
	if len(more) > 0 {
		out = append(out, wrapStyled(st.muted, strings.Join(more, " · "), w)...)
	}
	if s := roleText(b.Role); s != "" {
		out = append(out, wrapStyled(st.accent, roleName(b.Role)+": "+s, w)...)
	}
	return out
}

// shopSizes: hier darf das Bild größer werden als sonst.
var shopSizes = [][2]int{{76, 38}, {60, 30}}

func shopArt(e *adventure.Editor, w, room int, st sty) []string {
	b, r := e.ShopRow(e.Shop.Row)
	a := Art{}
	if b != nil {
		a.ID = content.Tinted(b.Like, b.Tint)
	} else {
		a.ID, a.Mark = content.Tinted("i/"+r.Base, r.Tint), content.Mark{Rar: content.RarUnique}
	}
	return a.huge(w, room, st)
}

// huge: so groß wie der Platz erlaubt, auch über die üblichen Größen hinaus.
func (a Art) huge(w, room int, st sty) []string {
	for _, s := range shopSizes {
		if a.Cols, a.Rows = s[0], s[1]; s[0] <= w && s[1] <= room {
			if l := a.lines(st.base); l != nil {
				return l
			}
		}
	}
	return a.large(w, room, st.base, func() []string {
		if w < SpriteCols || room < SpriteRows {
			return nil
		}
		return spriteLines(a.ID, st.base)
	})
}

func shopBody(e *adventure.Editor, w, h int, st sty, o Options) []string {
	if e.ShopRows() == 0 {
		out := wrapStyled(st.text, i18n.T("Bau eigene Gegner, Endgegner und Gegenstände für dein Abenteuer: Du wählst Gestalt, Farbe, Stufe und Kampfart, das Spiel sorgt für faire Werte."), w)
		out = append(out, "")
		return append(out, st.keyRows(st.muted, i18n.T("n neue Figur · g neuer Gegenstand"), w)...)
	}
	const need = 44 // so breit sind die Angaben mindestens
	room := max(1, h-1)
	var art []string
	fw := w
	if aw := w - need - 2; aw >= SpriteCols {
		if art = shopArt(e, aw, room, st); art != nil {
			fw = w - ansi.StringWidth(art[0]) - 2
		}
	}
	const lw = 11
	var out []string
	at := 0
	for i, f := range e.ShopFields() {
		on := e.Shop.Right && i == e.Shop.Field
		val, style := shopValue(e, f), st.text
		if val == "" {
			val, style = i18n.T("leer, Enter schreibt"), st.muted
		}
		mark := "  "
		if i == e.Shop.Field {
			mark, at = "▶ ", len(out)
			if o.Plain {
				mark = "> "
			}
		}
		if on {
			style = st.gold
			if !f.Typed() {
				if o.Plain {
					val = "< " + val + " >"
				} else {
					val = "◂ " + val + " ▸"
				}
			}
		}
		for k, l := range wrap(val, max(8, fw-lw-2)) {
			label := ""
			if k == 0 {
				label = shopLabel(e, f)
			} else {
				mark = "  "
			}
			out = append(out, st.pick(on, mark+st.muted.Render(padCell(label, lw))+style.Render(l), fw, ShopFieldTab, i))
		}
	}
	stats := append([]string{"", st.accent.Render(i18n.T("Das macht das Spiel daraus"))}, shopStats(e, fw, st)...)
	out = append(window(out, at, max(1, h-len(stats))), stats...)
	if art != nil {
		for i := range max(len(out), len(art)) {
			l := ""
			if i < len(out) {
				l = out[i]
			} else {
				out = append(out, "")
			}
			if i < len(art) {
				l = padCell(l, fw+2) + art[i]
			}
			out[i] = l
		}
	}
	return out
}
