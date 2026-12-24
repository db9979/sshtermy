package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/ui/clickzone"
	"github.com/db9979/sshtermy/internal/version"
)

// Hilfe (F1): Tastenkürzel, nach Bereichen gruppiert. Je nach Fensterbreite
// in ein bis drei Spalten; der Bereich, in dem man gerade ist, wird markiert.
// Passt sie nicht in die Höhe, lässt sie sich mit ↑↓ blättern.

type helpCtx int

const (
	hcNone helpCtx = iota
	hcManager
	hcTerminal
	hcGoal
	hcAsk
	hcTunnel
	hcPalette
	hcFiles
	hcSettings
	hcSearch
	hcLogs
	hcBroadcast
	hcScan
	hcHost
	hcCompanion
	hcLogScan
	hcVorgang
	hcVuln
)

type helpSection struct {
	ctx   helpCtx
	icon  string
	title string
	key   string // Taste, die den Bereich öffnet
	ai    bool   // KI-Bereich: violett statt blau
	rows  [][2]string
}

// glyph: Zeichen vor dem Abschnittstitel (Fenster: Symbol, icons.go).
// „Überall“ trägt ◆ als Merkzeichen, im Fenster passt die Tastatur besser.
func (s helpSection) glyph() string {
	if s.title == "Überall" {
		return titleIconAs(s.icon, "keys")
	}
	return titleIcon(s.icon)
}

