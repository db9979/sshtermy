package view

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// NextKind: womit es nach dem Ende eines Laufs weitergeht.
type NextKind int

const (
	NextNew   NextKind = iota // neues Spiel in einer neuen Welt
	NextHere                  // neuer Held in dieser Welt
	NextOther                 // eine andere Welt weiterspielen
)

// Next: Auswahl nach dem Ende eines Laufs und beim Öffnen einer Welt ohne
// Held.
type Next struct {
	Sel   int
	List  []NextKind
	World string // Seed der Welt, in der es zu Ende ging
	Grave string // dort liegt noch die Ausrüstung dieses Helden
}

// NewNext: Auswahl für die Welt g; others: es gibt noch andere Welten.
func NewNext(g *game.Game, others, english bool) *Next {
	n := &Next{List: []NextKind{NextNew, NextHere}, World: g.S.Seed.Text(english)}
	if others {
		n.List = append(n.List, NextOther)
	}
	for _, gr := range g.S.World.Graves {
		if gr.Salt > 0 || len(gr.Items) > 0 {
			n.Grave = gr.Name
		}
	}
	return n
}

// nextCard: Bild, Taste, Titel und Beschreibung einer Wahl.
func (n Next) nextCard(k NextKind) (pic, key, title, text string) {
	switch k {
	case NextHere:
		text = fmt.Sprintf(i18n.T("Die Welt %s bleibt, wie sie ist. Du wählst nur Geschichte und Held neu."), n.World)
		if n.Grave != "" {
			text += " " + fmt.Sprintf(i18n.T("Das Grab von %s mit der Ausrüstung liegt noch dort."), n.Grave)
		}
		return "t/x_grab", "h", i18n.T("Neuer Held, gleiche Welt"), text
	case NextOther:
		return "t/v_steinkreis", "W", i18n.T("Andere Welt"), i18n.T("Eine deiner übrigen Welten dort weiterspielen, wo du sie verlassen hast.")
	}
	return "t/x_titel", "n", i18n.T("Neues Spiel"), i18n.T("Neue Welt, neue Geschichte, neuer Held. Die bisherige Welt bleibt unter „Welten“ erhalten.")
}

// nextGap: Abstand zwischen den Karten.
const nextGap = 3

// RenderNext: die Wahlen als Karten nebeneinander, bei wenig Platz
// untereinander.
func RenderNext(c Next, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	iw := roomW(w, 132)
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("←→ wählen · Enter weiter · H Hallen"), iw)...)
	lines := []string{st.text.Render(ansi.Truncate(i18n.T("Der Lauf ist zu Ende. Wie soll es weitergehen?"), iw, "…")), ""}
	room := h - 2 - len(foot) - len(lines)

	cw := (iw - (len(c.List)-1)*nextGap) / len(c.List)
	if cw >= 28 && room >= 9 {
		cols := make([][]string, len(c.List))
		tall := 0
		for i, k := range c.List {
			_, key, title, text := c.nextCard(k)
			mark, style := "  ", st.text
			if i == c.Sel {
				mark, style = "▶ ", st.gold
			}
			head := st.pick(i == c.Sel, style.Render(mark+title)+"  "+st.key.Render(key), cw, NoTab, i)
			cols[i] = []string{head, ""}
			for _, l := range wrap(text, cw) {
				cols[i] = append(cols[i], o.pick(st.text.Render(padCell(l, cw)), NoTab, i))
			}
			tall = max(tall, len(cols[i]))
		}
		if rows := sceneRows(cw); rows >= 6 && tall+rows+1 <= room {
			for i, k := range c.List {
				id, _, _, _ := c.nextCard(k)
				pic := Art{ID: id, Cols: cw, Rows: rows, Pale: i != c.Sel}.lines(st.base)
				if pic == nil {
					break
				}
				for j := range pic {
					pic[j] = o.pick(pic[j], NoTab, i)
				}
				cols[i] = append(append(pic, ""), cols[i]...)
			}
		}
		body := cols[0]
		for _, x := range cols[1:] {
			body = joinH(body, x, nextGap)
		}
		lines = append(lines, body...)
	} else {
		for i, k := range c.List {
			_, key, title, text := c.nextCard(k)
			mark, style := "  ", st.text
			if i == c.Sel {
				mark, style = "▶ ", st.gold
			}
			lines = append(lines, st.pick(i == c.Sel, style.Render(mark+title)+"  "+st.key.Render(key), iw, NoTab, i))
			if i == c.Sel && room >= 8 {
				for _, l := range wrap(text, max(8, iw-2)) {
					lines = append(lines, "  "+st.muted.Render(l))
				}
			}
		}
	}
	return fit(center(frame(append(lines, foot...), iw, i18n.T("Wie weiter? · Deimelis"), st, o), iw, w, h), w, h)
}
