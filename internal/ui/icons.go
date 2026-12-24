package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Symbole der Menüs. Windows Terminal nutzt Cascadia Mono; viele hübsche
// Unicode-Zeichen (⚙ ⚿ ⌕ ⇅ …) fehlen dort und kommen aus einer Ersatzschrift
// mit anderer Breite und Strichstärke. Darum gibt es vier Stile
// (Einstellungen › Symbole), drei davon laufen ohne besondere Schrift:
//
//   - Text-Tags (Standard): [+] [k] [/] … aus reinem ASCII.
//   - Unicode-Formen: + ¤ ◎ ◈ ¶ … nur Zeichen, die Cascadia Mono, Menlo und
//     DejaVu Sans Mono selbst haben.
//   - Minimal: ▸ für Aktionen, » für Untermenüs, ◆ für die KI.
//   - Nerd Font: echte Bildsymbole, nur mit einer Nerd Font im Terminal
//     (z. B. „Cascadia Mono NF“); vor dem Umschalten kommt eine Probe.
//
// Im übrigen Text stehen nur Zeichen, die Cascadia Mono selbst hat
// (TestGlyphsInCascadia).

// iconSet: Symbolstil, der gerade gilt: "" = Text-Tags [+],
// "uni" = Unicode-Formen, "min" = Minimal, "nerd" = Nerd-Font-Symbole.
// iconChoice: was in den Einstellungen gewählt ist ("" = automatisch:
// im eigenen Fenster Nerd-Font-Symbole, die Schrift ist dort eingebaut,
// im Terminal Text-Tags; "tag" = immer Text-Tags).
var iconSet, iconChoice = "", ""

// iconWide: Nerd-Symbole im eigenen Fenster bekommen eine freie Zelle
// dahinter; das Fenster zeichnet sie darüber größer (gui/icons.go).
var iconWide bool

const (
	iconTag  = "tag"
	iconUni  = "uni"
	iconMin  = "min"
	iconNerd = "nerd"
)

// iconStyles: Auswahl unter Einstellungen › Symbole, mit Beispiel.
var iconStyles = []struct{ id, label, sample string }{
	{"", "Automatisch", "Fenster: Bildsymbole, Terminal: [+]"},
	{iconTag, "Text-Tags", "[+] [k] [/]"},
	{iconUni, "Unicode-Formen", "+ ¤ ◎ ◈"},
	{iconMin, "Minimal", "▸ » ◆"},
	{iconNerd, "Nerd Font", "braucht Nerd Font"},
}

type iconDef struct{ tag, nerd, uni string }