var helpSections = []helpSection{
	{hcNone, "◆", "Überall", "", false, [][2]string{
		{"Strg+Space", "Befehlspalette"},
		{"F1", "diese Hilfe"},
		{"F1 ↑↓ ⏎", "Zeile der Hilfe ausführen"},
		{"⇧F9", "Tastenzeile erklären"},
		{"F12", "Über & Update"},
		{"F12 w", "Was ist neu"},
		{"F12 l", "Sprache: Deutsch/English"},
		{"Strg+Q", "beenden (fragt bei offenen Verbindungen)"},
		{"F11", "Vollbild an/aus (eigenes Fenster)"},
	}},
	{hcManager, "≡", "Verbindungs-Manager", "F10", false, [][2]string{
		{"⏎", "verbinden"},
		{"n", "neue Verbindung"},
		{"e", "bearbeiten"},
		{"d", "löschen"},
		{"Leertaste", "markieren (dann e, v, d für alle)"},
		{"Rechtsklick", "Menü zu Verbindung oder Ordner"},
		{"*", "alle sichtbaren markieren"},
		{"Strg+Z", "Löschen rückgängig (10 s)"},
		{"Strg+T", "im Formular: Verbindung testen"},
		{"/", "suchen (auch #tag)"},
		{"o", "neuer Ordner (A / B verschachtelt)"},
		{"r", "Ordner bearbeiten"},
		{"v", "in Ordner verschieben"},
		{"Shift+↑", "nach oben schieben (↓ runter)"},
		{"← / →", "Ordner zu-/aufklappen"},
		{"- / +", "alle Ordner zu/auf"},
		{"#", "nach Tag filtern"},
		{"t", "Tunnel anlegen"},
		{"p", "Steckbrief (Ordner: alle Maschinen)"},
		{"c", "SSH-Schlüssel erzeugen / übertragen"},
		{"F9", "Schnellbefehle bearbeiten"},
		{"m", "Broadcast an mehrere Hosts"},
		{"f", "Netzwerk-Scan"},
		{"z", "Zeitpläne (Strg+L: alle Läufe)"},
		{"u", "Aufgaben (To-do) der Verbindung / des Ordners"},
		{"s", "KI-Einstellungen"},
		{"y", "Sync zwischen Rechnern"},
		{"i", "Verbindungen importieren, l im Import: live aus Proxmox, NetBox, Hetzner, AWS"},
		{"a", "Farbschema wählen"},
		{"b", "Tastenkürzel anpassen"},
		{"l", "Sitzungsprotokolle"},
		{"F10", "zurück zum Terminal"},
	}},
	{hcSettings, "◈", "KI-Einstellungen", "s", true, [][2]string{
		{"←/→", "Anbieter: Spark, Ollama, OpenAI, Claude"},
		{"Strg+T", "Endpunkt testen"},
		{"Strg+L", "Modell wählen"},
		{"Ersatz ⏎", "Ersatz-Anbieter einrichten"},
		{"Strg+S", "speichern"},
	}},
	{hcTerminal, "▸", "Terminal", "", false, [][2]string{
		{"Tab / →", "Ghost-Text übernehmen (zuerst aus dem Verlauf)"},
		{"Alt+1…4", "Folgebefehl einfügen"},
		{"Alt+0", "Fehler: Warum? & Fix"},
		{"⇧F1…F8", "Schnellbefehl ausführen"},
		{"F9", "Schnellbefehle (Liste)"},
		{"F9 → a", "häufigen Befehl übernehmen"},
		{"F2", "Ziel-Modus (Agent)"},
		{"F3", "KI fragen"},
		{"Alt+K", "KI-Begleiter: Aus/Leise/Gesprächig/Coach"},
		{"Alt+J", "Begleiter-Leiste"},
		{"Alt+V", "Vorgang über mehrere Fenster (KI sieht alle)"},
		{"F4", "Tunnel"},
		{"F5", "Dateien (SFTP)"},
		{"Strg+T", "Aufteilung wählen (1…7)"},
		{"Strg+Pfeil", "Bereich wechseln (geteilt)"},
		{"Alt+⇧Pfeil", "Trennlinie verschieben (Maus: ziehen)"},
		{"Alt+Z", "Bereich zoomen / zurück"},
		{"Titel ziehen", "Bereiche tauschen"},
		{"⇧F10", "Tab in eigenes Fenster (Sitzung bleibt offen)"},
		{"Mausrad / ⇧Bild↑ Bild↓", "im Verlauf zurückblättern (Esc: unten)"},
		{"⇧Pos1 / ⇧Ende", "Anfang / Ende des Verlaufs"},
		{"Leiste rechts (Klick)", "beim Zurückblättern: Stelle / Befehl anspringen"},
		{"Strg+F", "im Verlauf suchen"},
		{"Strg+G", "getippter Satz wird zum Befehl"},
		{"Strg+G/F/T in vim, nano, less", "gehen ans Programm (Vollbild)"},
		{"Alt+C", "per Tastatur markieren: v / V, y kopiert"},
		{"Alt+Y", "Zwischenablage-Verlauf: wieder einfügen"},
		{"Alt+A", "Aufgaben dieser Verbindung"},
		{"Rechtsklick auf Markierung", "kopieren, im Web suchen"},
		{"Panelrand ziehen", "Panel breiter/höher (Palette: links, rechts, unten)"},
		{"Alt+X", "Bildschirm + Verlauf leeren, Eingabe bleibt"},
		{"Alt+S", "in allen Tabs suchen"},
		{"Alt+O", "Befehle des Tabs: Ausgabe kopieren, an KI"},
		{"Alt+Bild↑ Bild↓", "von Befehl zu Befehl springen"},
		{"F6", "Host-Übersicht"},
		{"Alt+E", "Log-Blick: Auffälligkeiten"},
		{"F7 / F8", "Tab wechseln"},
		{"Alt+T", "alle Tabs (Liste)"},
		{"Alt+G", "zum Tab, der wartet (? / ◆) oder sich meldet"},
		{"Alt+B", "Übersicht: wartet, läuft, zuletzt"},
		{"Alt+N", "neuer Tab: Verbindung im Manager wählen"},
		{"Alt+L", "lokale Shell (neuer Tab)"},
		{"Alt+D", "Desktop öffnen (RDP/VNC, durch SSH getunnelt)"},
		{"Alt+P", "in VS Code öffnen (Remote-SSH, Ordner des Terminals)"},
		{"Alt+W", "Tab schließen"},
		{"exit", "Sitzung beenden, Tab geht zu"},
		{"F10", "zum Manager"},
		{"Strg+Q → a", "abkoppeln (Hintergrunddienst läuft weiter)"},
		{"Abbruch", "verbindet neu (⏎ / Esc)"},
		{"getrennt: e / k", "Verbindung bearbeiten / neuen Host-Key prüfen"},
		{"getrennt: c", "Details kopieren (kein gemeinsames Verfahren)"},
	}},
	{hcGoal, "◎", "Ziel-Modus", "F2", true, [][2]string{
		{"⏎", "Ziel starten / ausführen"},
		{"⇧⏎ / Strg+J", "neue Zeile im Ziel"},
		{"i", "nur einfügen (Dry-Run)"},
		{"e", "bearbeiten"},
		{"s / ⇧S", "überspringen / mit Grund"},
		{"?", "KI anweisen (gilt ab dem nächsten Schritt)"},
		{"r", "neu vorschlagen"},
		{"x", "Ziel beenden"},
		{"j n q Leertaste", "Befehl fragt nach: Antwort-Knöpfe"},
		{"f", "Folgeziel (kennt die Schritte davor)"},
		{"u", "Änderungen des Ziels zurückholen"},
		{"d", "Änderungen als Diff ansehen"},
		{"g", "Gegenprüfung (zweite KI, nur lesend)"},
		{"⏎ nach Abbruch", "Ziel fortsetzen"},
		{"↑ ↓", "Runbook oder früheres Ziel wählen"},
		{"Strg+S", "als Runbook speichern"},
		{"Strg+D", "Runbook / Verlaufseintrag löschen"},
		{"Tab", "Schritt für Schritt oder Agent (Stufe)"},
		{"Esc", "Agent anhalten"},
		{"a", "Agent: Befehl hier immer erlauben (Muster)"},
		{"v", "Skript des Agenten ansehen"},
		{"r", "Skripte des Agenten löschen (am Ende)"},
		{"c / l", "Ergebnis kopieren / ganz lesen"},
		{"Bild↑ Bild↓", "im Panel blättern (auch Mausrad)"},
		{"Leertaste", "Plan: Schritt streichen"},
		{"?", "Plan: neu planen lassen"},
	}},
	{hcAsk, "◆", "KI fragen", "F3", true, [][2]string{
		{"⏎", "Frage senden"},
		{"⇧⏎ / Strg+J", "neue Zeile"},
		{"1…9", "Befehl einfügen"},
		{"↑ ↓", "Befehlskarte wählen"},
		{"a", "Befehl ausführen (rote zweimal)"},
		{"c", "Befehl kopieren"},
		{"u", "nach Fehler: Fix in die Karte übernehmen"},
		{"z", "Erklärung ein-/ausklappen"},
		{"Esc / Strg+C", "Antwort abbrechen"},
		{"n", "neue Frage (ohne Verlauf)"},
		{"f", "Folgefrage (Verlauf geht mit)"},
	}},
	{hcCompanion, "◇", "KI-Begleiter", "Alt+J", true, [][2]string{
		{"Alt+K", "Stufe: Aus/Leise/Gesprächig/Coach"},
		{"Alt+1…4", "Vorschlag einfügen"},
		{"⏎ / a", "einfügen / ausführen"},
		{"m", "Thema stumm"},
		{"l", "Tatsache merken"},
		{"p / g", "Absicht: Plan / Agent übernimmt"},
		{"r", "Rückblick (merken, Runbook)"},
		{"?", "zuletzt gesendet"},
	}},
	{hcVorgang, "◆", "Vorgang über mehrere Fenster", "Alt+V", true, [][2]string{
		{"Leertaste / ← →", "Fenster wählen / was die KI sieht"},
		{"⏎", "Vorgang starten / Frage senden"},
		{"1…9", "Schritt im Fenster vortippen"},
		{"z", "Fahrplan (Schritt für Schritt)"},
		{"p", "Plan in Bahnen (je Fenster eine Spalte)"},
		{"Tab", "Agent: Lesendes läuft allein"},
		{"⏎ / s / w", "weiter / überspringen / nochmal"},
		{"o", "fehlendes System öffnen"},
		{"r", "Rückblick (Change-Protokoll, Runbook)"},
		{"Strg+E / Strg+D", "Fenster ändern / Vorgang beenden"},
		{"Esc", "zum Terminal"},
	}},
	{hcTunnel, "↔", "Tunnel", "F4", false, [][2]string{
		{"⏎ / Klick", "starten / stoppen"},
		{"a", "mit Verbindung starten"},
		{"o", "im Browser öffnen"},
		{"n", "neuer Tunnel"},
		{"e", "bearbeiten"},
		{"d", "löschen"},
		{"l", "Dienste, die am Server lauschen"},
		{"Strg+Klick localhost", "Seite über Schnelltunnel öffnen"},
	}},
	{hcHost, "▣", "Host-Übersicht", "F6", false, [][2]string{
		{"r / ⏎", "abfragen"},
		{"b", "Switch-Config sichern"},
		{"c", "Container (Docker, Podman, k8s)"},
		{"K", "Kubernetes: Workloads, Pods, Knoten"},
		{"l", "Log-Blick"},
		{"s", "Sicherheitscheck · Switch: Firmware"},
		{"h / a", "Härtungs-Check / Schlüssel-Inventar"},
		{"u", "Tunnel: aufspüren, abschalten"},
		{"m", "Alarme aus Prometheus/Zabbix"},
		{"o", "Verbindungen: wer redet mit wem (live)"},
		{"i", "Inventar & Änderungen (e = CSV)"},
		{"p", "Steckbrief: was macht die Maschine?"},
		{"w", "Verlauf 24 h / 7 Tage"},
		{"↑ ↓", "Sicherung wählen"},
		{"d", "Diff zur Vorversion"},
		{"v", "Sicherung ansehen"},
		{"g", "Grenzwerte für Warnungen"},
		{"n", "Netz-Helfer: TLS, Ports, Subnetz, Cron"},
		{"t", "Graphen: 5 min / 1 h"},
		{"z", "Graphen groß"},
		{"x", "Abfrage abbrechen"},
	}},
	{hcHost, "▣", "Verbindungen", "F6 o", false, [][2]string{
		{"⏎", "Details · auf Programm: auf-/zuklappen"},
		{"/", "filtern: prozess: port: ziel: zustand: container: /regex/"},
		{"a / ← →", "nach Programm gruppieren / zu-, aufklappen"},
		{"s / r", "sortieren (Rate, Programm, Gegenstelle …) / umdrehen"},
		{"g", "Gesundheit: hängende Aufbauten, Resets, Fehler"},
		{"t", "beendete Verbindungen der letzten 5 Minuten"},
		{"m", "Mitschnitt für Wireshark (tcpdump)"},
		{"o", "Gegenstelle aus dem Manager verbinden"},
		{"d / p / c", "Namen / anhalten / als Markdown kopieren"},
		{"R", "rustnet starten, wenn installiert"},
	}},
	{hcHost, "▣", "Container", "F6 c", false, [][2]string{
		{"⏎", "Shell · auf Projekt: Logs"},
		{"l / L", "Logs hier (alle markierten) / im Terminal"},
		{"␣", "markieren"},
		{"d", "Details (Geheimnisse verdeckt)"},
		{"s/r/t/v", "sortieren / umdrehen / Summen / Gruppen"},
		{"R / o / u", "Neustart / Start-Stopp / Update einfügen"},
		{"e", "Compose-Datei bearbeiten (prüfen + Diff)"},
		{"X / E / M", "aufräumen / Ereignisse / Proxy-Karte"},
		{"/", "suchen · in den Logs: Regex-Filter"},
	}},
	{hcHost, "▣", "Kubernetes", "F6 K", false, [][2]string{
		{"Tab / 1…5", "Workloads, Pods, Dienste, Knoten, Warnungen"},
		{"n / c / f", "Namespace / Kontext / nur Probleme"},
		{"⏎", "Pods des Workloads · Shell im Pod"},
		{"l / d", "Logs im Terminal / beschreiben"},
		{"k", "KI: warum läuft der Pod nicht?"},
		{"s / R / U", "skalieren / Neustart / zurückrollen einfügen"},
		{"p / o / D", "Port weiterleiten / Knoten sperren / leeren"},
	}},
	{hcFiles, "▤", "Dateien", "F5", false, [][2]string{
		{"Tab", "Seite wechseln"},
		{"⏎ / 2×Klick", "öffnen, Datei ansehen"},
		{"← / Bksp", "eine Ebene hoch"},
		{"Alt+←/→", "voriger / nächster Ordner"},
		{"g / m", "Orte / Ordner merken"},
		{"/", "Datei finden (unscharf)"},
		{"c / F6", "kopieren (hoch/runter)"},
		{"x / p", "ausschneiden / einfügen"},
		{"e", "im eigenen Editor öffnen"},
		{"o", "mit Standardprogramm"},
		{"Space / a", "markieren / alle"},
		{"Strg/⇧+Klick", "einzeln / Bereich markieren"},
		{"Ziehen", "auf die andere Seite kopieren"},
		{"Ablegen", "Dateien aus Explorer/Finder hochladen"},
		{"Rechtsklick", "Menü (Rechte, cd …)"},
		{"F2 / ⇧F2", "umbenennen / viele im Editor"},
		{"y", "Pfad kopieren"},
		{"n", "neuer Ordner"},
		{"d / ⇧D", "Papierkorb / endgültig löschen"},
		{"Strg+Z", "aus dem Papierkorb zurückholen"},
		{"z / u", "packen / entpacken"},
		{"i / ⇧I", "Ordnergrößen / doppelte Dateien"},
		{"s / v", "sortieren / Vorschau"},
		{".", "versteckte Dateien"},
		{"/ · f · t", "Betrachter: suchen / mitlesen / Tabelle"},
		{"x", "Übertragung abbrechen"},
	}},
	{hcSearch, "/", "Suche im Verlauf", "Strg+F", false, [][2]string{
		{"tippen", "suchen (Groß = genau)"},
		{"⏎ / ↑", "nächster (älter)"},
		{"⇧⏎ / ↓", "zurück (neuer)"},
		{"Strg+E", "nur Fehlerzeilen"},
		{"Tab", "Fehlerliste / Verlauf"},
		{"Esc", "schließen"},
	}},
	{hcLogScan, "▲", "Log-Blick", "Alt+E", false, [][2]string{
		{"⏎", "Zeilen des Musters"},
		{"1…4", "Prüfbefehl einfügen"},
		{"k", "KI erklärt das Muster"},
		{"b", "KI-Lagebericht"},
		{"x / X", "ausblenden: Host / Ordner"},
		{"n", "Was ist neu? (u zurückholen)"},
		{"t", "Zeitleiste (←→, ⏎, k)"},
		{"z", "Zeitraum 1 h … 7 Tage"},
		{"w", "Logwache: gesammelte Meldungen ansehen"},
		{"s", "Switch: Syslog an sshTermy senden"},
		{"r / c", "neu lesen / kopieren"},
	}},
	{hcVuln, "■", "Sicherheitscheck", "F6 s", false, [][2]string{
		{"⏎", "alle Lücken des Pakets"},
		{"k", "KI erklärt (ohne Hostname)"},
		{"u", "Update-Befehl einfügen"},
		{"x / X", "betrifft uns nicht: Host / Ordner"},
		{"n", "Ausgeblendete (x holt zurück)"},
		{"f", "nur Pakete mit Update"},
		{"o", "alle Server im Ordner prüfen"},
		{"r / c", "neu prüfen / kopieren"},
	}},
	{hcVuln, "■", "Schlüssel-Inventar", "F6 a", false, [][2]string{
		{"⏎", "wo steht der Schlüssel?"},
		{"d", "entfernen (je Host j, mit Kopie)"},
		{"←", "zurück zur Liste"},
	}},
	{hcVuln, "■", "Steckbrief", "F6 p", false, [][2]string{
		{"o", "offene Punkte bestätigen"},
		{"z", "Zweck neu von der KI"},
		{"t", "KI-Tiefenanalyse: Datenfluss"},
		{"s", "mit sudo erfassen"},
		{"r", "neu erfassen"},
		{"e", "Markdown, HTML und PDF speichern"},
		{"h", "Ordner: Steckbrief eines Hosts"},
	}},
	{hcVuln, "■", "Patch-Runde", "Palette", false, [][2]string{
		{"j j", "starten (Ordner, erster Host)"},
		{"w", "nach Prüfung weiter"},
		{"x", "nach diesem Host beenden"},
		{"c", "Bericht kopieren"},
	}},
	{hcLogs, "≡", "Sitzungsprotokolle", "l", false, [][2]string{
		{"/", "suchen (auch Ausgabe)"},
		{"⏎ / → ←", "auf-/zuklappen"},
		{"Tab", "nach Zeit / nach Host"},
		{"f", "Filter: heute · 7 Tage · Fehler"},
		{"s", "Hosts sortieren"},
		{"z", "KI-Zusammenfassung"},
		{"Z", "alle Treffer zusammenfassen"},
		{"b", "Änderungsbericht"},
		{"x", "Export: md · txt · cast"},
		{"d", "löschen"},
		{"a", "Mitschreiben an/aus"},
		{"␣ Befehl", "nicht protokollieren"},
	}},
	{hcLogs, "▶", "Aufnahme abspielen", "Palette", false, [][2]string{
		{"Space", "Pause / weiter"},
		{"← → · ⇧← ⇧→", "5 s · 30 s spulen"},
		{"↑ ↓", "Tempo 0,25× … 16×"},
		{"/ · n", "Text suchen · nächster Treffer"},
		{"m · .", "nächste Marke · Einzelschritt"},
		{"i", "lange Pausen kürzen"},
		{"x", "als .cast exportieren"},
	}},
	{hcBroadcast, "»", "Broadcast", "m", false, [][2]string{
		{"Space / g / a", "Host / Ordner / alle"},
		{"Tab", "Hosts · Quelle · Befehl"},
		{"⇧⏎", "weiterer Schritt"},
		{"Strg+S", "prüfen, dann ⏎"},
		{"← / →", "Host-Spalte wählen"},
		{"↑ ↓ Bild↑↓", "Ausgabe blättern"},
		{"z / c", "groß / kopieren"},
		{"r / e / x", "nochmal / ändern / Stopp"},
		{"{{name}}", "Variable, wird abgefragt"},
		{"{{host}}", "je Host eingesetzt"},
		{"Strg+R", "als Runbook speichern"},
		{"e / Strg+D", "ändern / löschen"},
		{"k / a", "KI prüft / übernehmen"},
		{"p", "Probelauf an/aus"},
	}},
	{hcScan, "/", "Netzwerk-Scan", "f", false, [][2]string{
		{"Strg+S", "Scan starten"},
		{"Space / a", "Fund / alle wählen"},
		{"⏎", "als Verbindungen anlegen"},
		{"x", "Scan stoppen"},
		{"r", "neu scannen"},
	}},
	{hcPalette, "❯", "Befehlspalette", "Strg+Space", false, [][2]string{
		{"tippen", "filtern / Ziel / Frage"},
		{"user@host", "schnell verbinden"},
		{"⏎", "ausführen"},
		{"Tab", "KI fragen"},
		{"→ (Treffer)", "dort zeigen, wo er im Menü steht"},
		{"* / Rechtsklick", "anheften (oben in der Übersicht)"},
		{"„alt+e“, „f6“", "Taste nachschlagen"},
		{"„!“", "geänderte Einstellungen zeigen"},
		{"Entf", "Einstellung auf Standard"},
		{"◈ Einstellungen ›", "Schalter, Aussehen, Sprache"},
		{"Esc / ← (Untermenü)", "zurück"},
		{"↓ „umschreiben“", "Befehl fürs System anpassen"},
		{"„log“", "KI wertet Ausgabe aus"},
		{"„farb“", "Farbregeln bearbeiten"},
		{"MAC / IP", "Switch-Port finden"},
		{"„topo“", "Netzwerk-Topologie (Switch anklicken)"},
		{"„host-key“", "vertraute Host-Keys ansehen / löschen"},
		{"„tls“", "TLS-Zertifikate prüfen (Ordner: Ablauf)"},
		{"„farbschema“", "eigenes Schema je Verbindung / Ordner"},
		{"„teilen“ / Link", "live teilen / zusehen"},
		{"Esc", "schließen"},
	}},
	{hcNone, "i", "Systemprofil", "", false, [][2]string{
		{"automatisch", "System + Befehlssatz erkennen"},
		{"e (Manager)", "System, Befehlssatz, KI-Notizen"},
		{"„% Invalid input“", "Befehl wird gemerkt + gemieden"},
		{"KI-Befehl korrigiert", "Korrektur wird gemerkt"},
	}},
	{hcNone, "▲", "Gefahren & Aufnahme", "", false, [][2]string{
		{"Gefahr", "riskanter Befehl: ⏎ halten / j"},
		{"e (Manager)", "„Schutz“ aus: nur Test-/Laborsysteme"},
		{"Palette", "„Aufnahme starten“"},
		{"Palette", "„Verlauf als Text“"},
	}},
	{hcNone, "◐", "Aussehen & Tasten", "", false, [][2]string{
		{"a", "Dunkel · Hell · Kontrast · Kontrast hell"},
		{"b", "Tastenkürzel belegen"},
		{"Strg +/−", "Schrift (Terminalfenster)"},
		{"Palette", "„Startanimation aus“"},
		{"Palette", "„Bewegung“: voll · dezent · aus"},
	}},
	{hcNone, "◦", "Maus", "", false, [][2]string{
		{"Klick", "Tabs, Listen, Felder"},
		{"Doppelklick", "öffnen / Wort"},
		{"Ziehen", "markieren + kopieren, auch im Panel"},
		{"über den Rand ziehen", "blättert weiter, Markierung wächst mit"},
		{"⇧+Klick", "Markierung bis hierher erweitern"},
		{"Rechtsklick", "einfügen"},
		{"Rechtsklick Link", "Menü: Verbinden, Ping"},
		{"Rechtsklick Tab", "Menü: umbenennen, schließen …"},
		{"Mittelklick Tab", "Tab schließen"},
		{"Maus auf Tab", "Karte: Ziel, Dauer, Latenz"},
		{"Strg+Klick", "URL im Browser"},
		{"Rad", "im Verlauf blättern"},
		{"Shift+Ziehen", "markieren in htop/vim"},
		{"Palette", "„Maus aus“"},
	}},
}

