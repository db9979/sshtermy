package view

import (
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Mitautor im Editor: Aufträge an die KI, nur aus dem Abenteuer selbst, und
// feste Texte für alle ohne KI. Zurück kommt immer nur Text.

const authorFrame = "Du hilfst beim Schreiben eines Abenteuers für das Rollenspiel „Deimelis“, eine herbe, leise humorvolle Fantasywelt, in der Salz das Geld ist. " +
	"Halte dich an die Angaben. Nenne keine Zahlenwerte, Belohnungen oder Tasten und erfinde keine weiteren Orte. Kein Markdown, keine Anführungszeichen, keine Gedankenstriche. "

// fieldKeys: Tasten bei offenem Textfeld.
func fieldKeys(e *adventure.Editor) string {
	switch {
	case e.Field == adventure.FieldAuthor: // dazu gibt es nichts vorzuschlagen
		return i18n.T("Enter übernehmen · Esc abbrechen")
	case e.Field == adventure.FieldIdea:
		return i18n.T("Enter entwerfen · Esc abbrechen")
	}
	return i18n.T("Enter übernehmen · Tab Vorschlag vom Mitautor · Esc abbrechen")
}

// museLines: Zustand des Mitautors unter dem Textfeld.
func museLines(e *adventure.Editor, w int, st sty) []string {
	m := e.Muse
	switch {
	case e.Field == adventure.FieldAuthor:
		return nil
	case e.Field == adventure.FieldIdea && m.On:
		return wrapStyled(st.muted, i18n.T("Das Spiel baut den Ablauf, passend zu deiner Welt. Der Mitautor schreibt die Texte dazu, du kannst derweil weiterbauen. Die alte Geschichte holt z zurück."), w)
	case e.Field == adventure.FieldIdea:
		return wrapStyled(st.muted, i18n.T("Das Spiel baut den Ablauf, passend zu deiner Welt, mit einfachen Texten zum Weiterschreiben. Die alte Geschichte holt z zurück."), w)
	case m.Busy:
		return wrapStyled(st.accent, i18n.T("Der Mitautor denkt nach …"), w)
	case m.Failed:
		return wrapStyled(st.danger, i18n.T("Dem Mitautor fällt gerade nichts ein. Versuch es später noch einmal."), w)
	case !m.On:
		return wrapStyled(st.muted, i18n.T("Der Mitautor ist noch aus. Tab führt zum Schalter."), w)
	}
	return wrapStyled(st.muted, i18n.T("Gefällt dir ein Vorschlag nicht, bringt Tab den nächsten."), w)
}

func siteName(e *adventure.Editor, at world.Point) (string, world.PlaceKind) {
	if i := e.W.PlaceAt(at.X, at.Y); i >= 0 {
		return e.W.Places[i].Name, e.W.Places[i].Kind
	}
	return "?", world.Ruin
}

// rowFacts: was in Zeile i der Geschichte geschieht, für die KI.
func rowFacts(e *adventure.Editor, s *adventure.Story, i int) string {
	n := len(s.Steps)
	switch {
	case i == n:
		at, _ := siteName(e, s.Final.At)
		return fmt.Sprintf("Finale: Im Turm %s wartet der Endgegner %s.", at, plainFoe(e, s.Final.Boss))
	case i > n:
		return fmt.Sprintf("Ende %d von %d, nach dem Sieg über %s.", i-n, len(s.Endings), plainFoe(e, s.Final.Boss))
	}
	p := s.Steps[i]
	at, kind := siteName(e, p.At)
	switch p.Goal {
	case adventure.GoalLord:
		return fmt.Sprintf("Der Held besiegt den Herrn der Gruft %s (%s).", at, KindName(kind))
	case adventure.GoalHunt:
		return fmt.Sprintf("Der Held erlegt Gegner dieser Art: %s.", plainFoe(e, p.Enemy))
	case adventure.GoalDeliver:
		return fmt.Sprintf("Der Held bringt Salz nach %s (%s).", at, KindName(kind))
	case adventure.GoalChoose:
		return fmt.Sprintf("Der Held muss sich zwischen %d Antworten entscheiden.", len(p.Options))
	}
	return fmt.Sprintf("Der Held reist nach %s (%s).", at, KindName(kind))
}

// plainFoe: Name ohne die Marke eigener Figuren.
func plainFoe(e *adventure.Editor, ref string) string {
	return strings.TrimPrefix(foeName(e, ref), "◆ ")
}

// outline: das Abenteuer in wenigen Zeilen, at: die Zeile, um die es geht.
func outline(e *adventure.Editor, s *adventure.Story, idea string, at int) string {
	var sb strings.Builder
	if idea != "" {
		fmt.Fprintf(&sb, "Einfall des Verfassers: %s\n", idea)
	}
	fmt.Fprintf(&sb, "Abenteuer: %s\n", e.A.Title)
	if e.A.Note != "" {
		fmt.Fprintf(&sb, "Klappentext: %s\n", e.A.Note)
	}
	if s == nil {
		return sb.String()
	}
	sb.WriteString("Ablauf:\n")
	for i := range s.Rows() {
		title, text := rowWords(s, i)
		mark := ""
		if i == at {
			mark = " (DIESE ZEILE)"
		}
		fmt.Fprintf(&sb, "%d. %s%s", i+1, rowFacts(e, s, i), mark)
		if title != "" {
			fmt.Fprintf(&sb, " Titel: %s.", title)
		}
		if text != "" && i >= at-2 && i <= at { // das Nächste genügt, sonst wird es lang
			fmt.Fprintf(&sb, " Text: %s", text)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func rowWords(s *adventure.Story, i int) (title, text string) {
	switch n := len(s.Steps); {
	case i < n:
		return s.Steps[i].Title, s.Steps[i].Text
	case i == n:
		return s.Final.Title, s.Final.Text
	default:
		return s.Endings[i-n-1].Title, s.Endings[i-n-1].Text
	}
}

// FieldPrompt: Vorschlag für das offene Textfeld. tried: was es schon gab.
func FieldPrompt(e *adventure.Editor, tried []string) (Prompt, bool) {
	name := "Schreibe nur einen Namen aus ein bis drei Wörtern. "
	title := "Schreibe nur einen Titel aus zwei bis fünf Wörtern, ohne Punkt am Ende. "
	text := "Schreibe nur den Text: zwei bis drei kurze Sätze, zusammen höchstens 45 Wörter. "
	line := "Schreibe nur einen einzigen kurzen Satz, höchstens 14 Wörter. "
	ask, want, at := "", "", -1
	switch e.Field {
	case adventure.FieldPlace:
		i := e.W.PlaceAt(e.X, e.Y)
		if i < 0 {
			return Prompt{}, false
		}
		ask, want = name, fmt.Sprintf("Gesucht: Name für diesen Ort: %s im Gelände %s. Bisher: %s.", KindName(e.W.Places[i].Kind), BiomeName(e.W.At(e.X, e.Y).Biome), e.W.Places[i].Name)
	case adventure.FieldTitle:
		ask, want = title, "Gesucht: Titel des Abenteuers."
	case adventure.FieldNote:
		ask, want = text, "Gesucht: Klappentext, der neugierig macht und das Ende nicht verrät."
	case adventure.FieldPlot:
		at = e.Plot.Row
		switch f := e.PlotFields()[e.Plot.Field]; f.ID {
		case adventure.PlotTitle:
			ask, want = title, "Gesucht: Titel für die Zeile, die als DIESE ZEILE markiert ist."
		case adventure.PlotTalk:
			ask, want = line, "Gesucht: was die Leute im Wirtshaus dazu sagen, in wörtlicher Rede ohne Anführungszeichen."
		case adventure.PlotOption:
			ask, want = line, fmt.Sprintf("Gesucht: Antwort %d des Helden in dieser Entscheidung, aus seinem Mund oder als Tat.", f.Opt+1)
			for k, o := range e.A.Story.Steps[at].Options {
				if k != f.Opt {
					want += " Die andere Antwort: " + o.Text + "."
				}
			}
		default:
			ask, want = text, "Gesucht: Text für die Zeile, die als DIESE ZEILE markiert ist. Er spricht den Helden mit du an."
		}
	case adventure.FieldShop:
		b, r := e.ShopRow(e.Shop.Row)
		if b != nil {
			want = fmt.Sprintf("Eine Figur in der Gestalt von %s, Farbe %s, bisher genannt %s.", EnemyName(b.Like), tintName(b.Tint), b.Name)
		} else if r != nil {
			want = fmt.Sprintf("Ein einzigartiger Gegenstand: %s, bisher genannt %s.", relicValue(e, r, adventure.ShopField{ID: adventure.ShopLike}), r.Name)
		}
		if ask = name; e.ShopFields()[e.Shop.Field].ID == adventure.ShopText {
			ask, want = strings.Replace(text, "zwei bis drei kurze Sätze", "ein bis zwei kurze Sätze", 1), want+" Gesucht: die Beschreibung."
		} else {
			want += " Gesucht: ein neuer Name."
		}
	default:
		return Prompt{}, false
	}
	user := outline(e, e.A.Story, "", at) + "\n" + want
	if e.Text != "" && len(tried) == 0 {
		user += "\nDer Verfasser hat schon angefangen: " + e.Text
	}
	if len(tried) > 0 {
		user += "\nSchon verworfen, schlage etwas deutlich anderes vor: " + strings.Join(tried[max(0, len(tried)-5):], " | ")
	}
	return Prompt{System: authorFrame + ask + tellLang(), User: user, Tokens: 40 + e.Limit()/3, Limit: 2 * e.Limit()}, true
}

// RowPrompt: alle Worte zu Zeile i eines Entwurfs.
func RowPrompt(e *adventure.Editor, s *adventure.Story, idea string, i int) Prompt {
	form := "Titel: zwei bis fünf Wörter\nText: zwei bis drei kurze Sätze an den Helden (du), höchstens 45 Wörter\n"
	if n := len(s.Steps); i <= n {
		form += "Gerede: ein kurzer Satz, den die Leute dazu sagen\n"
		if i < n {
			for k := range s.Steps[i].Options {
				form += fmt.Sprintf("Antwort %d: ein kurzer Satz\n", k+1)
			}
		}
	}
	return Prompt{System: authorFrame + "Schreibe die Worte zu genau einer Zeile des Ablaufs. Sie führt die Zeilen davor weiter und nimmt spätere nicht vorweg. " +
		"Antworte in genau dieser Form, jede Angabe in einer eigenen Zeile, mit diesen Wörtern vor dem Doppelpunkt:\n" + form + tellLang(),
		User: outline(e, s, idea, i) + "\nSchreibe jetzt die Zeile, die als DIESE ZEILE markiert ist.", Tokens: 320, Limit: 2400}
}

const quotes = "\"„“”»«"

// ParseRow liest die Antwort auf RowPrompt. Was fehlt, bleibt leer.
func ParseRow(s string) (l adventure.Lines) {
	s = strings.NewReplacer("**", "", "__", "", "#", "", "`", "").Replace(s)
	var last *string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-•* "))
		key, val, ok := strings.Cut(line, ":")
		var to *string
		if ok {
			switch k := strings.ToLower(strings.TrimSpace(key)); {
			case k == "titel" || k == "title":
				to = &l.Title
			case k == "text":
				to = &l.Text
			case k == "gerede" || k == "talk" || k == "gossip":
				to = &l.Talk
			case strings.HasPrefix(k, "antwort") || strings.HasPrefix(k, "answer"):
				l.Options = append(l.Options, "")
				to = &l.Options[len(l.Options)-1]
			}
		}
		if to == nil {
			if last != nil && line != "" { // der Text läuft weiter
				*last += " " + line
			}
			continue
		}
		*to = strings.Trim(strings.TrimSpace(val), quotes)
		last = to
	}
	l.Title = strings.Trim(l.Title, "."+quotes)
	return l
}

// DraftLines: feste Worte zu Zeile i, wenn kein Mitautor schreibt.
func DraftLines(e *adventure.Editor, s *adventure.Story, i int) adventure.Lines {
	n := len(s.Steps)
	switch {
	case i == n:
		at, _ := siteName(e, s.Final.At)
		boss := plainFoe(e, s.Final.Boss)
		return adventure.Lines{Title: i18n.T("Das letzte Tor"), Text: fmt.Sprintf(i18n.T("Alle Spuren enden in %s. Dort wartet %s."), at, boss), Talk: fmt.Sprintf(i18n.T("Nach %s geht niemand zweimal."), at)}
	case i == n+1:
		return adventure.Lines{Title: i18n.T("Ein stilles Ende"), Text: i18n.T("Es ist vorbei. Du gehst, bevor jemand fragt, was es gekostet hat.")}
	case i > n:
		return adventure.Lines{Title: i18n.T("Ein lautes Ende"), Text: i18n.T("Es ist vorbei. Noch vor dem Morgen kennt jede Schänke deinen Namen.")}
	}
	p := s.Steps[i]
	at, _ := siteName(e, p.At)
	switch p.Goal {
	case adventure.GoalLord:
		return adventure.Lines{Title: fmt.Sprintf(i18n.T("Unter %s"), at), Text: fmt.Sprintf(i18n.T("Etwas herrscht in der Tiefe von %s, und es lässt niemanden vorbei. Steig hinab und beende es."), at), Talk: fmt.Sprintf(i18n.T("Aus %s hört man nachts Schritte."), at)}
	case adventure.GoalHunt:
		foe := plainFoe(e, p.Enemy)
		for _, q := range s.Steps[:i] {
			if q.Goal == adventure.GoalHunt { // die zweite Jagd
				return adventure.Lines{Title: i18n.T("Größere Spuren"), Text: fmt.Sprintf(i18n.T("Die neuen Spuren sind tiefer als alle davor. Such dies und erlege es: %s."), foe), Talk: i18n.T("So etwas war früher nicht hier.")}
			}
		}
		return adventure.Lines{Title: i18n.T("Die Jagd"), Text: fmt.Sprintf(i18n.T("Die Wege sind nicht mehr sicher. Such dies und erlege es: %s."), foe), Talk: i18n.T("Wer abends draußen bleibt, bleibt für immer draußen.")}
	case adventure.GoalDeliver:
		return adventure.Lines{Title: fmt.Sprintf(i18n.T("Salz für %s"), at), Text: fmt.Sprintf(i18n.T("In %s sind die Vorräte verdorben. Ohne Salz übersteht dort niemand den Winter."), at), Talk: i18n.T("Salz macht aus Fremden Nachbarn.")}
	case adventure.GoalChoose:
		return adventure.Lines{Title: i18n.T("Am Scheideweg"), Text: i18n.T("Du weißt jetzt, was hier gespielt wird. Entscheide, wie es ausgehen soll."), Talk: i18n.T("Man kann nicht allen recht geben."),
			Options: []string{i18n.T("Ich will nur, dass es aufhört."), i18n.T("Alle sollen wissen, wer es war."), i18n.T("Ich halte mich heraus.")}}
	}
	return adventure.Lines{Title: fmt.Sprintf(i18n.T("Der Weg nach %s"), at), Text: fmt.Sprintf(i18n.T("In %s weiß jemand mehr, als er sagt. Geh hin und hör dich um."), at), Talk: fmt.Sprintf(i18n.T("In %s stimmt etwas nicht."), at)}
}