var iconDefs = map[string]iconDef{
	"manager":   {"[=]", "\uf233", "≡"},     // server
	"new":       {"[+]", "\uf067", "+"},     // plus
	"sshkey":    {"[k]", "\uf084", "¤"},     // key
	"broadcast": {"[*]", "\uf0a1", "»"},     // bullhorn
	"scan":      {"[/]", "\uf002", "◎"},     // search
	"search":    {"[/]", "\uf002", "◎"},     // search
	"logs":      {"[#]", "\uf0f6", "¶"},     // file-text
	"sync":      {"[s]", "\uf021", "↕"},     // refresh
	"settings":  {"[:]", "\uf013", "◈"},     // gear
	"help":      {"[?]", "\uf059", "?"},     // question-circle
	"goal":      {"[@]", "\uf05b", "◉"},     // crosshairs
	"ai":        {"[~]", "\U000f06a9", "◆"}, // robot
	"rewrite":   {"[~]", "\uf0ec", "↔"},     // exchange
	"fix":       {"[!]", "\uf0ad", "!"},     // wrench
	"command":   {"[$]", "\uf120", "$"},     // terminal
	"runbook":   {"[>]", "\uf04b", "▶"},     // play
	"open":      {"[o]", "\uf08e", "↑"},     // external-link
	"tunnel":    {"[t]", "\uf0ec", "↔"},     // exchange
	"quick":     {"[q]", "\uf0e7", "►"},     // bolt
	"connect":   {"[>]", "\uf0e7", "→"},     // bolt
	"host":      {"[i]", "\uf0e4", "▤"},     // dashboard
	"record":    {"[r]", "\uf03d", "●"},     // video-camera
	"export":    {"[e]", "\uf019", "↓"},     // download
	"import":    {"[e]", "\uf090", "↓"},     // sign-in
	"backup":    {"[b]", "\uf0c7", "▣"},     // floppy
	"errors":    {"[!]", "\uf071", "▲"},     // warning
	"game":      {"[d]", "\uf11b", "♠"},     // gamepad (Deimelis)
	"split":     {"[|]", "\uf0db", "▦"},     // columns
	"detach":    {"[^]", "\uf2d2", "↑"},     // window-restore
	"tabs":      {"[T]", "\uf2d0", "□"},     // window-maximize
	"rename":    {"[n]", "\uf044", "»"},     // pencil
	"close":     {"[x]", "\uf00d", "×"},     // times
	"attach":    {"[v]", "\uf2d0", "↓"},     // window-maximize
	"break":     {"[z]", "\uf1e6", "≈"},     // plug
	"restart":   {"[u]", "\uf021", "◌"},     // refresh
	"theme":     {"[c]", "\uf1fc", "◐"},     // paint-brush
	"colors":    {"[c]", "\U000f03d8", "◐"}, // palette
	"icons":     {"[c]", "\uf03e", "◇"},     // image
	"language":  {"[l]", "\uf1ab", "§"},     // language
	"keys":      {"[^]", "\uf11c", "▪"},     // keyboard
	"relay":     {"[n]", "\uf0e8", "‡"},     // sitemap
	"llmcheck":  {"[r]", "\uf012", "∆"},     // signal
	"tour":      {"[>]", "\uf04b", "▶"},     // play
	"news":      {"[n]", "\uf005", "♦"},     // star
	"about":     {"[i]", "\uf05a", "i"},     // info-circle
	"mouse":     {"[m]", "\U000f037d", "◦"}, // mouse
	"reconnect": {"[u]", "\uf021", "◌"},     // refresh
	"reach":     {"[r]", "\uf012", "●"},     // signal
	"sesslog":   {"[#]", "\uf0f6", "¶"},     // file-text
	"paste":     {"[p]", "\uf0ea", "□"},     // clipboard
	"danger":    {"[!]", "\uf071", "▲"},     // warning
	"intro":     {"[~]", "\uf135", "◆"},     // rocket
	"explain":   {"[?]", "\uf059", "?"},     // question-circle
	"lock":      {"[k]", "\uf023", "■"},     // lock
	"more":      {"[=]", "\uf233", "≡"},     // server
	"team":      {"[&]", "\uf0c0", "&"},     // users
	"watch":     {"[w]", "\uf06e", "◎"},     // eye
	"copy":      {"[p]", "\uf0c5", "□"},     // copy
	"folder":    {"[d]", "\uf07b", "▪"},     // folder
	"grid":      {"[g]", "\uf00a", "┼"},     // th
	"tasks":     {"[a]", "\uf0ae", "✓"},     // tasks
	"desktop":   {"[D]", "\uf108", "▣"},     // desktop
	"vscode":    {"[<]", "\uf121", "‹"},     // code
}

// ic: Symbol einer Menü-Aktion im eingestellten Stil.
func ic(name string) string {
	d, ok := iconDefs[name]
	if !ok {
		return "[ ]"
	}
	switch iconSet {
	case iconNerd:
		if iconWide {
			return d.nerd + " "
		}
		return d.nerd
	case iconUni:
		return d.uni
	case iconMin:
		return minGlyph(name)
	}
	return d.tag
}

// minGlyph: Minimal-Stil, ein Zeichen pro Art von Eintrag; die Farbe trägt
// die Bedeutung.
func minGlyph(name string) string {
	switch name {
	case "settings", "help":
		return "»"
	case "ai", "goal", "rewrite", "fix", "intro":
		return "◆"
	case "danger", "errors":
		return "!"
	}
	return "▸"
}

// effectiveIcons: Symbolstil, der bei dieser Wahl gilt. Im eigenen Fenster
// ist Cascadia Mono NF eingebaut; dort zeigt „automatisch“ echte Symbole
// in einem Stil statt der Text-Tags.
func effectiveIcons(choice string, window bool) string {
	switch {
	case choice == iconTag:
		return ""
	case choice == "" && window:
		return iconNerd
	}
	return choice
}