const (
	helpKeyW = 13 // Breite der Tastenspalte
	helpColW = 35 // Breite einer Spalte
	helpGap  = 2
)

func (a *App) helpModal() *modal {
	return &modal{kind: mHelp, title: i18n.T("Tastenkürzel"), ctx: a.helpContext(), helpSel: -1}
}

func (a *App) helpContext() helpCtx {
	if a.pal != nil {
		return hcPalette
	}
	switch a.scr {
	case scrManager:
		return hcManager
	case scrSettings:
		return hcSettings
	case scrLogs, scrPlayer:
		return hcLogs
	case scrLogScan:
		return hcLogScan
	case scrVuln:
		return hcVuln
	case scrDocker, scrConns, scrKube:
		return hcHost
	case scrBroadcast:
		return hcBroadcast
	case scrScan:
		return hcScan
	case scrTerminal:
		if s := a.current(); s != nil && s.filesFocus() {
			return hcFiles
		}
		if s := a.current(); s != nil && s.search.open && !s.panelFocus {
			return hcSearch
		}
		if a.vg != nil && a.vg.focus {
			return hcVorgang
		}
		if s := a.current(); s != nil && s.panelFocus {
			switch s.panel {
			case panelGoal:
				return hcGoal
			case panelAsk:
				return hcAsk
			case panelTunnels:
				return hcTunnel
			case panelHost:
				return hcHost
			case panelCompanion:
				return hcCompanion
			}
		}
		return hcTerminal
	}
	return hcNone
}

func (s Styles) helpSection(sec helpSection, ctx helpCtx) []string {
	head := s.Accent
	if sec.ai {
		head = lipgloss.NewStyle().Foreground(s.T.AI).Bold(true)
	}
	title := head.Render(sec.glyph() + i18n.T(sec.title))
	if sec.key != "" {
		title += " " + keyText(s.Muted, relabelDefault(sec.key, sec.ctx))
	}
	if sec.ctx != hcNone && sec.ctx == ctx {
		title += " " + s.Badge.Render(i18n.T("hier"))
	}
	lines := []string{title}
	// gleiche Reihenfolge wie in der Fußzeile: Palette, F1 … F12, ⇧F, Rest
	rows := make([][2]string, len(sec.rows))
	for i, r := range sec.rows {
		rows[i] = [2]string{relabelDefault(r[0], sec.ctx), r[1]}
	}
	kw := helpKeyCol(s, rows, helpColW)
	for _, r := range sortFKeys(rows, activeKeys.label(actPalette)) {
		k := s.Key.Render(r[0])
		k += strings.Repeat(" ", max(1, kw-lipgloss.Width(k)))
		lines = append(lines, k+keyText(s.Text, ansi.Truncate(i18n.T(r[1]), max(4, helpColW-lipgloss.Width(k)), "…")))
	}
	return lines
}