// iconCol: Breite der Symbolspalte in Listen (Tags 3, sonst 1).
func iconCol() int {
	switch {
	case iconSet == "":
		return 3
	case iconSet == iconNerd && iconWide:
		return 2
	}
	return 1
}

// Gerätesymbole: Text-Stil nimmt das Prompt-Zeichen des Systems
// ($ Linux, % macOS/zsh, > Windows, # Switch …), Nerd Font die Logos,
// Unicode einfache Formen, Minimal ein Quadrat in der Gerätefarbe.
var devTags = map[devClass]string{
	devUnknown: "·", devLinux: "$", devMac: "%", devBSD: "$", devWindows: ">",
	devSwitch: "#", devRouter: "@", devFirewall: "!",
}

var devNerd = map[devClass]string{
	devUnknown: "·", devLinux: "\uf17c", devMac: "\uf179", devBSD: "\uf30c", devWindows: "\uf17a",
	devSwitch: "\U000f0807", devRouter: "\U000f0484", devFirewall: "\uf132",
}

var devUni = map[devClass]string{
	devUnknown: "·", devLinux: "❯", devMac: "◇", devBSD: "❯", devWindows: "■",
	devSwitch: "▦", devRouter: "◈", devFirewall: "▤",
}

func devGlyph(d devClass) string {
	switch iconSet {
	case iconNerd:
		return devNerd[d]
	case iconUni:
		return devUni[d]
	case iconMin:
		if d == devUnknown {
			return "·"
		}
		return "■"
	}
	return devTags[d]
}

// padIcon bringt ein Symbol auf die Breite der Symbolspalte: einzelne
// Zeichen (Gerät, Status) bekommen im Text-Stil Klammern, z. B. [$].
func padIcon(s string) string {
	w := ansi.StringWidth(s)
	switch {
	case w >= iconCol():
		return s
	case iconCol() == 3 && w == 1:
		return "[" + s + "]"
	}
	return s + strings.Repeat(" ", iconCol()-w)
}

// groupHead: Gruppenüberschrift im Terminal-Stil („// verbindungen“).
func groupHead(s string) string {
	return "// " + strings.ToLower(s)
}

// titleGlyphs: Zeichen vor Titeln (Dialoge, Panels, Hilfe-Abschnitte) und
// das Symbol, das im eigenen Fenster an ihre Stelle tritt. So sprechen
// Titel und Menüs dieselbe Symbolsprache.
var titleGlyphs = map[string]string{
	"◆": "ai", "◎": "goal", "◇": "runbook", "▶": "runbook", "▸": "quick", "►": "quick",
	"▤": "host", "▣": "backup", "↔": "tunnel", "?": "help", "♦": "news", "▲": "danger",
	"▦": "split", "□": "tabs", "■": "lock", "≡": "manager", "/": "search", "❯": "command",
	"◦": "mouse", "◐": "theme", "◈": "settings", "»": "broadcast", "i": "about",
}

// titleIcon: Zeichen g vor einem Titel samt Leerzeichen dahinter; im
// eigenen Fenster mit Bildsymbolen das passende Symbol.
func titleIcon(g string) string {
	if iconSet == iconNerd && iconWide {
		if n, ok := titleGlyphs[g]; ok {
			return ic(n)
		}
	}
	return g + " "
}

// titleIconAs: wie titleIcon, aber im Fenster mit dem Symbol name, wo das
// Zeichen allein mehrdeutig ist (◆ steht sonst für die KI).
func titleIconAs(g, name string) string {
	if iconSet == iconNerd && iconWide {
		if _, ok := iconDefs[name]; ok {
			return ic(name)
		}
	}
	return g + " "
}

// titled: Titel wie „▤ Host-Übersicht“ mit dem Zeichen vorn durch
// titleIcon; Titel ohne bekanntes Zeichen bleiben, wie sie sind.
func titled(s string) string {
	g, rest, ok := strings.Cut(s, " ")
	if !ok || utf8.RuneCountInString(g) != 1 {
		return s
	}
	if _, known := titleGlyphs[g]; !known {
		return s
	}
	return titleIcon(g) + rest
}