// helpKeyCol: Breite der Tastenspalte eines Abschnitts, gemessen an der
// breitesten gezeichneten Taste (der Key-Stil hat Innenabstand) plus eine
// Lücke, mindestens helpKeyW. Lange Ausdrücke („getrennt: e / k“) zählen
// nicht mit, sie schieben nur ihre eigene Beschreibung nach rechts; sonst
// würde ein Abschnitt für eine Zeile ganz breit.
func helpKeyCol(s Styles, rows [][2]string, cw int) int {
	limit := min(helpKeyW+4, max(helpKeyW, cw/3))
	kw := helpKeyW
	for _, r := range rows {
		if w := lipgloss.Width(s.Key.Render(r[0])) + 1; w <= limit {
			kw = max(kw, w)
		}
	}
	return kw
}

// splitColumns verteilt die Bereiche in Reihenfolge auf n Spalten, so dass
// die höchste Spalte möglichst niedrig ist.
func splitColumns(h []int, n int) [][]int {
	best, bestMax := [][]int(nil), 1<<30
	var rec func(start, col int, acc [][]int, curMax int)
	rec = func(start, col int, acc [][]int, curMax int) {
		if curMax >= bestMax {
			return
		}
		if col == n-1 || start == len(h) {
			if start < len(h) {
				idx, sum := []int{}, 0
				for i := start; i < len(h); i++ {
					idx = append(idx, i)
					sum += h[i] + 1
				}
				acc = append(acc, idx)
				curMax = max(curMax, sum-1)
			}
			if curMax < bestMax {
				bestMax = curMax
				best = append([][]int(nil), acc...)
			}
			return
		}
		sum := 0
		for end := start; end < len(h); end++ {
			sum += h[end] + 1
			idx := make([]int, 0, end-start+1)
			for i := start; i <= end; i++ {
				idx = append(idx, i)
			}
			rec(end+1, col+1, append(acc, idx), max(curMax, sum-1))
		}
	}
	rec(0, 0, nil, 0)
	return best
}

// Reiter der Hilfe: jeder Abschnitt steht in genau einem Reiter. Vorn ist
// der Reiter mit dem Bereich, aus dem F1 gedrückt wurde.
type helpTabDef struct {
	title string
	secs  []string // Titel der Abschnitte (helpSections)
}

var helpTabs = []helpTabDef{
	{"Terminal", []string{"Terminal", "Suche im Verlauf", "Tunnel", "Host-Übersicht", "Verbindungen", "Container", "Kubernetes", "Dateien", "Gefahren & Aufnahme", "Systemprofil"}},
	{"KI", []string{"Ziel-Modus", "KI fragen", "KI-Begleiter", "Vorgang über mehrere Fenster", "KI-Einstellungen"}},
	{"Manager", []string{"Verbindungs-Manager", "Broadcast", "Netzwerk-Scan"}},
	{"Logs", []string{"Log-Blick", "Sicherheitscheck", "Schlüssel-Inventar", "Steckbrief", "Patch-Runde", "Sitzungsprotokolle", "Aufnahme abspielen"}},
	{"Überall", []string{"Überall", "Befehlspalette", "Aussehen & Tasten", "Maus"}},
}

// helpTabFor: Reiter, in dem der Bereich ctx steht.
func helpTabFor(ctx helpCtx) int {
	for i, t := range helpTabs {
		for _, title := range t.secs {
			for _, sec := range helpSections {
				if sec.title == title && sec.ctx == ctx && ctx != hcNone {
					return i
				}
			}
		}
	}
	return len(helpTabs) - 1 // Überall
}

func helpSectionByTitle(title string) (helpSection, bool) {
	for _, sec := range helpSections {
		if sec.title == title {
			return sec, true
		}
	}
	return helpSection{}, false
}

// helpPick: Auswahl in der Hilfe (F1). Beim Zeichnen zählt helpBlock die
// sichtbaren Zeilen durch und merkt sich, wo die gewählte steht.
type helpPick struct {
	sel   int         // gewählte Zeile (-1 = keine)
	n     int         // Zeilen bisher
	rows  [][2]string // Taste und Beschriftung (übersetzt) je Zeile
	block int         // Abschnitt mit der Auswahl (-1 = keiner)
	line  int         // Zeile der Auswahl im Abschnitt
	cur   int         // Abschnitt, der gerade gezeichnet wird
	mz    *helpMouse  // Maus: Zeilen anklickbar (nil = ohne Zonen)
	m     *modal
}

// helpMouse: Zonen der Hilfe (Reiter, Zeilen, Rad). press drückt eine Taste
// wie die Tastatur (für Doppelklick = ⏎).
type helpMouse struct {
	z     *clickzone.Map
	press func(string) tea.Cmd
}

// helpMatch: passt die Zeile zum Suchtext? Wie die Palette verzeihend
// (Tippfehler, ä/ae); getippte Tasten („alt+e“) nur genau.
func helpMatch(filter, text string) bool {
	f := strings.ToLower(filter)
	if strings.Contains(strings.ToLower(text), f) {
		return true
	}
	if palKeyQuery(filter) != "" {
		return false
	}
	words := strings.Fields(foldText(text))
	s, _ := palScore(filter, palHay{label: words, labelS: foldText(text)})
	return s > 0
}

// helpBlock: ein Abschnitt in Spaltenbreite cw. Beschreibungen brechen um
// statt mit „…“ abgeschnitten zu werden. hp (optional) zählt die Zeilen für
// die Auswahl und hebt die gewählte hervor.
func (s Styles) helpBlock(sec helpSection, ctx helpCtx, cw int, filter string, hp *helpPick) []string {
	head := s.Accent
	if sec.ai {
		head = lipgloss.NewStyle().Foreground(s.T.AI).Bold(true)
	}
	title := head.Render(sec.glyph() + i18n.T(sec.title))
	if sec.key != "" {
		title += " " + keyText(s.Muted, relabelDefault(sec.key, sec.ctx))
	}
	if sec.ctx != hcNone && sec.ctx == ctx {
		title += " " + s.Badge.Render(i18n.T("hier"))
	}
	rows := make([][3]string, 0, len(sec.rows))
	for _, r := range sec.rows {
		k, d := relabelDefault(r[0], sec.ctx), i18n.T(r[1])
		if filter != "" && !helpMatch(filter, k+" "+d+" "+i18n.T(sec.title)) {
			continue
		}
		rows = append(rows, [3]string{k, d, r[1]})
	}
	if len(rows) == 0 {
		return nil
	}
	pair := make([][2]string, len(rows))
	byKey := map[[2]string]string{}
	for i, r := range rows {
		pair[i] = [2]string{r[0], r[1]}
		byKey[pair[i]] = r[2]
	}
	lines := []string{title}
	secKW := helpKeyCol(s, pair, cw)
	for _, r := range sortFKeys(pair, activeKeys.label(actPalette)) {
		chosen := false
		if hp != nil {
			chosen = hp.n == hp.sel
			if chosen {
				hp.block, hp.line = hp.cur, len(lines)
			}
			hp.rows = append(hp.rows, r)
			hp.n++
		}
		k := s.Key.Render(r[0])
		kw := max(secKW, lipgloss.Width(k)+1)
		badge := ""
		if menuFresh[byKey[r]] {
			badge = " " + lipgloss.NewStyle().Background(s.T.OK).Foreground(inkOn(s.T, s.T.OK)).Bold(true).Render(i18n.T("NEU"))
		}
		dw := max(10, cw-kw-lipgloss.Width(badge))
		for i, l := range strings.Split(ansi.Wrap(r[1], dw, " "), "\n") {
			var line string
			if i == 0 {
				line = k + strings.Repeat(" ", kw-lipgloss.Width(k)) + keyText(s.Text, l) + badge
			} else {
				line = strings.Repeat(" ", kw) + keyText(s.Text, l)
			}
			if chosen {
				bar := lipgloss.NewStyle().Background(s.T.Accent).Foreground(inkOn(s.T, s.T.Accent)).Bold(true)
				plain := ansi.Strip(line)
				line = bar.Render(plain + strings.Repeat(" ", max(0, cw-lipgloss.Width(plain))))
			}
			if hp != nil && hp.mz != nil && hp.m != nil {
				// Klick wählt die Zeile, Doppelklick führt sie aus (wie ⏎)
				idx, m, mz := hp.n-1, hp.m, hp.mz
				line = mz.z.Mark(line, clickzone.Action{Click: func(_ tea.Mouse, double bool) tea.Cmd {
					m.helpSel, m.helpFollow = idx, true
					if double {
						return mz.press("⏎")
					}
					return nil
				}})
			}
			lines = append(lines, line)
		}
	}
	return lines
}

func (m *modal) helpView(s Styles, w, h int) string { return m.helpViewZ(s, w, h, nil) }

// helpViewZ: wie helpView, mit Maus-Zonen (Reiter anklicken, Zeile wählen,
// Doppelklick führt aus, Rad blättert).
func (m *modal) helpViewZ(s Styles, w, h int, mz *helpMouse) string {
	avail := dialog{maxW: 160}.innerMax(w)
	if !m.helpTabSet() {
		m.helpTab = helpTabFor(m.ctx) + 1
	}
	tab := m.helpTab - 1

	// Reiterzeile
	var tb strings.Builder
	for i, t := range helpTabs {
		lbl := " " + i18n.T(t.title) + " "
		var r string
		if i == tab && m.filter == "" {
			r = lipgloss.NewStyle().Background(s.T.Accent).Foreground(s.T.Bg).Bold(true).Render(lbl)
		} else {
			r = lipgloss.NewStyle().Background(s.T.Surface2).Foreground(s.T.Muted).Render(lbl)
		}
		if mz != nil {
			i := i
			r = mz.z.Click(r, func(tea.Mouse, bool) tea.Cmd {
				m.helpTab = i + 1
				m.filter, m.scroll, m.helpSel = "", 0, -1
				return nil
			})
		}
		tb.WriteString(r)
		tb.WriteString(" ")
	}
	if m.filter != "" {
		tb.WriteString(s.Accent.Render(" / ") + s.Text.Render(m.filter) + s.Muted.Render(i18n.T("  (alle Reiter)")))
	} else if lipgloss.Width(tb.String())+24 < avail {
		tb.WriteString(s.Muted.Render(i18n.T("  tippen filtert")))
	}
	tabRow := ansi.Truncate(tb.String(), avail, "")

	// Abschnitte: gewählter Reiter, beim Filtern alle
	var secs []helpSection
	if m.filter != "" {
		for _, t := range helpTabs {
			for _, title := range t.secs {
				if sec, ok := helpSectionByTitle(title); ok {
					secs = append(secs, sec)
				}
			}
		}
	} else {
		for _, title := range helpTabs[tab].secs {
			if sec, ok := helpSectionByTitle(title); ok {
				secs = append(secs, sec)
			}
		}
	}
	n := 1
	if avail >= 2*44+helpGap {
		n = 2
	}
	cw := (avail - (n-1)*helpGap) / n
	if n == 1 {
		cw = min(avail, 72)
	}
	var blocks [][]string
	var heights []int
	hp := &helpPick{sel: m.helpSel, block: -1, mz: mz, m: m}
	for _, sec := range secs {
		hp.cur = len(blocks)
		if b := s.helpBlock(sec, m.ctx, cw, m.filter, hp); b != nil {
			blocks = append(blocks, b)
			heights = append(heights, len(b))
		}
	}
	m.helpRows = hp.rows
	if m.helpSel >= len(hp.rows) {
		m.helpSel = len(hp.rows) - 1
	}
	selY := -1 // Zeile der Auswahl im fertigen Text
	var body string
	if len(blocks) == 0 {
		body = keyText(s.Muted, i18n.T("Keine Taste passt. Backspace löscht, Esc leert die Suche."))
	} else {
		var cols []string
		for _, idx := range splitColumns(heights, min(n, len(blocks))) {
			var lines []string
			for j, i := range idx {
				if j > 0 {
					lines = append(lines, "")
				}
				if i == hp.block {
					selY = len(lines) + hp.line
				}
				lines = append(lines, blocks[i]...)
			}
			col := lipgloss.NewStyle().Width(cw).Render(strings.Join(lines, "\n"))
			if len(cols) > 0 {
				cols = append(cols, strings.Repeat(" ", helpGap))
			}
			cols = append(cols, col)
		}
		body = lipgloss.JoinHorizontal(lipgloss.Top, cols...)
	}
	cw = avail
	if n == 1 {
		cw = min(avail, 72)
	}

	note := ""
	if tab == 0 && m.filter == "" { // nur im Reiter Terminal: dort gibt es die Panels
		note = keyText(s.Muted, i18n.T("Esc führt aus jedem Panel zurück ins Terminal."))
	}
	// Warnung mit hängendem Einzug: umbrochene Zeilen beginnen unter dem
	// Text, nicht unter dem roten Schild.
	chip := s.ChipDanger.Render(i18n.T("ROT")) + " "
	ind := lipgloss.Width(chip)
	warnText := keyText(s.Text, i18n.T("Gefährliche Befehle brauchen zweimal ⏎ bzw. zweimal Alt+1…4. ")) +
		s.AI.Render(i18n.T("KI-Vorschläge")) + s.Text.Render(i18n.T(" werden nur eingefügt, nie ausgeführt."))
	warnLines := strings.Split(lipgloss.NewStyle().Width(max(10, cw-ind)).Render(warnText), "\n")
	for i := range warnLines {
		if i == 0 {
			warnLines[i] = chip + warnLines[i]
		} else {
			warnLines[i] = strings.Repeat(" ", ind) + warnLines[i]
		}
	}
	warn := lipgloss.NewStyle().Width(cw).Render(strings.Join(warnLines, "\n"))
	if note != "" {
		note = lipgloss.NewStyle().Width(cw).Render(note)
	}

	// Höhe begrenzen: Fensterrand (2), Rahmen und Abstand (4), Reiterzeile
	// mit Leerzeile (2), Warnung und Hinweis mit Leerzeile davor, Tasten.
	bodyLines := strings.Split(body, "\n")
	foot := "\n\n" + warn
	footH := 1 + lipgloss.Height(warn)
	if note != "" {
		foot += "\n" + note
		footH += lipgloss.Height(note)
	}
	maxBody := max(3, h-2-4-2-footH-2)
	if maxBody < 10 {
		bodyLines = append(bodyLines, strings.Split(foot[1:], "\n")...)
		foot, maxBody = "", max(3, h-2-4-2-2)
	}
	keys := [][2]string{{"←/→", i18n.T("Reiter")}, {"⏎", i18n.T("ausführen")}, {"Esc", i18n.T("schließen")}}
	if m.filter != "" {
		keys = [][2]string{{"⏎", i18n.T("ausführen")}, {"Backspace", i18n.T("Suche kürzen")}, {"Esc", i18n.T("Suche leeren")}}
	}
	info := ""
	if total := len(bodyLines); total > maxBody {
		if selY >= 0 && m.helpFollow { // Auswahl sichtbar halten
			if selY < m.scroll {
				m.scroll = selY
			} else if selY >= m.scroll+maxBody {
				m.scroll = selY - maxBody + 1
			}
		}
		m.helpFollow = false
		m.scroll = max(0, min(m.scroll, total-maxBody))
		bodyLines = bodyLines[m.scroll : m.scroll+maxBody]
		keys = append([][2]string{{"↑↓", i18n.T("wählen")}}, keys...)
		if m.scroll+maxBody < total {
			info = moreBelow()
		}
	} else {
		m.scroll = 0
	}
	bodyText := strings.Join(bodyLines, "\n")
	if mz != nil {
		// Rad: drei Zeilen je Schritt, unabhängig von der Auswahl
		bodyText = mz.z.Mark(bodyText, clickzone.Action{Block: true, Wheel: func(up bool) tea.Cmd {
			if up {
				m.scroll = max(0, m.scroll-3)
			} else {
				m.scroll += 3
			}
			m.helpFollow = false
			return nil
		}})
	}
	return s.dialog(dialog{icon: "?", title: i18n.T("Tastenkürzel"), sub: version.Short(),
		body: tabRow + "\n\n" + bodyText + foot, info: info, keys: keys, width: cw, maxW: 160, minH: m.helpMinH}, w)
}

// helpTabSet: Reiter schon gewählt? (helpTab zählt ab 1, 0 = noch nicht)
func (m *modal) helpTabSet() bool { return m.helpTab > 0 }

func (m *modal) helpKey(key string) (closeIt bool) {
	if !m.helpTabSet() {
		m.helpTab = helpTabFor(m.ctx) + 1
	}
	switch key {
	case "up":
		m.helpSel = max(0, m.helpSel-1)
		m.helpFollow = true
		return false
	case "down":
		m.helpSel = min(len(m.helpRows)-1, m.helpSel+1)
		m.helpFollow = true
		return false
	case "enter":
		if m.helpSel >= 0 && m.helpSel < len(m.helpRows) {
			m.helpGo = 1 // ausführen (helpGoCmd in palfind.go)
		}
		return true
	case "pgup":
		m.scroll = max(0, m.scroll-10)
		return false
	case "pgdown":
		m.scroll += 10
		return false
	case "right", "tab":
		m.helpTab = m.helpTab%len(helpTabs) + 1
		m.filter, m.scroll, m.helpSel = "", 0, -1
		return false
	case "left", "shift+tab":
		m.helpTab = (m.helpTab+len(helpTabs)-2)%len(helpTabs) + 1
		m.filter, m.scroll, m.helpSel = "", 0, -1
		return false
	case "backspace":
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
			m.scroll, m.helpSel = 0, -1
		}
		return false
	case "esc":
		if m.filter != "" {
			m.filter, m.scroll = "", 0
			return false
		}
		return true
	case "space":
		if m.filter != "" {
			m.filter += " "
			return false
		}
		m.scroll += 10
		return false
	}
	// tippen filtert über alle Reiter
	if r := []rune(key); len(r) == 1 && r[0] >= ' ' {
		m.filter += key
		m.scroll, m.helpSel = 0, 0
		return false
	}
	if activeKeys.is(actPalette, key) {
		if m.helpSel >= 0 && m.helpSel < len(m.helpRows) {
			m.helpGo = 2 // in der Palette zeigen
		}
		return true
	}
	// Taste drücken: zeigt, was sie tut (statt die Hilfe zu schließen).
	if !activeKeys.is(actHelp, key) && helpPressable(key) {
		m.filter, m.scroll, m.helpSel = keyLabel(key), 0, 0
		return false
	}
	return true
}

// helpPressable: Tasten, die in der Hilfe nachgeschlagen statt als
// „schließen“ verstanden werden: mit Strg/Alt oder F-Tasten.
func helpPressable(key string) bool {
	if strings.HasPrefix(key, "ctrl+") || strings.HasPrefix(key, "alt+") {
		return true
	}
	k := strings.TrimPrefix(key, "shift+")
	return len(k) >= 2 && k[0] == 'f' && strings.Trim(k[1:], "0123456789") == ""
}
