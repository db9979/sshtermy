# <img src="assets/icon/sshtermy-128.png" alt="sshTermy-Icon" width="48" height="48" align="top"> sshTermy

🇬🇧 [English version](README.md) · 🇩🇪 Deutsch

**SSH-Terminal mit KI-Copilot** für Windows 11 ARM64, Windows x86 (32/64 Bit), macOS und Linux.
*Idee: Dominik Bornhäußer*

[![Buy Me a Coffee](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-unterst%C3%BCtzen-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/zquu1xu570)

Gefällt dir sshTermy? Über den Button oben, im Über-Dialog (F12 → `b`) oder nach jedem Update (die Seite öffnet sich dann einmal von selbst im Browser) kannst du einen Kaffee spendieren.

![Ziel-Modus](docs/bilder/03-ziel-modus.png)

sshTermy ist eine schlanke Terminal-Anwendung (TUI, eine einzige Datei, ~9 MB, kein Installer, kein cgo) mit:

- **Verbindungs-Manager** mit verschlüsseltem Store (AES-256-GCM, Argon2id, unter Windows zusätzlich DPAPI)
- **echtem SSH-Terminal** (xterm-256color, Truecolor, vim/htop/tmux, Scrollback, Tabs, Jump-Host)
- **Auto-Reconnect**: reißt die Leitung ab (WLAN, VPN, Standby), verbindet sshTermy die Sitzung von selbst neu, startet laufende Tunnel wieder und hängt tmux/screen wieder an (abschaltbar über die Palette). Nach **Ruhezustand oder Netzwechsel** (anderes WLAN, VPN an/aus) prüft sshTermy jede Leitung binnen Sekunden, statt auf den Keepalive-Ablauf zu warten; solange gar kein Netz da ist, wartet es, ohne Versuche zu verbrauchen. Ein sauberes `exit` oder `logout` schließt den Tab dagegen gleich (der letzte führt zurück in den Manager)
- **Feste Sitzung** (Idee: Dominik Bornhäußer): pro Verbindung beim Verbinden immer in dieselbe tmux-/screen-Sitzung, auch von einem anderen Rechner aus. Laufen schon andere Sitzungen, fragt sshTermy, welche. Gleicher Sitzungsname in zwei Tabs oder auf zwei Rechnern = gespiegelter Bildschirm; „nur zuschauen“ hängt tmux schreibgeschützt an. Die Palette öffnet einen zweiten Tab zum Zuschauen oder kopiert einen `ssh … tmux attach -r`-Befehl für Kollegen. Nicht bei Switches, Telnet und Konsole.
- **Mac-App**: `sshTermy.app` ist eine richtige Mac-App (Universal: Apple Silicon und Intel) mit eigener **Menüleiste** (sshTermy, Ablage, Bearbeiten, Darstellung, KI, Fenster, Hilfe), Dock-Symbol und den gewohnten Kürzeln: ⌘N neuer Tab, ⌘W Tab schließen, ⌘, Einstellungen, ⌘Q beenden (fragt bei offenen Verbindungen; ⌘Q noch einmal = beenden), ⌘H ausblenden, ⌘M ins Dock, ⌘V einfügen, ⌘+ / ⌘− / ⌘0 Schriftgröße, ⌃⌘F Vollbild. Die Menüs zeigen die sshTermy-Tasten (⌘ = Alt, F1 … F12) und folgen der eigenen Tastenbelegung und der Sprache; die Taste tut genau dasselbe wie der Menüeintrag. Installation mit `brew install --cask sshtermy`, dem Einzeiler oder `sshtermy_macos_app.zip` aus den Releases; eine App vom älteren Installer zieht beim nächsten Start selbst auf den neuen Aufbau um
- **Eigenes Fenster** (ohne Terminal): Doppelklick auf `sshtermy.exe` im Explorer, `sshTermy.app` auf dem Mac oder `sshtermy -window`, und sshTermy öffnet ein eigenes Fenster mit eingebauter Cascadia Mono samt Nerd-Font-Symbolen und Emoji. Bilder vom Server erscheinen pixelgenau, ins Fenster gezogene Dateien werden zum Hochladen angeboten, ⇧F10 holt einen Tab in ein zweites eigenes Fenster (der Verlauf geht mit; Mausrad, ⇧Bild↑/⇧Bild↓, ⇧Pos1/⇧Ende blättern auch dort). Alle Tasten kommen an (Alt+⏎, ⇧F1 … ⇧F12, Strg+Leertaste), Strg+⇧V oder ⇧Einfg fügen ein (Windows auch Strg+V, Mac ⌘V), Strg + / Strg − / Strg 0 oder Strg + Mausrad ändern die Schriftgröße (wird gemerkt), F11 schaltet Vollbild um. Rahmen, Balken und Kurven malt das Fenster als **echte Grafik**: runde Rahmen mit weichem Schatten, Belegungsbalken als abgerundete Pillen, Tasten, Knöpfe, Marken und Auswahlbalken als runde Chips, die Live-Kurven der Host-Übersicht (F6) und der Container als glatte Fläche mit Farbverlauf. Ausgabe vom Server (htop, mc …) bleibt Zeichen für Zeichen, wie sie ist; abschalten über Palette › Einstellungen › „Fenster: echte Grafik“ oder `SSHTERMY_NO_GFX=1`. Alles steht in **einer Schrift** (Cascadia Mono) und einem Stil: Menüsymbole sind echte Bildsymbole aus der eingebauten Nerd Font, etwas größer gezeichnet, Tasten in der Fußzeile sehen alle gleich aus („F1 Hilfe“), Leisten sind ruhige, einfarbige Flächen. Die Proportionalschrift **Inter** für Menüs und Panels gibt es weiter als Schalter (Palette › Einstellungen › „Fenster: Menüschrift Inter“; `SSHTERMY_NO_PROSE=1` schaltet sie fest ab). Mit Palette „Bewegung“ gleiten Popups weich herein und blenden wieder aus, das Mausrad schiebt den Verlauf pixelweise statt in Sprüngen, und ein Farbschema-Wechsel blendet über (`SSHTERMY_NO_MOTION=1` schaltet nur die Bewegung im Fenster ab). Das Fenster startet standardmäßig im **Vollbild**; Palette › Einstellungen › „Fenster beim Start“ stellt auf maximiert oder „wie zuletzt“ um (Größe und Position werden gemerkt). Die System-Titelleiste des Fensters übernimmt die Grundfarbe des aktuellen Themes (genau unter Windows 11 und auf dem Mac, dunkel oder hell unter Windows 10 und Linux) und zieht bei einem Theme-Wechsel mit. Im Terminal gestartet läuft sshTermy wie bisher im Terminal; `-tui` erzwingt das
- **Lokale Shell** (Alt+L): deine eigene PowerShell (Windows, über ConPTY), zsh oder bash (macOS/Linux) als Tab, mit KI-Hilfe, Ziel-/Agent-/Plan-Modus, geteilter Ansicht, Tabs und Sitzungsprotokoll. Gefahren-Check und Agent-Stufen gelten auch auf dem eigenen Rechner; der Agent legt seine Skripte in `~/.sshtermy-agent` ab. Oder als Verbindung speichern („Verbindung über: Lokal“) mit eigener Shell (`pwsh`, `cmd`, `wsl`, `bash -l` …) und Startordner
- **PowerShell-Fernzugriff (WinRM)**: auf Windows-Server einloggen wie mit `Enter-PSSession`, ohne SSH auf dem Server („Verbindungsart: PowerShell“, Port 5985/5986). NTLM auch für Domänenkonten, Kerberos für Server ohne NTLM, Nachrichten über HTTP verschlüsselt, oder HTTPS; eigene Eingabezeile mit Verlauf, Tab-Ergänzung vom Server und mehrzeiliger Eingabe. Die KI schlägt PowerShell-Befehle vor, der Gefahren-Check nimmt die Windows-Regeln. Palette: `Enter-PSSession srv01` oder `winrm admin@srv01`
- **Desktop (RDP/VNC)** (Alt+D, Rechtsklick im Manager, Palette „Desktop“): öffnet für die Verbindung das Remotedesktop- bzw. VNC-Programm des Rechners: unter Windows `mstsc`, auf dem Mac die *Windows App* (RDP) oder die Bildschirmfreigabe (VNC), unter Linux Remmina, FreeRDP oder TigerVNC. Bei SSH-Verbindungen läuft der Desktop **verschlüsselt durch genau diese SSH-Verbindung** (zu `localhost:3389` bzw. `:5900` am Server, wie `ssh -L`), bei PowerShell-Verbindungen mit Jump-Host durch den Jump-Host, sonst direkt. Ein offener Tab der Verbindung wird mitbenutzt (keine zweite Anmeldung, der Tunnel steht in F4), und der Tunnel schließt sich von selbst, wenn das Desktop-Fenster zu ist. Windows (PowerShell-Verbindung, Tag `windows` oder erkanntes System) bekommt RDP, alles andere VNC; das Feld *Desktop* unter Erweitert ändert das (`rdp`, `vnc:5901`, `rdp:3390 direkt`, `aus`)
- **In VS Code öffnen** (Alt+P, Rechtsklick im Manager, Rechtsklick auf einen Ordner in F5): öffnet den Server in Visual Studio Code mit der Erweiterung *Remote - SSH*, im Ordner, in dem das Terminal gerade steht. VS Code verbindet sich selbst; sshTermy schreibt die Verbindung samt Jump-Host-Kette (als `ProxyJump`) in `~/.ssh/sshtermy_config` und trägt nach einmaliger Rückfrage oben in `~/.ssh/config` die Zeile `Include sshtermy_config` ein (deine übrigen Einträge bleiben). Schlüsseldateien werden eingetragen, Passwörter und eingebettete Schlüssel bleiben in sshTermy (VS Code fragt dann selbst oder nimmt den SSH-Agenten). Geht auch für die lokale Shell (öffnet deren Ordner)
- **Fehlerverzeihend im Alltag**: Strg+Q und das Schließen des Fensters fragen nach, wenn noch Verbindungen offen sind; Verbindung, Ordner oder Runbook löschen geht sofort, ein Hinweis bietet 10 Sekunden lang **Rückgängig** an (Strg+Z im Manager oder Klick); **Strg+T im Verbindungsformular testet** Erreichbarkeit, Host-Key und Anmeldung vor dem Speichern; Esc in einem Formular fragt nach, bevor Änderungen verloren gehen; fehlgeschlagene Verbindungen sagen **in Klartext**, was los ist und was hilft („Anmeldung abgelehnt“, „Keine Antwort von sw1:22 … VPN oder Jump-Host?“, `e` bearbeitet die Verbindung), der Originalfehler steht grau darunter. Zeigt ein Server einen **neuen Host-Key** (Neuinstallation, Werksreset), vergleicht `k` alten und neuen Fingerprint und übernimmt den neuen nach zweiter Bestätigung. Haben Client und Server kein gemeinsames **SSH-Verfahren**, nennt die Karte die Stufe (Schlüsseltausch, Host-Key, Verschlüsselung, MAC) und was der Server anbietet; `c` kopiert die Details für den Admin des Geräts
- **Einfacher Modus** (Palette › Einstellungen › Allgemein): blendet Profi-Funktionen (Broadcast, Netzwerk, Team, Agent, Aufzeichnung, MCP, Audit …) aus Palette-Übersicht, Einstellungen und Tastenzeile aus; die Suche in der Palette findet weiter alles
- **Schnellverbinden**: `user@host:port` oder `ssh -p 2222 user@host` in die Palette tippen, ohne die Verbindung anzulegen (Agent/Standard-Keys, sonst Passwort)
- **Mehrere Verbindungen auf einmal ändern**: Im Manager markiert die Leertaste eine Verbindung, `*` alle sichtbaren (mit Suche oder `#tag` also alle Treffer). Danach gelten `e` (Sammeländerung: Tags hinzufügen oder entfernen, Benutzer, Schutz, Farbe), `v` (verschieben) und `d` (löschen, mit Rückgängig) für alle markierten; Esc hebt die Auswahl auf.
- **Aufgaben je Verbindung oder Ordner** (`u` im Manager, Alt+A im Terminal): offene Arbeiten mit Fälligkeit („Zertifikat erneuern bis 12.12.“). ⏎ startet eine Aufgabe als Ziel im offenen Tab der Verbindung (Ziel- oder Agent-Modus, wie zuletzt gewählt); danach steht sie „zur Abnahme“ mit der Meldung der KI und dem Befund der Gegenprüfung, `a` hakt sie ab. Ordner-Aufgaben gelten für jede Verbindung darin (⇧N legt eine an). Die Detailspalte im Manager zeigt offene und fällige Aufgaben, beim Start erinnert eine Meldung an fällige. Gehen mit dem Sync, nie in ein Team-Paket.
- **Notiz je Verbindung**: ein freies Feld nur für dich (Ansprechpartner, Wartungsfenster, Standort). Steht im Manager rechts, die Suche findet es, an die KI geht es nie. Die „KI-Notizen“ bleiben das Feld für Hinweise an die KI.
- **Startbefehl je Verbindung** (Formular › Erweitert): wird nach dem Anmelden einmal sichtbar eingetippt, z. B. `cd /srv/app` oder `sudo -i`. Gefährliche Befehle lehnt das Formular ab; aus einem Team-Paket wird ein Startbefehl nie übernommen.
- **Wake-on-LAN**: Ein ausgeschalteter Rechner im eigenen Netz lässt sich aus dem Manager wecken (Klick auf „Wake-on-LAN senden“, Palette „aufwecken“ oder `w` im getrennten Tab). Die MAC-Adresse merkt sich sshTermy beim ersten Verbinden von selbst oder du trägst sie unter Erweitert ein.
- **Platzhalter in Schnellbefehlen**: `systemctl restart {{dienst}}` fragt beim Ausführen nach dem Wert, `{{dienst:nginx}}` schlägt einen vor; der letzte Wert steht beim nächsten Mal schon da. Macht erst der eingesetzte Wert den Befehl gefährlich, fragt sshTermy nach.
- **Zurückblättern**: Mausrad oder ⇧Bild↑ / ⇧Bild↓ blättern im Verlauf, ⇧Pos1 springt an seinen Anfang, ⇧Ende oder Esc zurück nach unten. Neue Ausgabe schiebt die Ansicht beim Lesen nicht weg. Solange man zurückgeblättert hat, zeigt eine **Leiste am rechten Rand**, wo man steht und wo Befehle liegen (• ok, × Fehler); ein Klick springt hin, und die Kopfzeile zählt die **neuen Zeilen**, die inzwischen kamen
- **Wer auf dich wartet**: Ein Tab, der auf ein Passwort, eine `[j/N]`-Frage, eine Taste oder im Pager (`--More--`) wartet, bekommt ein `?` in der Tab-Leiste; Alt+G springt zum nächsten Tab, der wartet oder sich gemeldet hat. **KI-Coding-Agenten** im Tab (Claude Code, Codex, Gemini CLI, OpenCode, Copilot CLI, Cursor Agent, Qwen Code) werden erkannt: Der Tab zeigt, ob der Agent arbeitet, auf deine Freigabe wartet (`◆`, dazu eine Desktop-Meldung) oder fertig ist. Die Tab-Liste (Alt+T) zeigt den Zustand als Text.
- **Übersicht: wartet, läuft, zuletzt** (Alt+B, auch im Manager): ein Fenster über alle Tabs. *Wartet auf dich*: Agent oder Ziel wartet auf Freigabe oder Antwort, ein Programm auf eine Eingabe, ein KI-Coding-Agent auf Freigabe. *Läuft*: Agenten, Ziele, lange Befehle, KI-Coding-Agenten und Zeitpläne. *Zuletzt (24 h)*: fertige lange Befehle, Ziele und Zeitplan-Läufe mit ✓/×. ⏎ springt zum Tab oder zeigt den Lauf.
- **Klick auf die Desktop-Meldung** (Linux; unter Windows und macOS, wenn du sshTermy nach vorn holst) springt direkt in den Tab, um den es ging.
- **Tabs vom letzten Mal**: Beim Start bietet sshTermy an, die Tabs (mit geteilter Ansicht) der letzten Sitzung wieder zu öffnen; Befehlspalette › „Tabs vom letzten Mal“ stellt auf immer oder nie.
- **Ausgabe vom letzten Mal und „Zuletzt geschlossen“**: Öffnet sshTermy einen Tab wieder (nach dem Neustart oder aus der Liste der zuletzt geschlossenen Tabs: Rechtsklick auf einen Tab oder Palette *Zuletzt geschlossene Tabs*), steht über der neuen Sitzung gedämpft, was zuletzt darin lief, bis 200 Zeilen mit einer Trennlinie. Die Zeilen kommen aus dem verschlüsselten Sitzungsprotokoll; ist es aus, bleibt der Tab leer.
- **Hintergrunddienst** (Befehlspalette › „Hintergrunddienst“, wenn sshTermy in einem Terminal läuft): Sitzungen laufen weiter, wenn du das Terminalfenster schließt; `sshtermy` erneut starten hängt sich wieder an. Strg+Q bietet dann neben Beenden `a` = abkoppeln (Fenster zu, Sitzungen laufen weiter).
- **Zwischenablage-Verlauf** (Alt+Y): die letzten neun Dinge, die du in sshTermy kopiert hast (Markierung, Panel-Text, Befehle, Pfade, OSC 52 vom Server), als Liste; ⏎ oder die Ziffer fügt am Prompt ein (mit Einfügeschutz). Nur im Speicher, bis sshTermy endet; Zeilen, die nach Passwort, Token oder Schlüssel aussehen, kommen nie hinein.
- **Im Web suchen**: Rechtsklick auf eine Markierung zeigt ein kleines Menü: *Kopieren* (wie bisher, ⏎), *Im Web suchen* (z. B. eine Fehlermeldung), *Einfügen*. Gesendet wird nur der markierte Text ohne Passwörter, höchstens 300 Zeichen; die Suchmaschine (DuckDuckGo, Google, Bing, Startpage, Ecosia) stellst du in der Palette ein („Suchmaschine“).
- **Markieren per Tastatur** (Alt+C): mit Pfeilen oder hjkl bewegen, `w`/`b`/`e` wortweise, `v` beginnt die Markierung, `V` ganze Zeilen, `y` kopiert, Esc beendet.
- **Bildschirm leeren** (Alt+X): leert Bildschirm und Verlauf, die Eingabezeile bleibt (auch in der Befehlspalette).
- **Eigene Kopfzeilen-Felder**: Die Kopfzeile zeigt auf Wunsch die Uhrzeit und die erste Zeile eines eigenen Befehls, etwa `git -C ~/repo branch --show-current` oder `cat /sys/class/power_supply/BAT0/capacity` (Befehlspalette › „Kopfzeile“; läuft alle 30 s, `@60` am Ende ändert das).
- **Über mehrere Seiten markieren**: Zieht man beim Markieren über den oberen oder unteren Rand des Terminals, blättert es weiter, solange die Maus dort bleibt (je weiter weg, desto schneller), und die Markierung wächst mit; ⇧+Klick erweitert eine bestehende Markierung bis zur Klickstelle, auch nach dem Blättern mit dem Rad. Geht auch in tmux: sshTermy blättert dort im Copy-Mode und holt den Text vom Server, wenn er über den Bildschirm hinausreicht.
- **Suche über alle Tabs** (Alt+S): ein Suchbegriff, die Treffer aus dem Verlauf aller offenen Tabs in einer Liste; ⏎ springt in den Tab an genau diese Zeile.
- **Befehle als Blöcke**: Alt+Bild↑ / Alt+Bild↓ springt im Verlauf von Befehl zu Befehl, Alt+O listet die Befehle des Tabs (mit Uhrzeit, Dauer, ✓/×): ⏎ springt hin, Strg+C kopiert genau diese Ausgabe, Strg+K gibt Befehl und Ausgabe an „KI fragen“, Strg+L zeigt sie groß.
- **Neuer Tab über den Manager**: `+` in der Tab-Leiste, Alt+N oder ein Klick aufs Logo `>_ sshTermy` öffnet den Verbindungs-Manager mit Ordnern, Suche und Tags; die gewählte Verbindung (⏎ oder Doppelklick) öffnet sich in einem zusätzlichen Tab, die bisherigen Tabs bleiben offen. Esc führt ohne neuen Tab zurück.
- **Tabs mit der Maus ziehen**: Ein Tab lässt sich in der Tab-Leiste an eine andere Stelle ziehen.
- **Alles mit der Maus**: Jedes Menü und Fenster lässt sich per Klick öffnen und wieder verlassen. Tasten in Hinweisen, Meldungen und Dialogen („p, dann o“, „Esc bricht ab“, „Strg+C“) stehen als kleine Tasten-Knöpfe da, genau wie in der Fußzeile. „Esc zurück“ bleibt auch im schmalen Fenster in der Fußzeile klickbar, das Mausrad blättert in allen Listen und Ergebnisfenstern (Config-Diff, Sicherheitscheck, Protokolle, Log-Blick …), die Seitentaste „Zurück“ der Maus wirkt überall wie Esc, ein Rechtsklick ins Leere führt im Befehlsmenü eine Ebene zurück, ein Klick daneben schließt Ergebnisfenster. In der Hilfe (F1) wechselt ein Klick den Reiter, ein Klick wählt eine Zeile, ein Doppelklick führt sie aus. Im Manager zeigt ein Rechtsklick auf die freie Fläche Neue Verbindung, Neuer Ordner, Importieren, Netz scannen, Tag-Filter und alle Ordner zu/auf; Ordner und Verbindungen haben im Rechtsklick-Menü auch „Aufgaben …“ und „Neuer Ordner hier …“
- **Fertig im Hintergrund**: Ein Befehl, der 10 s oder länger in einem verdeckten Tab lief, markiert den Tab (✓ / ×) und meldet sich mit einer Einblendung; ist das sshTermy-Fenster im Hintergrund, kommt zusätzlich eine Desktop-Benachrichtigung (Windows, macOS, Linux). Die Terminal-Glocke markiert den Tab ebenso. Beides ist in der Palette abschaltbar
- **Handy-Meldungen** (Palette *Handy-Meldungen*: ntfy, Gotify oder Webhook): Was als Desktop-Meldung kommt (langer Befehl fertig, Zeitplan gelaufen, Logwache, Farbregel mit `!`, Programm oder KI-Agent wartet auf dich, Gegenprüfung mit Zweifel), geht zusätzlich aufs Handy, wenn du nicht am Rechner bist: Fenster im Hintergrund, gesperrt oder 5 Minuten keine Taste. Der Text läuft durch den Geheimnisfilter, gesperrt steht kein Befehl darin; Fehler und Wartendes kommen mit hoher Priorität. Nach dem Einrichten kommt eine Probemeldung. Geht mit dem Sync; schicken tut nur der Rechner, auf dem du sie eingerichtet hast (im Menü auf „alle Rechner“ umschaltbar), damit nichts doppelt kommt.
  **Freigabe vom Handy** (nur ntfy, Schalter *Freigabe vom Handy* im selben Menü): Wartet der Agent oder der Ziel-Modus auf deine Freigabe, während du weg bist, zeigt die Meldung den Befehl und zwei Knöpfe, *Einmal erlauben* und *Ablehnen*. Die Antwort geht ans Antwort-Thema (`…/thema-antwort`), sshTermy holt sie innerhalb von Sekunden ab und macht weiter (Ablehnen bittet die KI um etwas anderes). Jeder Knopf passt nur zu genau diesem Schritt: Hast du inzwischen am Rechner entschieden, bewirkt die Antwort nichts. Nie vom Handy: Gefahrenbefehle (auch eine Zeile im Skript), Befehle, die Geheimnisse lesen, Rückfragen der KI, der Start eines Plans, und nichts, solange sshTermy gesperrt ist. Im Sitzungsprotokoll steht „Freigabe vom Handy“.
- **Agent-Weiterleitung** pro Verbindung (wie `ssh -A`): `git pull`, `ssh` und `scp` auf dem Server nutzen deine lokalen Keys aus ssh-agent, Pageant oder dem Windows-OpenSSH-Agent, die Keys verlassen deinen Rechner nie
- **X11-Weiterleitung** pro Verbindung (wie `ssh -X`): Grafische Programme vom Server öffnen sich hier; braucht lokal einen X-Server (XQuartz, VcXsrv, WSLg), das X-Cookie verlässt deinen Rechner nie
- **FIDO2-Sicherheitsschlüssel** (`id_ed25519_sk`, `id_ecdsa_sk`, z. B. YubiKey) werden direkt genutzt; sshTermy sagt dir, wann du den Schlüssel berühren musst (braucht OpenSSH ssh-agent/ssh-add)
- **Aktuelle Verschlüsselung:** Schlüsseltausch mit ML-KEM (`mlkem768x25519`, quantensicher), sobald der Server es kann. Alte Geräte, die nur SHA-1/CBC sprechen, verbinden weiter, sshTermy zeigt dann aber einen gelben Hinweis, und die Host-Übersicht (F6) nennt die alten Verfahren unter „SSH“ (sonst z. B. „… · quantensicher“)
- **Passwortmanager statt gespeicherter Passwörter**: Im Verbindungsformular „Passwort aus“ und (unter Erweitert)
  „2FA-Code aus“: `op://Tresor/Eintrag/password` (1Password CLI), `bw:Eintrag` (Bitwarden CLI), `keepassxc:Datei.kdbx:Eintrag`
  (KeePassXC, fragt das Datenbank-Passwort), `pass:Name` oder `cmd:Befehl`. Fragt ein Server nach einem Einmalcode
  („Verification code“), holt sshTermy den TOTP-Code aus derselben Quelle, auch nach einer Anmeldung mit Key.
  Gespeichert wird nur der Verweis, nie das Passwort
- **Kerberos/GSSAPI-Anmeldung** (Anmeldung `kerberos`): Nutzt das Ticket der Firmen-Domäne aus der Windows-Anmeldung oder `kinit`, ohne Passwort; ohne Ticket fragt sshTermy wie gewohnt nach dem Passwort
- **Bilder im Terminal**: Sixel (`img2sixel`, `chafa -f sixel`, gnuplot), das kitty-Grafikprotokoll (`kitty +kitten icat`, `viu`, `timg`) und iTerm2-Bilder (`imgcat`) erscheinen als farbige Halbblöcke direkt im Text, in jedem Terminal mit 24-Bit-Farbe, im Verlauf und in der geteilten Ansicht. Zwei Pixel pro Zelle: Diagramme und Fotos sind erkennbar, nicht pixelgenau. In kitty, Ghostty und im eigenen Fenster von sshTermy erscheinen die Bilder stattdessen pixelgenau (kitty-Grafik mit Unicode-Platzhaltern, sie wandern also weiter mit dem Text; aus mit `SSHTERMY_NO_PIXELS=1`)
- **Zwischenablage vom Server (OSC 52)**: Was du in tmux oder vim auf dem Server kopierst, landet in deiner lokalen Zwischenablage. Lesen kann der Server sie nie
- **Geteilte Ansicht** (Strg+T): bis zu sechs Sitzungen gleichzeitig in sieben Aufteilungen, Größe per Maus oder Alt+⇧+Pfeil, Zoom auf einen Bereich (Alt+Z), Bereiche per Titel tauschen, andere Bereiche auf Wunsch abdunkeln. Die Aufteilung übersteht Updates; **Arbeitsplätze** (w im Manager) speichern Aufteilung und Verbindungen zum Wiederöffnen mit einem Klick, „Zuletzt“ merkt sich sshTermy beim Beenden selbst, `g` auf einem Ordner öffnet alle Verbindungen darin als Raster
- **Panel links, rechts oder unten**: Das Seitenpanel (Ziel, KI fragen, Begleiter, Tunnel, F6) steht rechts, links oder unten (Palette *Seitenpanel andocken*); den Rand zum Terminal ziehst du mit der Maus breiter oder höher, sshTermy merkt sich die Größe. In breiten Fenstern stehen **F5 und der Log-Blick neben dem Terminal** statt darüber (Palette *F5 und Log-Blick neben dem Terminal*): Klick ins Terminal tippt dort weiter, F5 holt die Dateien wieder nach vorn. In der geteilten Ansicht zeigt die **Titelzeile jedes Bereichs** Ordner, letzten Befehl mit Ergebnis und Dauer (✓ 2 s, × 1) und die Last, wenn F6 sie kennt.
- **Eingabe an alle geteilten Bereiche** (Alt+I in der geteilten Ansicht): Was du tippst, geht live an jeden sichtbaren Host, z. B. dieselbe Änderung auf vier Switches. Enter geht nur durch, wenn die Zeile auf keinem Host gefährlich ist
- **SSH-Zertifikate**: Von einer Firmen-CA signierte Keys (`id_ed25519-cert.pub` neben dem Key oder ein eigener Pfad in der Verbindung) werden automatisch genutzt; ein abgelaufenes Zertifikat meldet sshTermy mit Datum
- **Dateien direkt im Terminal (trzsz)**: `tsz datei` auf dem Server lädt in deinen Downloads-Ordner (sshTermy fragt vorher und überschreibt nie eine vorhandene Datei), `trz` lädt hoch; klappt auch nach `sudo su`, über mehrere Sprünge und auf Geräten ohne SFTP. ZMODEM (`sz`/`rz`) wird erkannt und mit Hinweis abgebrochen, statt zu hängen
- **Bildschirmsperre**: Palette „Jetzt sperren“ oder automatisch bei Leerlauf (5/15/30/60 min). Offene Sitzungen laufen hinter der Sperre weiter, nur das Master-Passwort entsperrt. **Master-Passwort ändern** (Palette → Einstellungen › Sicherheit) schaltet auch die Windows-Anmeldung (DPAPI) nachträglich ein oder aus
- **Eine Kopfzeile**: links Logo und Tabs, rechts der Zustand der aktiven Sitzung (wer@wo, Verbindungsdauer, Latenz, Zeichensatz, Ziel, Tunnel, KI) und Warnungen wie root; Produktiv-Hosts (Gruppe/Tag „Produktion“, „prod“, „live“) tragen eine rote Marke **▲ PRODUKTIV** (auch über jedem Bereich der geteilten Ansicht). Alle Marken haben nur zwei Formen: grau mit farbiger Schrift für Zustände, getönt für Warnungen (Produktiv, LABOR/TEST, root, Aufnahme, Schutz aus, Agent wartet). Die Überwachung nennt nur dann einen Wert, wenn eine Grenze überschritten ist („▲ /srv/data 92 %“), sonst steht dort ein kleines ▤, das F6 öffnet. Wird es eng, fallen rechts erst Details weg, dann kürzen sich die Tabnamen. Version und „Idee: Dominik Bornhäußer“ stehen im Über-Fenster (F12) und im Startbild
- **F-Tasten-Leiste** unten wie in klassischen Werkzeugen: `1Hilfe 2Ziel 3KI 4Tunnel 5Dateien 6Host …`, die Ziffer zum Anklicken oder Drücken
- **Dateien (F5)**: SFTP über dieselbe Verbindung, links lokal, rechts Server (öffnet im Ordner, in dem du im Terminal gerade bist: per OSC 7 der Shell oder aus dem Prompt `user@host:/pfad$`, sonst im Home-Ordner), Dateien und Ordner hoch- und herunterladen, mit der Maus auf die andere Seite ziehen, mehrere mit der Leertaste markieren. Dateien aus Explorer/Finder ins Fenster ziehen lädt sie hoch, auch direkt im Terminal. Beim Kopieren zeigt ein Balken Prozent, MB/s, Restzeit und „Datei 2 von 5“, dazu eine kleine Tempo-Kurve. **Keine Berechtigung** (z. B. Hochladen nach `/opt/…`): sshTermy fragt, ob es mit sudo wiederholen soll (j zweimal, jede Verbindung gilt als produktiv), und kopiert dann über einen eigenen Zwischenordner und `sudo cp`; genauso bei Herunterladen, Löschen, Umbenennen, Rechten, neuem Ordner und Speichern aus dem eigenen Editor. sudo-Passwort: Anmeldepasswort, Schlüsselbund oder Abfrage; es steht nie in der Befehlszeile
- **Dateien mit der Maus**: Doppelklick auf eine Datei zeigt sie direkt in sshTermy (Zeilennummern, Farben, Rad blättert, Ziehen markiert und kopiert, `/` sucht, `f` liest mit wie `tail -f`, `w` bricht um; große Dateien lädt er am Anfang und am Ende). Bilder, PDFs und Office-Dateien öffnen sich mit dem Standardprogramm deines Rechners (Server-Dateien werden vorher heruntergeladen). Programme und Skripte (`.exe`, `.bat`, `.ps1`, `.lnk`, `.sh` …) fragen vorher nach, und ein Dateiname vom Server mit Pfadteilen (`..\`) wird nie heruntergeladen. Ein Einfachklick zeigt den Anfang einer Textdatei unter der Liste (`v` schaltet das aus). Rechtsklick öffnet ein Menü: ansehen, bearbeiten, mit Standardprogramm öffnen, kopieren, herunter-/hochladen nach …, umbenennen (`F2`), Rechte ändern, Pfad kopieren (`y`), im Terminal hierhin `cd`, löschen. Ein Klick auf einen Teil des Pfads (/ › etc › nginx) springt dorthin, Knöpfe für ↑ ~ neu laden, neuer Ordner und versteckte Dateien, ein Klick auf einen Spaltenkopf sortiert (`s`), Strg+Klick markiert einzeln, Umschalt+Klick einen Bereich, die Zurück-Taste der Maus geht eine Ebene hoch
- **Dateien wie im Dateimanager (F5)**: `d`/Entf legt in den **Papierkorb** (Server und Linux: `~/.local/share/Trash` wie Dateimanager und trash-cli, Mac: `~/.Trash`), `Strg+Z` holt zurück, `⇧D` löscht endgültig. **Packen und Entpacken** direkt auf dem Server ohne Herunterladen: `z` packt als `.tar.gz`/`.zip`/`.tar`, `u` entpackt in einen neuen Ordner daneben (lokal macht es sshTermy selbst, Archive mit `../` werden abgewiesen). **Datei finden** `/`: unscharf im ganzen Ordnerbaum ab hier („ngcf“ findet `nginx.conf`), ⏎ springt hin. **Platzfresser**: `i` rechnet die Ordnergrößen aus und sortiert die größten nach oben, `⇧I` findet doppelte Dateien (gleiche Prüfsumme) und zeigt, wie viel Platz frei würde. **Orte** `g` (oder ♦ in der Pfadleiste): gemerkte Ordner (`m`), Home, `/`, `/var/log`, `/etc` …, eingehängte Laufwerke, Papierkorb und zuletzt besuchte Ordner; im breiten Fenster als Leiste links; `Alt+←/→` springt zum vorigen/nächsten Ordner. **Viele umbenennen** mit `⇧F2`: die Namen kommen als Liste in den eigenen Editor, nach dem Speichern zeigt sshTermy die Änderungen oder pro Zeile, was nicht geht; Tauschen geht, bei Fehlern wird alles zurückgedreht. **Ausschneiden/Einfügen** `x`/`p`: auf derselben Seite verschieben, auf die andere Seite kopieren und danach das Original löschen. **Vorschau** zeigt jetzt auch Ordnerinhalt, Archivinhalt, Bildgröße, Markdown farbig, CSV als Tabelle (`t` im Betrachter schaltet um) und Schlüsselwörter je Programmiersprache
- **Server-Datei im eigenen Editor**: `e` in F5 (Server-Seite) oder Palette „Server-Datei im eigenen Editor öffnen“ mit Pfad öffnet die Datei in VS Code, Notepad++, TextEdit … auf deinem Rechner; jedes Speichern lädt sie über dieselbe Verbindung zurück (Besitzer und Rechte bleiben). Editor einstellen: Palette → Einstellungen › „Editor für Server-Dateien“ (z. B. `code --new-window`)
- **Farbregeln für die Ausgabe**: Text ohne eigene Farbe wird eingefärbt, Fehler rot, Warnungen gelb, ok/up grün, IP-Adressen blau, MAC-Adressen lila, Switch-Syslog (`%LINK-3-UPDOWN`) nach Schwere; nie in vim/htop. Eigene Regeln „farbe muster“ (Farben deutsch oder englisch; Palette → „Farbregeln für die Ausgabe“); mit `!` davor meldet sich sshTermy, wenn das Muster in einem verdeckten Tab auftaucht (Tab bekommt ein `!`, Einblendung, auf Wunsch Desktop-Meldung)
- **Host-Übersicht (F6)**: Server zeigen beim Verbinden CPU, Last, RAM, alle Platten (jedes echte Dateisystem; tmpfs, overlay, snap und Ähnliches bleiben weg), Laufzeit und offene Updates, als Karten: die Maschine (System, CPU, RAM, Laufzeit), vier Live-Kacheln (CPU, RAM, Netz, Platte, Zeitachse in der Kachel; kleine Werte zoomen, z. B. RAM „bis 10 %“), Platten und Zustand (Updates, Sicherheit, Härtung, Tunnel, Inventar, Warnungen). Eine Karte über der Grenze wird gelb. Der Grenzwert für Platten (`g`) gilt für jede Platte einzeln.
  Bei Linux-Servern laufen, solange F6 offen ist, Live-Graphen aus Braille-Punkten für CPU, RAM, Netz und Platte
  (alle 2 s, `t` wechselt 5 min / 1 h, `z` zeigt sie groß über dem Terminal mit den Top-Prozessen; ein kleines,
  nur lesendes Skript in einer eigenen Exec-Sitzung, Panel zu = Skript beendet). Switches, Router und Firewalls (ArubaOS-Switch/ProCurve, ArubaOS-CX, Cisco IOS/NX-OS/ASA/Small Business, Arista, Juniper, HPE Comware, Huawei, Dell, Extreme, Ruckus, Allied Telesis, Netgear, Zyxel, TP-Link, Lancom, MikroTik, FortiGate, Palo Alto, Sophos, Check Point, SonicWall, WatchGuard, pfSense/OPNsense, VyOS/EdgeOS, UniFi u. a.; siehe *Befehlssätze*) zeigen auf Abruf Firmware, Ports und VLANs; die show-Befehle laufen sichtbar am Prompt, nie als versteckte Exec-Sitzung
- **Container-Zentrale** (`c` in F6 oder Palette „docker“): Docker- und Podman-Container und Kubernetes-Pods des Servers auf einem Bildschirm, gelesen über eine eigene Exec-Sitzung. Laufende Container bekommen **Live-Werte**: CPU- und RAM-Balken, die gelb und rot werden, Netz und Platte pro Sekunde (`t` Summen), PIDs und für den gewählten zwei Minuten CPU-/RAM-Kurve mit Schnitt und Spitze; `s` sortiert nach CPU, RAM, Netz, Platte, PIDs oder Name, `r` dreht um. **Compose-Projekte** stehen als eine Zeile („3/4 läuft · 1 ungesund“, CPU/RAM zusammen) mit ihren Diensten darunter; der Punkt zeigt den Healthcheck (grün, gelb startet, rot unhealthy), ←/→ klappt zu und auf, `v` flache Liste. **Logs in einem Strom**: `l` (oder ⏎ auf einem Projekt) verfolgt den Container, alle markierten (Leertaste) oder das ganze Projekt, jeder Container in eigener Farbe, stderr mit ┃, Fehler und Warnungen hervorgehoben (Klartext, JSON, logfmt, nginx), `/` filtert per regulärem Ausdruck und markiert die Treffer, `w` umbrechen, `t` Zeitstempel; Projekt-Logs nehmen neu erstellte Container auf und setzen beim letzten Zeitstempel fort. `d` **Details**: docker inspect in Abschnitten (Zustand, Health, Compose, Netze mit IP und DNS-Namen, Ports, Mounts, Umgebung, Labels), Werte, deren Name nach Passwort, Token oder Schlüssel klingt, bleiben verdeckt bis `s`. `X` **Aufräumen mit Vorschau**: zeigt genau, welche gestoppten Container, Images ohne Namen oder ungenutzte Images, Volumes (benannte markiert), Netze und wie viel Build-Cache weg würden, und fügt dann einen Befehl ein, der nur diese entfernt. `e` **bearbeitet die Compose-Datei** im eigenen Editor; beim Speichern prüft sshTermy sie mit `docker compose config` auf dem Server, zeigt Image-Änderungen und Diff, erst `j` schreibt sie (`u` schreibt und fügt pull + up -d ein). `E` **Ereignisse** der letzten 24 Stunden und live, `f` nur Probleme. `M` **Proxy-Karte**: welche Domain über Traefik, Caddy, caddy-docker-proxy, nginx-proxy, Nginx Proxy Manager, SWAG oder nginx bei welchem Container landet (aus Labels und der Konfiguration des Proxys), warnt, wenn ein Container zusätzlich direkt auf einem Host-Port erreichbar ist; `t` verfolgt einen Container, Tab zeigt die Netze. ⏎ öffnet eine Shell, `L` verfolgt die Logs im Terminal, `k` lässt die KI die letzten Log-Zeilen auswerten. Neustart (`R`), Start/Stopp (`o`), Update (`u`) und Aufräumen werden nur am Prompt eingefügt, ⏎ führt sie aus. Braucht docker root und geht sudo ohne Passwort, nimmt sshTermy `sudo -n`
- **Kubernetes-Ansicht** (`K` in F6 oder in der Container-Zentrale, Palette „kubernetes“): was kubectl auf dem Server sieht, nur lesend über eine eigene Exec-Sitzung (kubectl, k3s, microk8s oder oc; `sudo -n`, wenn die kubeconfig von k3s root gehört; nur der Namespace des Kontexts, wenn der Benutzer keine Namespaces auflisten darf). Fünf Reiter (Tab oder 1–5): **Workloads** (Deployments, StatefulSets, DaemonSets mit bereit/soll, … während eines Rollouts, kaputte oben), **Pods** (Zustand wie CrashLoopBackOff, OOMKilled oder Pending, Neustarts, Knoten, CPU/RAM aus `kubectl top`, wenn der metrics-server läuft), **Dienste** (Typ, Cluster-IP, Ports, externe Adresse), **Knoten** (bereit, gesperrt, Rollen, Version, Last, Kapazität) und die **Warnungen** des Clusters; jeder Reiter zeigt, wie viele ein Problem haben. `n` wählt den Namespace, `c` den Kontext (nur für sshTermy, die kubeconfig bleibt, wie sie ist), `f` nur Probleme, `/` sucht. ⏎ auf einem Workload oder Knoten zeigt seine Pods, ⏎ auf einem Pod öffnet eine Shell (fragt bei mehreren nach dem Container), `l` verfolgt die Logs im Terminal (beim Workload alle seine Pods), `d` zeigt `kubectl describe`, `k` lässt die KI erklären, warum ein Pod nicht läuft (describe plus die letzten Log-Zeilen, auch des vorigen Containers). Skalieren (`s`), Rollout-Neustart (`R`), Zurückrollen (`U`), Pod löschen, Bearbeiten, Port weiterleiten (`p`, F4 holt den Port dann auf deinen Rechner), Knoten sperren/freigeben (`o`) und leeren (`D`) werden nur am Prompt eingefügt; ⏎ führt sie aus. Secrets zeigt sshTermy nie
- **Container-Meldungen**: auf jedem verbundenen Linux-Server mit Docker oder Podman verfolgt sshTermy im Hintergrund `docker events` (nur lesend) und meldet einen Container, der immer wieder abstürzt (3× in 10 min, gewolltes Stoppen zählt nicht), unhealthy wird oder wegen Speichermangel beendet wurde (OOM), als Toast und, wenn du weg bist, auf dem Desktop und am Handy. Einstellungen › Protokolle & Logs › *Container-Meldungen* schaltet das ab
- **Log-Blick (Alt+E oder `l` in F6)**: liest die Logs des Systems, auf dem du gerade bist, nur lesend, und zeigt Auffälligkeiten statt Zeilen. Linux/BSD: journalctl (oder Syslog-Dateien), fehlgeschlagene Units und Paket-Updates; Windows (PowerShell/WinRM): Ereignisprotokolle System/Application, Fehlanmeldungen 4625/4740 und gestoppte automatische Dienste; Switches und Firewalls: die Log-Befehle sichtbar am Prompt getippt (ProCurve/CX, Cisco, Junos, RouterOS, FortiOS, UniFi) und eine Port-Leiste. Gleiche Zeilen werden lokal ohne KI zu Mustern zusammengefasst (Zahlen, IPs, MACs ersetzt), bekannte Muster bekommen einen Klartext-Titel, einen Hinweis und lesende Prüfbefehle (`1`…`4` fügen sie ein). `n` *Was ist neu?* vergleicht mit deinem letzten Blick (neu, deutlich häufiger, verschwunden; die Grundlinie liegt verschlüsselt nur auf diesem Rechner), `x`/`X` blendet Rauschen für den Host oder den ganzen Ordner aus (wird gesynct). `t` Zeitleiste: Fehler und Warnungen pro Zeitabschnitt mit Marken für Neustarts, Paket-Updates, Konfigurationsänderungen und deine eigenen Befehle; ←→ wählt einen Abschnitt, `k` fragt die KI, was dort passierte. `k` lässt die KI ein Muster erklären, `b` schreibt einen KI-Lagebericht nur aus den verdichteten Mustern (Ursache, Zusammenhang, was prüfen). `z` Zeitraum 1 h … 7 Tage, `w` Meldungen der Logwache, `c` kopiert als Markdown. Bei Switches und Firewalls richtet `s` Syslog an sshTermy ein: Es zeigt die Befehle des Herstellers mit deiner eigenen IP und tippt sie nach Bestätigung sichtbar ein (am Gerät wird nichts gespeichert, `write memory` bleibt bei dir). Von sshTermy empfangenes Syslog fließt in den Log-Blick des Switches ein und reicht so weiter zurück als der Puffer im Gerät.
- **Logwache** (Einstellungen › Protokolle & Logs › *Logwache*: Fehler oder Fehler + Warnungen): Solange ein Tab offen ist, folgt sshTermy im Hintergrund seinen Logs (Linux `journalctl -f`, Windows über WinRM jede Minute) und meldet nur, was gegenüber dem letzten Log-Blick neu oder kritisch ist, jedes Muster höchstens einmal pro Stunde: Toast, ▲ am Tab, Desktop-Benachrichtigung, wenn sshTermy im Hintergrund ist. Ausgeblendetes Rauschen bleibt still. *Syslog-Empfang* (UDP 5514, 1514 oder 514) nimmt Syslog von Switches und Firewalls an und ordnet es über IP oder Hostnamen der passenden Verbindung zu. Absender, die zu keiner gespeicherten Verbindung
passen, werden verworfen (ein Toast nennt die IP einmal), weil sich UDP-Absender fälschen lassen; Einstellungen › Protokolle & Logs ›
*Syslog auch von unbekannten Absendern annehmen* lässt sie zu. Der KI-Lagebericht wertet Syslog-Zeilen als Hinweis,
nicht als Beweis. Die Liste: Palette *Logwache: Meldungen* oder `w` im Log-Blick; ⏎ springt zum Muster im Log-Blick des Hosts, `x` blendet es als Rauschen aus. Fehlanmeldungen (SSH, Windows 4625) zählen ab 20 in 10 Minuten als Fehler; Link-down-Meldungen behalten die Schwere des Geräts (Cisco `LINK-3` = Fehler).
- **Ordner-Scan** (Palette *Ordner-Scan*): der Log-Blick für alle Hosts eines Ordners auf einmal, nur lesend und ohne Rückfragen (6 gleichzeitig; Server über SSH, Windows über WinRM, Switches über ihre Shell). Eine Zeile pro Host mit kritisch/Fehler/Warnungen, neuen Mustern und dem wichtigsten Muster, dazu *Gemeinsam*: Muster, die auf mehreren Hosts auftauchen. `c` kopiert das Ergebnis als Markdown; die Grundlinie für *Was ist neu?* wird pro Host gespeichert. Als Zeitplan (Art *Ordner-Scan (Logs)*) läuft er z. B. jede Nacht; das Ergebnis steht im Zeitplan und unter *Ordner-Scan: letztes Ergebnis*.
- **Sicherheitscheck (OSV)** (`s` in F6, Palette *Sicherheitscheck*): liest über die offene Sitzung die installierten Pakete eines Linux-Servers, nur lesend (Debian/Ubuntu, RHEL/Rocky/Alma, SUSE, Alpine; mit `sudo -n` auch laufende Docker-/Podman-Container), und gleicht sie mit der öffentlichen [OSV](https://osv.dev)-Datenbank ab. Den Rechner verlassen nur Paketnamen und Versionen, nie Hostnamen oder Terminalinhalt. Das Ergebnis zeigt nur, was zählt: je Paket die höchste Bewertung, ob es eine reparierte Version gibt, ob die CVE auf der CISA-Liste aktiv ausgenutzter Lücken (KEV) steht und ob ein laufender Dienst mit offenem Port das Paket nutzt (`sshd :22`). Was die Distribution als geringfügig einstuft, wird gezählt, aber nicht gezeigt. ⏎ Details, `u` fügt den Update-Befehl für dieses Paket am Prompt ein (nicht ausgeführt), `k` lässt die KI das Risiko in Klartext erklären, `f` nur reparierbare, `x`/`X` nimmt einen Befund für den Host oder den ganzen Ordner hin (kommt zurück, sobald eine neue CVE dazukommt), `n` zeigt hingenommene, `c` kopiert als Markdown. Warten musst du nicht: `Esc` während der Prüfung, und sie läuft im Hintergrund weiter (auch das erste Laden der Offline-Datenbank); oben steht solange eine Marke mit dem Fortschritt, am Ende kommt eine Meldung, ein Klick darauf zeigt das Ergebnis. In F6 steht eine Zeile *Sicherheit* mit dem letzten Ergebnis. Beim ersten Mal fragt sshTermy *online* (fragt die OSV-API, klein) oder *offline* (lädt die Datenbank je Distribution einmal am Tag, z. B. 80 MB für Debian; von deinen Paketen verlässt nichts den Rechner); Einstellungen › *Sicherheitscheck (OSV)* ändert das und setzt einen Firmen-Spiegel. Palette *Sicherheitscheck: alle Server im Ordner* prüft einen ganzen Ordner (4 gleichzeitig, eine Zeile pro Host); als Zeitplan (Art *Sicherheitscheck (OSV)*) läuft er z. B. wöchentlich und meldet sich nur, wenn etwas Neues hoch, kritisch oder KEV ist.
- **Firmware-Hinweise für Switches und Firewalls** (`s` in F6 am Netzwerkgerät, Palette *Firmware-Hinweise*): OSV kennt keine Hersteller-Firmware, deshalb fragt sshTermy die NVD (NIST) nach allen CVEs des Produkts (FortiOS, Cisco IOS/IOS XE/NX-OS/ASA, Junos, RouterOS, ArubaOS-Switch/CX, PAN-OS, Arista EOS, SonicOS, OPNsense, pfSense, Sophos, WatchGuard, EXOS, EdgeOS) und prüft die Version selbst. Gesendet wird nur der Produktname, nie die Firmware-Version oder das Gerät. Zeigt Bewertung, aktiv ausgenutzt (CISA KEV), *behoben ab*-Version und ob eine CVE nur bestimmte Modelle betrifft, dazu die Seite mit den Sicherheitsmeldungen des Herstellers. Die Ordner-Variante verbindet sich nicht: Sie nutzt Hersteller und Firmware, die F6 zuletzt gelesen hat. Welches NVD-Produkt zu einem Befehlssatz gehört, steht in dessen YAML (`advisory.cpe`) und lässt sich korrigieren oder ergänzen. Ein kostenloser NVD-API-Schlüssel (Einstellungen › *Sicherheitscheck*) macht es etwa zehnmal schneller; Ergebnisse bleiben 24 h im Zwischenspeicher.
- **Patch-Runde** (Palette *Patch-Runde*): spielt Updates gestaffelt über einen Ordner ein. Du wählst den Ordner, alle Updates oder nur die Pakete mit Lücken aus dem Sicherheitscheck, Neustart wenn nötig oder nicht, und den ersten Host (Test-Hosts werden zuerst vorgeschlagen). Nach zweimal `j` bekommt der erste Host die Updates allein; dann hält die Runde an und `w` setzt mit dem Rest fort, einer nach dem anderen. Vor und nach jedem Host vergleicht sshTermy laufende Dienste, lauschende Ports, fehlgeschlagene Units und neue Fehler im Log; Neustarts laufen einzeln und warten, bis der Host zurück ist (neue Boot-ID). Jede Auffälligkeit hält die Runde an. `x` beendet nach dem laufenden Host (nie mitten im Update), `c` kopiert den Bericht. Braucht root oder sudo (ohne Passwort, gespeichertes Passwort oder einmal gefragt).
- **Härtungs-Check** (`h` in F6, Palette *Härtungs-Check*): kurzer, nur lesender Check eines Linux-Servers: SSH (root-Login, Passwort-Login, leere Passwörter, MaxAuthTries, X11), sudo NOPASSWD für alles, Firewall an oder aus, Ports offen für alle Adressen, die das meist nicht sein sollten (Redis, MongoDB, Docker-API, Elasticsearch, Datenbanken, Telnet …), automatische Sicherheitsupdates, weitere Konten mit UID 0, Konten ohne Passwort, TLS-Zertifikate auf dem Host (Let's Encrypt, nginx, Apache) abgelaufen oder in unter 30 Tagen fällig, Zeitabgleich. Ampel rot/gelb/Hinweis mit Vorschlag je Punkt; sshTermy ändert nichts. Mit `sudo -n` sieht er mehr (sshd -T, sudoers, Firewall-Regeln). In F6 steht eine Zeile *Härtung*; die Palette prüft einen ganzen Ordner (4 gleichzeitig, eine Zeile pro Host, `c` kopiert als Markdown).
- **Tunnel aufspüren** (`u` in F6, Palette *Tunnel aufspüren*): nur lesende Suche nach Tunneln, die ein Server offen hält: ssh -L/-R/-D/-w, autossh, sshuttle, cloudflared, ngrok, bore, frp, chisel, rathole, socat/ncat, Tailscale, ZeroTier, WireGuard, OpenVPN, der sshTermy-Anker, `ssh -R`-Ports, die jemand auf dieser Maschine geöffnet hat, und Shells, deren Ein- und Ausgabe an einem Netzwerk-Socket hängt (Reverse-Shell, `/dev/tcp`, `nc -e`). Zu jedem Fund: wohin er geht, wer ihn gestartet hat, seit wann, wie er startet (systemd, Cron, Container, Windows-Dienst oder Aufgabe, von Hand) und ob er nach einem Neustart wiederkommt. Ampel: grün = eigener Vermittler (Fingerabdruck passt) oder Tunnel aus sshTermy (F4), gelb = bestätigt, rot = unbekannt oder verdächtig. `o` bestätigt mit Grund (gesynct; neues Ziel meldet sich neu), `x` schaltet in drei Stufen ab (beenden, deaktivieren, Quarantäne: Dienst maskieren / Konfiguration umbenennen), zeigt vorher die genauen Befehle, `j` zweimal; `u` nimmt es zurück. Einen Tunnel, über den sshTermy gerade verbunden ist, kann man nicht abschalten. `z` fragt die KI nach einer Einschätzung (geschwärzt). Über einen Ordner zeigt die Palette eine Liste und eine Karte, wer wohin tunnelt. Die Tunnel-Wache (Einstellungen › Logs, alle 15 Minuten, offene Tabs oder alle Server) meldet neue unbekannte Tunnel als Einblendung und aufs Handy. Linux mit sudo sieht alle Prozesse; Windows über SSH oder WinRM. Der Härtungs-Check meldet dazu die SSH-Weiterleitung (AllowTcpForwarding, GatewayPorts, PermitTunnel).
- **Alarme aus dem Monitoring** (`m` in F6, Palette *Alarme aus dem Monitoring*, Quellen unter Einstellungen › Logs): sshTermy liest alle 2 Minuten die offenen Alarme aus Alertmanager, Prometheus oder Zabbix (ab 6.4, API-Token) und hängt sie an die passende Verbindung: Zeile *Alarme* in F6 (Server und Switches), ▲/◇ mit Anzahl neben dem Host im Manager, ein Abschnitt in der Detailspalte des Managers. Eine Verbindung passt über Alias, Hostname oder aufgelöste Adresse zu den Labels `instance`/`host`/`node` bzw. zum Zabbix-Host, seinem sichtbaren Namen und den Adressen seiner Schnittstellen; der kurze Name (web1 ↔ web1.example.org) zählt nur, wenn er eindeutig ist. Neue Alarme ab Warnung kommen als Einblendung (Klick öffnet sie) und, wenn du weg bist, als Desktop- und Handy-Meldung. Die Liste zeigt alle Alarme, auch die ohne passende Verbindung; ⏎ Einzelheiten mit Labels, `v` verbindet (oder wechselt in den offenen Tab), `o` öffnet den Alarm in der Weboberfläche. Nur lesend: nichts wird quittiert oder stummgeschaltet. Tokens gehen verschlüsselt mit dem Sync.
- **Verbindungs-Blick** (`o` in F6, Palette *Verbindungen*; Idee aus [rustnet](https://github.com/domcyrus/rustnet)): live, welches Programm auf dem Server mit wem redet. Alle TCP- und UDP-Verbindungen alle 2 Sekunden mit Prozess und PID, lokaler Adresse, Gegenstelle, Dienst, Richtung (← eingehend, → ausgehend), Raten ↓/↑ pro Sekunde und RTT je Verbindung und dem Container, in dem der Prozess läuft (Docker, Podman, Kubernetes, LXC). Gegenstellen, die als Verbindung im Manager stehen, zeigen deren Namen in Akzentfarbe (`o` verbindet sie), die übrigen den Namen aus dem Reverse-DNS (`d` schaltet Namen aus). `/` filtert wie in rustnet: Text oder `prozess:` `port:` `ziel:` `quelle:` `zustand:` `container:` `dienst:` `richtung:` und `/regex/`, `-` davor kehrt um. `a` fasst nach Programm zusammen (←/→ zu- und aufklappen), `s` sortiert nach Rate, Programm, Gegenstelle, Zustand, Port oder Alter. Beendete Verbindungen bleiben 30 Sekunden grau mit Countdown stehen, `t` zeigt alle der letzten 5 Minuten. Unverschlüsselte Protokolle (Telnet, FTP, HTTP, POP3/IMAP ohne TLS, LDAP, Redis, MQTT, VNC, Docker-API …) sind mit ▲ markiert. `g` **Gesundheit**, nur aus dem, was das System ohnehin zählt: hängende Verbindungsaufbauten (SYN-SENT), volle Warteschlangen bei LISTEN, Programme, die Verbindungen nicht schließen (CLOSE-WAIT), TIME-WAIT-Stau, Neuübertragungen je Verbindung und insgesamt, Resets, fehlgeschlagene Aufbauten, verworfene Verbindungen und UDP-Pakete, Fehler und Drops je Netzwerkkarte über die letzte Minute; ⏎ fügt einen lesenden Prüfbefehl ein. `m` **Mitschnitt für Wireshark**: tcpdump auf dem Server 10, 30 oder 60 Sekunden, gefiltert auf die gewählte Verbindung (die eigene SSH-Verbindung bleibt draußen); die pcap-Datei kommt über die Sitzung in Downloads, auf dem Server bleibt nichts liegen, ein Klick auf die Meldung öffnet sie. `p` hält die Anzeige an, `c` kopiert Liste und Befunde als Markdown. Linux über `ss` und `/proc` (mit sudo ohne Passwort alle Prozesse), BSD/macOS über `lsof`, Windows-Server über PowerShell (WinRM oder SSH), der eigene Rechner im Tab der lokalen Shell (Palette; der Mitschnitt wird dort nur eingefügt, weil er root braucht). Auf dem Server wird nichts installiert. Ist rustnet dort installiert, startet `R` es im Terminal.
- **TLS-Zertifikat prüfen** (Palette *TLS-Zertifikat prüfen*, oder `n` in F6): schaut sich das Zertifikat einer Weboberfläche von außen an (Switch-GUI, iLO/iDRAC, Proxmox, eigener Webserver): Aussteller, Namen, Laufzeit, Tage bis zum Ablauf und ob die Kette vertrauenswürdig ist. Auch selbst signierte Geräte zeigen ihr Ablaufdatum. Ist der Port von hier nicht erreichbar, aber ein Tab zum Host offen, geht die Prüfung durch diese SSH-Verbindung. *TLS-Zertifikate: alle Hosts im Ordner* prüft die Ports 443, 8443, 8006 und 9443 jedes Hosts, sortiert abgelaufene und bald fällige (unter 30 Tagen) nach oben und warnt per Hinweis
- **Vertraute Host-Keys** (Palette *Vertraute Host-Keys*): alle gespeicherten Server-Schlüssel (known_hosts) mit Namen der Verbindung, Typ und Fingerprint; Tippen filtert, ⏎ zeigt Details, Entf löscht einen Eintrag nach Rückfrage, z. B. nach Neuinstallation eines Servers
- **Netz-Helfer** (`n` in F6 oder Palette): *Port-Check* (welche TCP-Ports eines Hosts antworten: offen, zu, keine Antwort; ohne Angabe die üblichen SSH, Telnet, HTTP(S), RDP, WinRM, Proxmox), *Subnetzrechner* (`10.0.20.17/23` oder `… 255.255.254.0`: Netz, Maske, Wildcard, Broadcast, erste/letzte Adresse, Anzahl; auch IPv6) und *Cron-Vorschau* (crontab-Zeile einfügen, die nächsten zehn Läufe sehen)
- **Farbschema je Verbindung oder Ordner** (Palette *Farbschema für diese Verbindung/diesen Ordner*, oder Rechtsklick auf den Tab): solange so ein Tab vorn ist, zeigt das ganze Fenster dieses Schema, z. B. Produktion immer in Rot; Manager und andere Tabs behalten das normale. Das Schema der Verbindung schlägt das des Ordners, Unterordner erben
- **Anmeldung je Ordner** (`e` auf einem Ordner im Manager → *Anmeldung für alle darin*): Benutzer und Passwort, Schlüsseldatei oder Agent einmal am Ordner setzen, alle Verbindungen darin und in Unterordnern nehmen sie, sofern sie selbst nichts festlegen. Ein leerer Benutzer nimmt den des Ordners; die Anmeldung gilt bei Verfahren *folder* (neue Verbindungen in so einem Ordner stehen gleich darauf) und bei Verbindungen ohne eigenes Passwort, eigene Schlüsseldatei, Schlüsselbund oder Passwortmanager. Agent und Kerberos an der Verbindung bleiben. Der nächste Ordner nach oben gewinnt, Benutzer und Anmeldung getrennt. Gespeichert wird nur am Ordner (verschlüsselt, geht mit dem Sync, nicht ins Team-Paket); eine Änderung dort wirkt sofort auf alle. Telnet, Konsole und WinRM nehmen Benutzer und Passwort. Die rechte Spalte im Manager zeigt *aus Ordner …*
- **Schlüssel-Inventar** (`a` in F6, Palette *Schlüssel-Inventar*): welche öffentlichen SSH-Schlüssel in welchen `authorized_keys` stehen, auf einem Host oder einem ganzen Ordner (mit `sudo -n` alle Benutzer, sonst nur der eigene). Ein Eintrag pro Schlüssel mit Name/Kommentar, Typ und den Hosts und Benutzern, bei denen er steht; veraltete Schlüssel (DSA, RSA unter 2048 Bit) stehen oben, Schlüssel dieses Rechners sind markiert. Tippen sucht nach Name oder Host. ⏎ zeigt, wo ein Schlüssel steht, `d` entfernt ihn von allen diesen Hosts: zweimal `j`, dann jeden Host einzeln bestätigen (`n` lässt ihn aus); jede Datei wird vorher nach `<datei>.sshtermy-<Zeit>` kopiert und behält Besitzer und Rechte. Den Schlüssel, mit dem sich sshTermy selbst an einem Host anmeldet, entfernt es dort nie.
- **Inventar & Änderungen** (`i` in F6, Palette *Inventar & Änderungen*): Pakete, Benutzer, sudo/wheel-Admins, Cron-Jobs, lauschende Ports, aktivierte Dienste und Kernel eines Linux-Servers, nur lesend, für einen Host oder einen ganzen Ordner. Jeder Lauf wird mit dem letzten verglichen: neuer Admin, neuer Port, neuer Cron-Job, neuer Kernel stehen oben, Paket-Versionssprünge nur als Zahl. Verlauf der letzten 30 Änderungen je Host, `c` kopiert als Markdown, `e` speichert CSV (für Audits). Verschlüsselt nur auf diesem Rechner.
- **Steckbrief („was macht die Maschine?“)** (`p` in F6, `p` im Manager, Palette *Steckbrief*): Inventur nur lesend, daraus ein Steckbrief wie vom Admin: Zweck in einem Satz (Regeln, wahlweise die eigene KI aus geschwärzten Auszügen, immer als „unbestätigt“ markiert), IP/Plattform/OS mit Support-Ende, Uptime, Verwaltung (NinjaOne, AD, SSH), Dienste und Ports nach Produkt gruppiert, Cron/Aufgabenplanung, Abhängigkeiten (DNS, NTP, AD, Mail-Relay, Netzlaufwerke, Verbindungen), Risiken (Support beendet, RAM, Platte, Neustart-Schleifen, alte Container, Klartext-Zugangsdaten: nur Datei und Art, nie der Wert) und offene Punkte. `o` bestätigt offene Punkte (an der Verbindung gespeichert und gesynct), `z` fragt die KI neu, `e` speichert Markdown, HTML und druckerfreundliches PDF. Jeder Lauf zeigt die Änderungen seit dem letzten Steckbrief. Auf einem Ordner: Übersicht aller Maschinen und „wer hängt von wem ab“. Linux über SSH, Windows über WinRM oder SSH, Switches aus der gesicherten Config. Tiefer: mit root-Rechten über sudo, wenn das ohne Passwort geht oder eines gespeichert ist (`s` fragt einmal, nur im Speicher); Abhängigkeiten aus Konfigdateien (nginx/Apache-Weiterleitungen, Datenbank-Hosts aus .env/Compose/appsettings, fstab, /etc/hosts, Cron-Ziele; nur Host und Port); „wer nutzt die Maschine“ aus eingehenden Verbindungen, über 30 Tage gesammelt; Namen statt IPs und eine Abhängigkeitskarte im Ordner (Mermaid im Markdown-Export); Software-Versionen mit Support-Ende; größte Ordner, Datenbanken, Docker-Volumes und erkannte Sicherungen mit letztem Lauf; Container mit Netzen, Volumes, Healthcheck, Neustart-Regel und Image-Alter; GPU, RAID/SMART, Netzwerkkarten, BIOS und Seriennummer; bei Windows IIS-Seiten mit App-Pools, SQL-Server-Datenbanken, Dienstkonten und Aufgaben-Ziele. `t` startet die KI-Tiefenanalyse: die KI schlägt lesende Befehle vor (geprüft wie im Plan-Modus, nichts Änderndes, kein sudo, nichts Geheimes) und erklärt danach den Datenfluss. Die rechte Spalte im Manager zeigt den Zweck direkt unter dem Namen und ist gegliedert in Verbindung, Auslastung, System, Dienste, Abhängigkeiten und Risiken.
- **Verlaufskurven und „Platte voll in ~N Tagen“** (F6): jede stille Abfrage (auch die Überwachung im Hintergrund) legt einen Messpunkt ab (höchstens einer je 10 Minuten, 8 Tage lang). F6 zeigt kleine Kurven für CPU, RAM und jede Platte über 24 Stunden, `w` wechselt auf 7 Tage. Wächst eine Platte gleichmäßig, schätzt sshTermy „voll in ~N Tagen“; unter 14 Tagen kommt einmal eine Meldung.
- **Config-Sicherung für Switches**: `b` sichert die laufende Konfiguration (`show running-config`; Junos `show configuration | display set`, RouterOS `/export`, FortiOS `show full-configuration`, UniFi `cat /tmp/system.cfg`) verschlüsselt auf dem Rechner, `d` zeigt den Diff zum vorherigen Stand, unveränderte Stände werden nicht doppelt gespeichert.
  Nächtlich geht es per Zeitplan (`z`, Art „Config-Sicherung“) für einen ganzen Ordner. **Regeln für Switch-Configs**
  (Palette → Einstellungen): `+^ntp server` muss vorkommen, `-telnet-server` darf nicht; jede Sicherung wird geprüft,
  Verstöße stehen im F6-Panel, als Einblendung und im Ergebnis des Zeitplans
- **Gerät finden**: MAC (jede Schreibweise) oder IP in die Palette tippen, sshTermy fragt alle Switches nach MAC-,
  ARP- und LLDP-Tabellen und zeigt Switch, Port und VLAN, an dem das Gerät hängt. Uplinks erkennt es an den
  LLDP-Nachbarn und lässt sie hinten anstehen
- **Mehrere Netze**: Liegen die Switches in verschiedenen Ordnern (je Kunde oder Standort), fragen Gerät finden
  und Topologie erst, welcher Ordner abgefragt wird, oder alle; die letzte Wahl ist vorausgewählt
- **Netzwerk-Topologie** (Palette „topo“): aus LLDP/CDP-Nachbarn aller Switches entsteht ein Bild mit Kästen und Linien (wer hängt an
  welchem Port von wem, APs und Telefone gedimmt im Switch-Kasten, Ringverbindungen darunter; passt es nicht, ein Baum), dazu ein Mermaid-Diagramm in Downloads für Doku, Wiki oder GitHub. **Klick auf einen Switch** im Bild öffnet ein Menü (verbinden, bearbeiten), Doppelklick verbindet; jeder Kasten trägt den Online-Punkt
- **Broadcast** (m im Manager): ein Befehl oder Runbook läuft parallel auf einer Gruppe (z. B. alle Aruba-Switches),
  jeder Host bekommt eine eigene Kachel (grün umrandet wenn fertig, rot bei Fehler, pulsierend solange er läuft; `z` vergrößert eine). Gefahrenregeln gelten auch hier: Rot braucht zweimal ⏎.
  Ändernde Schritte laufen erst auf einem Host als Probelauf, dann auf dem Rest; nach 3 gescheiterten Hosts startet kein weiterer (`p` schaltet den Probelauf ab).
  Server bekommen jeden Schritt per Exec (mit Exit-Code), Netzwerkgeräte die Befehle in die Shell getippt („-- MORE --“ wird weitergeblättert).
- **Zeitpläne** (z im Manager): Ein Broadcast oder Runbook läuft zu einer Uhrzeit auf einem Ordner oder einzelnen
  Verbindungen, täglich, Mo–Fr, am Wochenende oder an einem Wochentag, z. B. „3:00 Mo–Fr `show running-config` auf
  allen Switches“. Läuft, solange sshTermy offen ist (auch gesperrt), verpasste lesende Läufe holt es innerhalb von 12 Stunden nach, ändernde nur innerhalb von 10 Minuten (eine Wartung für 3:00 läuft nie mittags).
  Hosts, die später im Ziel-Ordner auftauchen (etwa aus einem Team-Ordner), laufen erst nach `Strg+A` in der Liste mit; ein Runbook, das geändert aus einem Team-Ordner kam, wartet, bis du es einmal im Broadcast gestartet hast.
  Ohne Aufsicht gibt es keine Rückfragen: unbekannte Host-Keys und fehlende Passwörter lassen den Host scheitern,
  Gefährliches und Runbooks mit Variablen lassen sich gar nicht einplanen. Das Ergebnis je Host steht in der Liste
  (⏎), dazu eine Einblendung bzw. Desktop-Meldung. Zeitpläne gehen mit dem Sync, laufen aber nur auf einem Rechner
  („Läuft auf“ im Formular, Standard: der Rechner, der ihn angelegt hat), damit nicht zwei Rechner denselben Lauf starten
- **Laufverlauf der Zeitpläne**: Jeder Lauf eines Zeitplans bleibt mit Start, Dauer, Ergebnis (ok/Fehler je Host) und Ausgabe erhalten, bei der KI-Prüfung mit dem Urteil der KI (je Zeitplan die letzten 30 Läufe, nur auf diesem Rechner). `Strg+L` in der Zeitplan-Liste zeigt die Läufe eines Zeitplans, Palette *Was ist heute Nacht passiert?* alle Läufe der letzten 24 Stunden, die Übersicht (Alt+B) zeigt sie unter *Zuletzt*.
- **KI-Prüfung als Zeitplan** (Art *KI-Prüfung (nur lesend)*): ein Prüfauftrag in eigenen Worten, z. B. „läuft nginx, ist eine Platte über 90 %, gibt es neue Fehler im Journal?“, für alle Linux-/Unix-Server eines Ordners. Beim Speichern schlägt die KI einmal bis zu fünf Befehle vor, die nur lesen (was nicht sicher nur liest oder Geheimnisse wie `/etc/shadow` ausgibt, fällt weg); erst wenn du sie bestätigst, laufen genau diese bei jedem Lauf auf jedem Server, dann urteilt die KI je Host: in Ordnung oder Befund. Das Ergebnis mit den Befehlen steht im Zeitplan, Befunde kommen als Meldung (und aufs Handy, wenn eingerichtet).
- **Runbooks mit Variablen:** `{{vlan}}` oder `{{vlan=20}}` in einem Schritt wird vor dem Start abgefragt, `{{host}}`,
  `{{alias}}`, `{{user}}`, `{{port}}` setzt sshTermy pro Host ein. Im Broadcast lädt `e` ein Runbook zum Bearbeiten,
  `Strg+R` speichert, `Strg+D` löscht. Vor dem Start prüft die KI mit `k` gegen das Systemprofil jedes Hosts, ob die
  Schritte dort laufen, und schlägt Entsprechungen vor (`a` übernimmt sie). Gefährlich oder nicht entscheiden weiter die festen Regeln.
- **Gefahren-Check:** Jede Verbindung gilt als Produktivsystem, deshalb fragt sshTermy bei riskanten
  Befehlen vor dem Enter nach (`rm -rf`, `reboot`, auf Switches `reload`, `erase`, `write erase`, `delete`, `no vlan` …).
  Ausführen nur mit `j` oder ⏎ gedrückt halten (ein Balken füllt sich, ein kurzes ⏎ reicht nicht), Esc lässt die Zeile stehen.
  Auch der Agent fragt dort bei jeder Änderung. Abschalten geht nur einzeln mit dem Schalter „Schutz“ im
  Verbindungsformular (für Test- und Laborsysteme; die Kopfzeile zeigt dann „Schutz aus“). „prod“/„live“ in Ordner,
  Tag oder Alias zeigt weiterhin die rote Marke ▲ PRODUKTIV.
- **Aufzeichnung exportieren:** Palette „Aufnahme starten“ nimmt den Tab als asciinema-Aufnahme (mit Farben und
  vim/htop) auf. Sie liegt **verschlüsselt** im Datenordner (der Bildschirm kann Geheimnisse zeigen) und spielt direkt
  in sshTermy; `x` im Player exportiert sie als `.cast`-Datei für `asciinema play`. Protokolle (`l`, dann `x`) gehen als Markdown, Text oder nachgebaute
  Aufnahme raus; „Terminal-Verlauf als Text exportieren“ speichert den Verlauf. Exporte landen im Download-Ordner.
- **Aufnahmen abspielen** (Palette *Aufnahme abspielen*, oder „Gleich hier abspielen“ beim Protokoll-Export): spielt `.cast`-Dateien (asciicast v2 und v3) in sshTermy selbst ab: Leertaste Pause, ←/→ 5 s (⇧ 30 s), ↑/↓ Tempo 0,25× bis 16×, `1`…`9` springt auf 10…90 %, `/` sucht Text, der irgendwann auf dem Bildschirm stand, und hält dort an (`n` nächster Treffer), `m` nächste Marke, `.` Einzelschritt, `i` kürzt lange Pausen auf 2 s, `x` exportiert als `.cast` (unverschlüsselt, Download-Ordner). Nichts geht an einen Server.
- **Netzwerk-Scan** (f im Manager): ein Subnetz nach SSH-Geräten durchsuchen (nur Port und SSH-Kennung, ohne Anmeldung),
  Switches und Router am Banner erkennen und die Funde mit einem Druck als Verbindungen anlegen. Schon gespeicherte Verbindungen (gleiche IP, gleicher Hostname oder Name, der auf diese IP zeigt) werden übersprungen, damit nichts doppelt erscheint.
  Mit *Windows* (Standard an) findet er auch Windows-Server ohne SSH: geprüft werden WinRM (5985/5986) und Remotedesktop (3389), ohne Anmeldung. Rechner mit WinRM werden als PowerShell-Verbindung angelegt (eigener *Windows-Benutzer*, z. B. `FIRMA\admin`; das Passwort fragt sshTermy beim Verbinden), Rechner mit nur Remotedesktop werden angezeigt, aber nicht angelegt.
- **Tunnel-Manager**: `-L`, `-R`, `-D` (SOCKS5) und One-Click-Web-Services mit lokaler URL; pro Verbindung gespeichert, ein Klick schaltet an/aus, auf Wunsch startet ein Tunnel mit der Verbindung; läuft auch über Jump-Hosts
- **localhost-Link → Tunnel**: Ein Programm auf dem Server gibt `http://localhost:3000` aus (Dev-Server, Jupyter, Grafana): Strg+Klick öffnet die Seite hier über einen Schnelltunnel (lokal derselbe Port, wenn frei, sonst ein freier; Rechtsklick bietet „über Tunnel öffnen“ oder ohne). Schnelltunnel stehen im Tunnel-Panel (F4) und enden mit der Verbindung. `l` in F4 zeigt die Dienste, die am Server lauschen (`ss -ltn`, nur lesend, mit Programm, wo sichtbar); ⏎ öffnet einen davon genauso.
- **Vermittler für Server hinter NAT/Firewall**: der Server baut selbst die Verbindung zu einem Vermittler auf (`sshtermy anker`), sshTermy erreicht sein sshd darüber, ohne offenen Port. SSH läuft Ende-zu-Ende, Dateien und Tunnel gehen wie gewohnt. Den Vermittler bringt sshTermy selbst mit (`sshtermy vermittler`), alternativ dient Speech on DGX Spark als Vermittler ([Anleitung](docs/vermittler.md))
- **Sitzung live teilen** (Palette „teilen“): ein kurzer Dialog, nichts einzurichten. Im selben Netz teilt sshTermy direkt ohne Vermittler, sonst über den eigenen oder einen öffentlichen Vermittler (`sshtermy relay start --offen`). Der Zuschauer bekommt einen kurzen Code wie `7-taube-kompass-ofen` (oder Link/QR-Code; `m` in der Einladung öffnet eine fertige E-Mail im Mailprogramm) und tippt ihn in seine Palette. **Ohne sshTermy geht es im Browser** (auch am Handy): Der Browser-Link `https://…/zusehen/#7-taube-kompass-ofen` bzw. der QR-Code öffnet eine Seite, die der Gastgeber im LAN selbst ausliefert (sonst der Vermittler); Anmeldung und Entschlüsselung laufen dort im Browser mit demselben Code, Anklopfen und Prüfwörtern (im LAN warnt der Browser einmal vor dem selbst ausgestellten Zertifikat; abschaltbar im Dialog mit *Auch im Browser zusehen*). Der Code ist nach einem Rateversuch verbraucht (PAKE mit zusätzlichem ML-KEM-768, quantensicher: der Vermittler erfährt den Schlüssel nie; jeder Bildschirmrahmen ist nummeriert und signiert, beide Seiten brauchen sshTermy ab Dezember 2026), der Zuschauer klopft an und du lässt ihn nach Vergleich von drei Prüfwörtern herein. Solange geteilt wird, zeigt der Tab einen roten Punkt und „● LIVE · 1 Zuschauer · 28 min“; das Teilen endet von selbst (15 min … 4 h), Zuschauer sehen erst ab jetzt, Passwortabfragen pausieren die Übertragung, das Sitzungsprotokoll hält fest, wer zugesehen hat; ein Klick auf den LIVE-Chip verwaltet die Zuschauer. Zuschauer sehen nur zu; Mitschreiben nur auf Bitte („Hand heben“), ⏎ bei produktiven Verbindungen braucht dein OK. Noch kein Vermittler? Der Vermittler-Assistent richtet ihn per SSH auf einem deiner Server ein (und entfernt ihn wieder); Kopplungscodes kommen direkt aus sshTermy
- **KI-Copilot** für jeden OpenAI-kompatiblen Endpunkt (`/v1/chat/completions`: OpenAI, vLLM, SGLang, Ollama, LiteLLM, LocalAI)
  - **Befehlspalette** (Strg+Leertaste): ein Eingabefeld für alles, Text wird Ziel oder Frage; ohne Text nur Häufiges, Verbindungen und Ordner je Bereich (KI, Sitzung, Suchen & Logs, Tabs & Ansicht, Netzwerk, Team …), Tippen findet alles direkt; Rechtsklick im Manager öffnet ein Menü zur Verbindung oder zum Ordner
  - **Menüeinträge leicht finden**: Die Suche der Palette verzeiht Tippfehler (`farbshema`), ä/ae und die Reihenfolge der Wörter, kennt jeden Eintrag auf Deutsch und Englisch, dazu Alltagswörter (`dark mode`, `schrift`, `upload`, `port weiterleiten`) und den Hilfesatz, und sortiert die Treffer nach Güte. Jeder Treffer zeigt, wo er wohnt (*Einstellungen › Aussehen*), → springt dorthin. **Häufig** lernt aus dem, was du über die Palette startest (nur auf diesem Rechner gezählt), `*` oder Rechtsklick heftet einen Eintrag oben an. **Hier** zeigt zuerst die Aktionen des aktuellen Bildschirms (Dateiansicht, gewählte Verbindung oder Ordner im Manager). Eine getippte Taste (`alt+e`, `f6`, `strg t`) zeigt, was sie tut und welche Alt-Tasten noch frei sind. Nichts gefunden? *Meintest du …* bietet die nächsten Einträge an, und Tab fragt die KI „Wo finde ich …?“ (sie bekommt nur die Liste der Menüeinträge, keine Sitzungsdaten). Startest du etwas mit eigener Taste zum dritten Mal über das Menü, nennt ein Tipp einmal die Taste (höchstens ein Tipp am Tag; abschalten: in der Palette „Tipps“ suchen). Einträge, die mit einem Update kamen, tragen 14 Tage ein grünes **NEU** (auch in F1); Hilfe › *Neu seit dem letzten Update* listet sie. Einstellungen, die vom Standard abweichen, haben einen gelben Punkt, `!` zeigt nur diese, Entf setzt eine zurück. In F1 wählt ↑↓ eine Zeile, ⏎ führt sie aus, Strg+Leertaste zeigt sie in der Palette, und eine gedrückte Tastenkombination (z. B. Alt+E) zeigt, was sie tut
  - **Ghost-Text** beim Tippen (Tab übernimmt): zuerst aus deinem Verlauf (dieser Tab, dann die Befehle, die auf dieser Verbindung schon liefen), sofort und ohne KI; die KI wird nur gefragt, wenn der Verlauf nichts weiß (Palette „Ghost-Text zuerst aus dem Verlauf“)
  - **Folgebefehle** nach jedem Enter (Alt+1…4 fügt ein)
  - **Ziel-Modus / Agent** (F2): Ziel setzen, die KI schlägt Schritt für Schritt genau einen Befehl mit Begründung vor, du bestätigst. Text im Panel (Ziel, Schritte, Ausgaben, Fehlermeldungen) lässt sich mit der Maus markieren und wird gleich kopiert.
    Mehrzeilige Inhalte (Konfigurationsabschnitte, Skripte) kommen als Datei, die sshTermy nach ⏎ per SFTP in `~/.sshtermy-agent/<lauf>/`
    anlegt, nie als Heredoc im Befehl; Konfigurationsdateien werden gesichert und ergänzt statt ersetzt
    (`docker cp` in einen Container gilt als Gefahr). Ist die Antwort des Modells unbrauchbar, fragt sshTermy einmal nach und nennt den Fehler (kaputtes JSON; eine abgeschnittene Antwort bekommt mehr Platz und die Bitte um eine kürzere Fassung); Backslashes aus sed-/grep-Mustern in Skripten werden richtig gelesen.
    Befehle, die die Shell am Fortsetzungs-Prompt `>` stehen ließen (offenes Anführungszeichen, Heredoc, `|` am Ende, `if` ohne `fi`),
    gehen zurück ans Modell statt ausgeführt zu werden. Bleibt ein von sshTermy gesendeter Befehl (Ziel, Agent, Plan, KI fragen,
    Begleiter, Favoriten, Vorgang über mehrere Fenster) trotzdem am `>` hängen, bricht sshTermy ihn mit Strg+C ab, meldet den
    Schritt als Fehlschlag und schickt erst dann den nächsten Befehl.
    Im Einsatz: `?` gibt der KI mitten im Ziel eine Anweisung („nimm docker compose, nicht docker-compose“), ⇧S überspringt einen
    Schritt mit Grund. Wartet ein Befehl auf eine Eingabe (`[Y/n]`, `less`/`(END)`, `--More--` am Switch, „Press any key“), zeigt
    das Panel Knöpfe dafür (j / n / q / Leertaste / Strg+C); der Agent hält dort an. Bevor ein Schritt Dateien ändert (`sed -i`,
    `tee`, `>`, `cp`/`mv` auf eine Datei, `rm`), sichert sshTermy sie per SFTP; am Ende holt `u` alles mit einem Befehl zurück
    (neu angelegte Dateien werden gelöscht). `f` startet ein Folgeziel, das die Schritte davor kennt. Was du während des Ziels
    selbst tippst, bekommt die KI als Schritt mit Ausgabe. Reißt die Verbindung ab, hält das Ziel an; nach dem Neuverbinden setzt
    ⏎ es fort und die KI prüft zuerst den Stand. Jedes Ziel landet im **Zielverlauf** der Verbindung (nur auf diesem Rechner):
    ↑↓ im Zielfeld, ⏎ startet es erneut, Strg+D entfernt es. Der Tab zeigt den Zustand des Ziels (◎ läuft, gelb = wartet auf
    dich, grün = erreicht) und die Zahl der Schritte; wartet ein Ziel in einem verdeckten Tab auf dich, kommt eine Einblendung,
    ist sshTermy im Hintergrund, eine Desktop-Benachrichtigung.
  - **Änderungen ansehen** (`d` nach Ziel oder Agent): Jede Datei, die ein Schritt geändert hat, als Diff (vorher → jetzt) mit +/− je Datei, neu angelegte und gelöschte markiert; nur mit sudo lesbare Dateien liest sshTermy mit `sudo -n cat`. `u` holt danach alles zurück.
  - **Gegenprüfung** (Standard an): Meldet die KI „Ziel erreicht“, prüft eine zweite, unabhängige KI-Anfrage nach (ein Ersatz-Anbieter, wenn eingerichtet, sonst dasselbe Modell mit frischem Blick). Sie darf bis zu drei rein lesende Prüfbefehle vorschlagen, die sshTermy unsichtbar in einem eigenen SSH-Kanal ausführt (was nicht sicher nur liest, fällt weg), und urteilt dann: *bestätigt* oder *Zweifel* mit Befund, unter „Ziel erreicht“; Zweifel kommen auch als Meldung. `g` prüft von Hand (noch einmal); abschalten in der Palette („Gegenprüfung“).
  - **Agent-Modus** (F2, Tab wählt den Modus): Der Agent arbeitet selbstständig bis zum Ziel. Er führt Befehle aus,
    sieht Ausgabe und Exit-Code, legt Skripte per SFTP in `~/.sshtermy-agent/<lauf>/` an und führt sie aus (erst Probelauf).
    Stufen: *Vorsichtig* (Standard; nur Lesendes läuft allein), *Normal* (alles außer Gefahr, sudo und Code in der Zeile wie `python -c`, `bash -c`, `eval`; als root angemeldet oder unter Windows fragt jede Änderung, weil es dort kein sudo zum Anhalten gibt), *Voll* (auch sudo).
    Gefahrenbefehle, auch jede Zeile eines Skripts, warten immer auf dich; auf Produktiv-Hosts und Netzwerkgeräten fragt
    jede Änderung nach. Grenzen: 50 Schritte (⏎ erlaubt 50 weitere, höchstens 500), 15 Minuten, 3 Fehler in Folge. Esc oder Tippen im Terminal hält ihn an,
    `?` gibt ihm eine Anweisung. Am Ende: die vollständige Zusammenfassung (blättern mit Bild↑/Bild↓ oder Mausrad, `c`
    kopiert sie, `l` zeigt sie groß), geänderte Dateien, `s` speichert den Lauf als Runbook samt
    Skripten, `r` löscht die Skripte auf dem Host. Jeder Schritt steht als „Agent“ im Sitzungsprotokoll.
    **Immer erlauben**: Hält der Agent bei einem Befehl an, merkt `a` ein Muster für diese Verbindung, z. B. `systemctl status *` (`*` = beliebiger Text); passende Befehle laufen danach ohne Rückfrage, in jeder Stufe. Ketten, Umleitungen und Code in der Zeile (`;` `&&` `|` `>` `$(`, `python -c`) passen nie zu einem Muster; Gefahrenbefehle, Befehle, die Geheimnisse lesen, Netzwerkgeräte und ein freigegebener Plan gehen immer vor. Palette *Immer erlaubte Befehle (Agent)* zeigt die Muster, ⏎ löscht eins. Geht mit der Verbindung in den Sync, nie aus einem Team-Ordner.
  - **Plan-Modus** (F2, Tab bis „Erst planen“): Die KI sieht sich erst nur mit lesenden Befehlen um und schreibt dann
    einen vollständigen Plan (Schritte, Skripte, Risiken, Prüfung). Schritte streichen (Leertaste), ändern (`e`), neu
    planen lassen (`?`), Ausführung wählen (Tab: Schritt für Schritt oder Agent-Stufe) und mit ⏎ freigeben. Der Agent
    hält sich dann an den Plan: ein ändernder Befehl oder eine Datei, die nicht im Plan steht, hält ihn an.
    Strg+S speichert den Plan als Runbook.
    Ziel-, Agent- und Plan-Modus zeigen den Fortschritt als Zeitleiste: erledigte Schritte mit ✓ und Dauer samt letzter
    Ausgabezeile, der laufende Schritt mit Lichtlauf, geplante Schritte als ○.
  - **Vorgang über mehrere Fenster** (Alt+V): die offenen Tabs und Bereiche, die zu einer Arbeit gehören (Webserver,
    Datenbank, Switch …), zu einem *Vorgang* verbinden. Fenster bekommen feste Nummern (Tab-Leiste, Bereichstitel,
    farbiges Kennzeichen). Die KI sieht dann alle zugleich; je Fenster wählst du, was sie sieht (nur Profil, + Befehle,
    + Ausgabe; Tag `ki-aus` blendet ein Fenster aus). Eine Frage bekommt eine Antwort, die bei jedem Schritt das Fenster
    nennt (1…9 tippt einen Schritt in sein Fenster vor); `z` macht daraus einen *Fahrplan*, der Fenster für Fenster
    führt und Werte mitnimmt (`{{web02-ip}}` in Fenster 2 gelesen, in Fenster 3 verwendet); `p` zeigt den *Plan in
    Bahnen*, je Fenster eine Spalte, mit Rückweg; Tab lässt den Agenten Lesendes allein ausführen, jede Änderung wird
    nur vorgetippt. Vor jedem Vortippen prüft sshTermy das Zielfenster: gleicher Host-Key, Prompt zeigt den erwarteten
    Rechner, Prompt frei, Befehl passt zum System, sonst hält es an und fügt nichts ein. Gefahr braucht ⏎ im Vorgang und
    ⏎ im Fenster. Der Begleiter verbindet Fehler über Fenster hinweg („Ursache vermutlich in Fenster 3“), und `r`
    schreibt einen Rückblick mit Zeitleiste aller Fenster, Rückweg und offenen Punkten (Change-Protokoll als Markdown
    oder Runbook).
  - **KI-Begleiter** (Alt+K wählt die Stufe, Alt+J öffnet seine Leiste): Die KI liest mit und meldet sich von selbst.
    Feste Regeln entscheiden, *wann*; die KI nur, *was* sie sagt (sie darf auch still bleiben). Er spricht in der Vorschlagszeile über den Tasten (vorn seine Bemerkung, dahinter die Vorschläge
    „Als Nächstes“, so viele ganz passen; eine lange Bemerkung endet mit „… Alt+J“), sonst steht dort rechts nur seine Stufe.
    *Leise*: eine Bemerkung nur, wenn ein Befehl fehlschlägt, eine getippte Zeile vor ⏎ riskant ist (`chmod 777`, `rm -rf`,
    `ufw disable` …; Alt+1 ersetzt die Zeile durch die sicherere Variante) oder sich derselbe Befehl wiederholt.
    *Gesprächig*: ein Kommentar zu jedem Befehl (gebündelt, höchstens alle 20 s, ersetzt die Folgebefehle). *Coach*:
    erkennt dazu, worauf du hinarbeitest („HTTPS für shop.example.de einrichten“), und bietet an, den Rest an den
    Plan-Modus (`p`) oder den Agenten „Vorsichtig“ (`g`) zu geben; beim Schließen des Tabs gibt es einen Rückblick, der
    Tatsachen ins Systemprofil übernimmt und die Sitzung als Runbook speichert. Grenzen: Anfragen pro Stunde und ein
    geschätztes Tagesbudget in Tokens. Nichts geht hinaus bei Passwortabfragen, in Vollbild-Programmen (vim, less, top),
    bei privaten Befehlen (Leerzeichen am Anfang) oder solange Ziel/Agent/Plan läuft; Tag `begleiter-aus` schaltet ihn
    pro Verbindung ab. *Begleiter nur mit eigener KI* beschränkt ihn auf eigene Endpunkte, *Filter aus bei eigener KI*
    lässt das Entfernen von Geheimnissen weg, aber nur, solange jede Anfrage an eine eigene KI geht.
  - **Eigene KI-Server** (Einstellungen › KI): Hosts wie `llm.firma.de`, die außerhalb des eigenen Netzes stehen (per
    API erreichbar), zählen dann wie lokale Endpunkte für „nur eigene KI“ und den Filter-Schalter des Begleiters.
  - **Runbooks**: Ziele mit den ausgeführten Befehlen speichern (Strg+S) und wiederverwenden, der Agent nimmt sie als Vorlage
  - **Endpunkt-Test und Modellauswahl** in den KI-Einstellungen (Strg+T testet, Strg+L listet die Modelle von `/v1/models`)
  - **KI fragen** (F3) mit Terminal-Kontext, Befehle aus der Antwort als Karten mit Syntaxfarben: einfügen (⏎/1…9), ausführen (a), kopieren (c), Erklärung einklappbar (z); schlägt ein Befehl aus einer Karte fehl, zeigt die Karte den Fehler und einen korrigierten Befehl (vom Begleiter oder eigens erfragt), u übernimmt ihn, gleiche Fehler in anderen Karten werden mitkorrigiert und die Korrektur fürs Gerät gemerkt; die KI kennt das heutige Datum und schreibt Datum/Uhrzeit in Befehlen im Format des Programms (ISO statt „10.11.“); Esc oder Strg+C bricht eine laufende Antwort ab, n stellt eine neue Frage, f eine Folgefrage mit dem bisherigen Verlauf
  - **KI-Befehle vorab auf dem Host geprüft** (Idee aus [lxask](https://github.com/arxhr007/lxask), MIT): bevor ein Befehl aus einer Karte eingefügt oder ausgeführt wird, fragt sshTermy unsichtbar über die offene Sitzung beim echten Host nach, ob es das Programm gibt (`command -v`) und ob jede Option und jeder Unterbefehl in dessen man-Seite oder `--help` steht. Erkannt werden auch macOS/BSD-Formen unter Linux (`top -l`, `pbcopy`, `sed -i ''`), der Paketmanager der falschen Distribution, offene Anführungszeichen und alles, was die Frage ausschließt („ohne lsof“, „kein sudo“); Pfade, Dateiendungen, Ports und Zeiträume aus der Frage müssen im Befehl stehen, und ein Löschen fällt auf, wenn du nur ansehen wolltest. Bekannte Ausrutscher werden gleich repariert (`grep` auf einen Ordner bekommt `-r`, `ps … | head -n 1` behält die Datenzeile, `rpm -qa` wird unter Debian zu `dpkg -l`). Was offen bleibt, steht auf der Karte als *unbestätigt* mit Grund, und die KI bekommt mit diesen Hinweisen einen zweiten Versuch. Netzwerkgeräte und Windows werden übersprungen; abschaltbar unter Einstellungen › KI › *KI-Befehle vorab prüfen*
  - **Satz → Befehl** (Strg+G): am Prompt in eigenen Worten tippen, was du willst („zeig die 5 größten Dateien hier“), Strg+G ersetzt die Zeile durch einen geprüften Befehl, ausgeführt wird nichts
  - **Befehl erklären ohne KI** (Alt+H, `e` auf einer Karte): erklärt die getippte Zeile (oder den letzten Befehl) Teil für Teil aus der man-Seite oder `--help` des Hosts, geht offline und ganz ohne KI
  - **Passend zur vorhandenen KI**: ist keine KI eingerichtet, sind alle KI-Funktionen ausgeblendet, Prüfen, Reparieren und Erklären oben gehen trotzdem. Eine **kleine Offline-KI** lädt ein Knopf herunter (Einstellungen › KI › *Kleine Offline-KI herunterladen*, etwa 1 GB: das lxask-Modell, 1,5B, betrieben von [llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server` unter Windows, macOS und Linux, jede Datei wird gegen ihre SHA-256 geprüft, ohne Prüfsumme lädt nichts). Sie startet nur, wenn keine andere KI antwortet, lauscht nur auf 127.0.0.1 mit einem Zugangsschlüssel je Start und beendet sich nach 30 Minuten ohne Nutzung. Sie reicht für einzelne Befehle (KI fragen, Strg+G); Ziel-, Agent- und Plan-Modus, Begleiter, Ghost-Text von der KI und andere anspruchsvolle Funktionen bleiben ausgeblendet, bis eine größere KI angebunden ist. Die Marke in der Kopfzeile zeigt *◆ keine KI* oder *◆ Offline-KI*
  - **Systemprofil pro Verbindung**: sshTermy erkennt System, Version und Befehlssatz (Linux mit Paketmanager und
    Init-System, macOS, Windows, ArubaOS-Switch/ProCurve, ArubaOS-CX, Cisco IOS, Junos, RouterOS, Comware, UniFi-Switches …) aus
    SSH-Kennung, unsichtbarer Abfrage (nur Server) und dem mitgelesenen Terminal (Netzwerkgeräte, ohne Exec).
    Das Profil geht in jeden KI-Prompt; Befehle, die das Gerät mit „% Invalid input“ ablehnt, merkt es sich und die
    KI schlägt sie nicht mehr vor. Im Manager editierbar (System, Befehlssatz, KI-Notizen). In der Palette schreibt
    „Für dieses System umschreiben“ einen Befehl in den passenden Dialekt um.
  - **Befehlssätze je Hersteller**: Was sshTermy an einem Gerät tippt (Blättern aus, Version, CPU/RAM, Ports, VLANs,
    Konfiguration, Logs, Syslog einrichten), wie es die Ausgabe liest und was es der KI sagt, steht je Hersteller in
    einer YAML-Datei, mit Varianten für ältere oder neuere Firmware. 48 eingebaut: Switches (Cisco, Arista, Aruba, HPE
    Comware, Huawei, Dell, Extreme, Ruckus, Allied Telesis, Netgear, Zyxel, TP-Link, Lancom …), Firewalls (FortiGate,
    Palo Alto, Sophos, Check Point, SonicWall, WatchGuard, Cisco ASA, pfSense, OPNsense, VyOS, EdgeOS), WLAN-Controller
    (Aruba, Cisco WLC) und Appliances (Proxmox, ESXi, Synology, QNAP, TrueNAS, iLO, iDRAC). Palette › Einstellungen › Netzwerkgeräte ›
    *Befehlssätze*: `n` neuer Satz auf Basis eines eingebauten, `e`/`o` im Formular oder in der Datei bearbeiten, `t` am
    offenen Gerät testen, `k` KI-Entwurf aus dem Terminal, `l` die am Gerät korrigierten Befehle übernehmen, `x`/`i`
    Export/Import; Sätze geteilter Verbindungen gehen mit der Team-Freigabe mit, eigene Sätze auch mit dem Sync (am anderen Rechner mit `f` übernehmen). Sicherheit: eigene Sätze tippen nur
    Lesebefehle, können Gefahrenregeln nur ergänzen (eingebaute nie abschwächen), erkennen ein Gerät erst, wenn kein
    eingebauter Satz passt, Syslog-Schritte werden jedes Mal gezeigt und geprüft, und Team-Sätze bleiben aus, bis du sie
    freigibst (nach jeder Änderung erneut, mit Diff).
  - **Fehler erklären**: schlägt ein Befehl fehl, bietet die Vorschlagszeile „Warum? & Fix“ an (Alt+0). Die KI bekommt
    Befehl, Exit-Code und Ausgabe und antwortet mit Ursache und einfügbaren Befehlen
  - **Log-Diagnose**: Palette „KI: Log/Ausgabe auswerten“ (oder Text markieren, dann Palette): Die KI liest die Markierung
    bzw. die letzten 400 Zeilen (journalctl, `show logging`, dmesg …) und antwortet mit Lage, Auffälligem samt Zeitpunkt,
    wahrscheinlicher Ursache und lesenden Prüfbefehlen als Karten
- **Sitzungsprotokoll** (Manager: `l`): jede Sitzung wird lokal und verschlüsselt mitgeschrieben (Befehle, Ausgabe,
  Fehlschläge), durchsuchbar, mit KI-Zusammenfassung einer Sitzung (`z`) oder aller Treffer (`Z`, z. B. nach einem Host
  suchen: „Was habe ich auf Host X gemacht?“) und Markdown-Export (`x`). Ein Tag oder Host zeigt einen Aktivitätskalender (ein Kästchen
  je Tag, heller = mehr Befehle, Klick springt zum Tag) und zu welcher Tageszeit gearbeitet wurde. **Änderungsbericht** (`b`): Die KI schreibt aus
  einem Tag, einem Host oder einer Sitzung, was auf welchem Host geändert wurde (mit Befehlen, Fehlschlägen, Offenem),
  fertig für Ticket oder Doku; er liegt sofort in der Zwischenablage und als Markdown-Datei in Downloads
- **Sync zwischen Rechnern**: Verbindungen, Tunnel, Runbooks und Einstellungen Ende-zu-Ende verschlüsselt über einen Cloud-Ordner
  (OneDrive, Dropbox, iCloud, Syncthing) oder direkt über dein NAS (Synology, QNAP, Nextcloud, jeder WebDAV-Server)
- **Import** bestehender Verbindungen aus `~/.ssh/config`, PuTTY (Registry oder `.reg`-Export), MobaXterm
  (`MobaXterm.ini`, `.mxtsessions`), Ansible-Inventaren (INI oder YAML) und CSV (auch der Geräte-Export von NetBox), mit Jump-Hosts und Ordnern, ein Tastendruck (i im Manager). `e` dort exportiert alle Verbindungen als CSV (ohne Passwörter)
- **Server live aus Inventaren**: Proxmox VE (VMs, Container, Knoten), NetBox (Geräte und VMs), Hetzner Cloud und
  AWS EC2 über ihre API, nur lesend (`l` im Import-Fenster oder Palette › Verbindungen & Daten). Jeder Abgleich zeigt, was neu,
  geändert oder weg ist; die Automatik prüft beim Start und alle 6 Stunden oder legt neue Server gleich an. Gelöscht wird nie ohne Rückfrage
- **Gesamtsicherung / Umzug auf einen neuen Rechner** (Palette › Verbindungen & Daten oder `sshtermy backup`): der
  ganze Datenordner (Verbindungen, Schlüssel, Protokolle, Switch-Sicherungen, known_hosts, Einstellungen) als eine
  mit dem Master-Passwort verschlüsselte Datei (Argon2id + AES-256-GCM). Einspielen ersetzt nach Rückfrage und
  Neustart alles; der bisherige Stand bleibt daneben als `….vorher-<Datum>`
- **26 Themes** mit Live-Vorschau (a im Manager): dunkle wie Nacht, Polarnacht, Tiefsee, Graphit, Vampir, Kirschblüte, Abendrot, Neon, Tusche, Wald, Kreide, Lagune, Solar, Lagerfeuer, Bernstein und Matrix, helle wie Hell, Papier, Frost, Sand, Morgenrot und Minze, dazu Hochkontrast und Farbenblind (dunkel und hell), **eigene Farben** und einheitliche Menüsymbole (Text-Tags oder Nerd Font) und **frei belegbare Tastenkürzel** (b im Manager)
- **Deutsch und Englisch**: Sprache in der Palette („Sprache“/„Language“) oder im Über-Dialog (F12 → `l`) umschalten;
  die Wahl wird gespeichert und mit dem Sync übernommen. Beim ersten Start richtet sich sshTermy nach der Systemsprache
- **Fensterstil** (Palette „Fensterstil“): Dialoge, Palette und Auswahl werfen einen Schatten, dahinter wird es etwas
  dunkler, und Kopfzeile und Logo tragen einen sanften Farbverlauf; wahlweise mit runden Ecken oder ganz flach wie früher (ohne Schatten und Verläufe)
- **Farbiger Rahmen je Tab**: jedes Terminal, allein oder als Bereich der geteilten Ansicht, bekommt einen Rahmen in der Farbe seiner Verbindung, und sein Name in der Tab-Leiste und im Bereichstitel steht in derselben Farbe. Farbe je Verbindung im Formular wählbar („Farbe“); automatisch heißt prod rot, test grün, labor blau, sonst jeder offene Tab eine eigene Farbe, nie Rot, Rot bedeutet also immer produktiv. Palette › Einstellungen › „Farbiger Rahmen um jeden Tab“ schaltet es ab
- **Aktives Fenster auf einen Blick**: Der aktive Tab in der Leiste oben und der Titel des aktiven Bereichs sind in der Tab-Farbe gefüllt, fett und mit ▶ markiert, sein Rahmen ist dick; alle anderen bleiben gedämpft auf eigener Fläche. Lesbar in allen 26 Farbschemata und auch ohne Farbe (▶, Fettdruck, dicker Rahmen)
- **Lesbar in jedem Farbschema**: Ausgabe von Programmen auf dem Server, die das Theme nicht kennen (z. B. Claude Code, bat oder delta im dunklen Modus auf einem hellen Theme), wird auf mindestens 4,5:1 Kontrast angehoben (Hochkontrast 7:1), ANSI-Farben kommen aus einer Palette passend zu hell oder dunkel, Abgedunkeltes rechnet sshTermy selbst aus. Markierungen erscheinen in der Akzentfarbe des Themes statt nur umgekehrt. Rahmen-, Block- und Braille-Zeichen (Bilder, Diagramme) behalten ihre Farben. Ein Test prüft jede Zelle jedes Bildschirms in allen 26 Themes
- **Barrierearm** (Einstellungen › Aussehen): keine Animationen, Formen statt nur Farben (× für „nicht erreichbar“);
  dazu die **Farbenblind-Themes** (Blau/Gelb/Orange statt Grün/Rot, Okabe-Ito-Farben)
- **Lebendige Oberfläche** (Palette „Bewegung“: voll, dezent, aus): Spinner im Tab beim Verbinden, Tabs leuchten bei
  Erfolg grün und bei Fehlern rot auf, ein pulsierender Punkt zeigt neue Ausgabe in verdeckten Tabs, Maus auf einem Tab
  zeigt eine Karte mit Ziel, Dauer und Latenzverlauf. Im Manager „atmen“ die Online-Punkte, ein Ausfall blinkt und meldet
  sich (geprüft werden die im Manager sichtbaren Verbindungen, ein Ordner sofort beim Aufklappen; Einstellung
  „Online-Punkt“: aus, sichtbare, alle), die Details zeigen den Verlauf der Erreichbarkeit und bei verbundenen Servern CPU/RAM/Platte als Balken.
  Beim Verbinden zeigt eine Karte die Schritte (Verbindung, Host-Schlüssel, Anmelden, Shell) mit Zeiten und einem
  Fortschrittsbalken mit Lichtlauf, danach blendet die Shell von oben ein. Was du beim Verbinden schon tippst, geht
  nicht verloren: Die Karte zeigt es, und es landet am Prompt, sobald die Shell steht (⏎ wird nie vorausgeschickt,
  Esc bricht ab). Die KI-Antwort schimmert „denkt nach …“ und
  tippt sich gleichmäßig, Panels blenden ein. In der Befehlspalette leuchten die getroffenen Buchstaben, die Zeilen
  blenden nacheinander ein und der Auswahlbalken folgt den Pfeiltasten sofort. Die Kopfzeile zeigt die Latenz als kleine Kurve (rot und
  „▲ zäh“ bei schlechter Leitung). In der geteilten Ansicht leuchtet die Trennlinie neben dem aktiven Bereich, beim
  Wechsel und beim Zoom (Alt+Z) gleitet ein Rahmen mit.
  Gezeichnet wird nur, solange sich etwas bewegt; Barrierearm schaltet alles ab
- **MCP-Server** (`sshtermy mcp`, Protokoll 2026-07-28, ältere Clients gehen weiter): Claude und andere KI-Clients können Verbindungen auflisten und lesende Befehle ausführen, alles andere erst nach deiner Bestätigung in sshTermy; mit Rückfrage auch Tabs öffnen, in einen Tab tippen und auf ihn warten
- **Audit-Protokoll** (Einstellungen › Protokolle & Logs): wer hat wann auf welchem Host was getan: Verbindungen, Befehle
  (auch aus Agent-Modus und Broadcast), Dateiübertragungen, Config-Sicherungen, geänderte Verbindungen,
  Master-Passwort, Gesamtsicherungen und KI-Anfragen (nur Host/Modell). Jede Zeile ist verkettet und mit einem
  Schlüssel aus dem Store signiert; geänderte, gelöschte oder umsortierte Zeilen fallen auf. „Audit-Protokoll prüfen
  und speichern“ legt Prüfergebnis und lesbare Fassung in Downloads. Befehle mit führendem Leerzeichen erscheinen nur
  als „(privat)“
- **Läuft nach Fehlern weiter:** Ein Fehler an einer Stelle (KI-Antwort, Geräteausgabe, Dateiansicht) wird abgefangen,
  statt sshTermy samt allen Verbindungen zu beenden; **Selbstprüfung** mit `sshtermy doctor` oder Palette › Hilfe › Fehlersuche.
- **Debug-Protokoll für Fehlerberichte** (Einstellungen oder `sshtermy --debug`): Verbindungsversuche, Abbrüche,
  Updates, KI-Anfragen und Sync als Ereignisse, nie Passwörter oder Bildschirminhalte. Hilfe › „Debug-Protokoll
  bereinigt speichern“ legt eine Kopie ohne Hosts, IPs und Benutzernamen in Downloads, fertig für ein GitHub-Issue.
  Sehr langsame Bilder (über 50 ms) stehen dort auch
- **Adaptive Bildrate**: Flutet ein Server die Ausgabe (`cat` auf eine große Datei), zeichnet sshTermy nur so oft, wie ein
  Bild es zulässt, statt für jedes Stück; Tasten und Maus zeichnen immer sofort. Unveränderter Terminalinhalt wird nicht
  für jedes Bild neu aufgebaut. Palette „Leistungsanzeige“ bewertet die Zeichenzeit in Worten (flüssig/gut/etwas
  träge/ruckelt), zeigt je Bild einen Balken, Bilder pro Sekunde (1 im Leerlauf ist normal: gezeichnet wird nur bei
  Änderung), die mögliche Bildrate und die Ausgaberate; im Terminal steht sie links neben der F6-Leiste
- **Versionierung und Auto-Update** aus GitHub Releases (signiert). Vor dem Austausch wird die neue Programmdatei einmal gestartet und muss die angekündigte Version nennen; startet sie danach zweimal nicht sauber, stellt sshTermy die alte Version von selbst wieder her **Update-Kanal** (Einstellungen › Sicherheit › „Updates anbieten“): „sofort“ zeigt jede neue Version, „stabil“ erst Versionen, die seit einem Tag oder einer Woche veröffentlicht sind. `sshtermy -update` nimmt immer die neueste.
- **Zwei sshTermy gleichzeitig** (zweites Fenster, zweiter Start): Jedes bemerkt, wenn das andere gespeichert hat, und lädt Verbindungen und Einstellungen neu, statt sie zu überschreiben. Schlägt das Speichern fehl (Platte voll, Ordner schreibgeschützt), erscheint eine Meldung

Das Bedienkonzept der KI (Vorschläge, Ziel-Modus, feste Gefahrenregeln) stammt aus dem Fernzugang-Assistenten von
[speech-on-dgx-spark](https://github.com/db9979/speech-on-dgx-spark); die Technik ist hier neu in Go gebaut.

---

## Installation

📖 Anleitung mit Animationen: **https://db9979.github.io/sshtermy/de/**

**Paketquellen** (die kümmern sich auch um Updates):

```
winget install db9979.sshTermy                                   # Windows (sobald im winget-Katalog freigegeben)
brew tap db9979/sshtermy https://github.com/db9979/sshtermy      # macOS und Linux
brew install --cask sshtermy                                     # macOS: die App (sshTermy.app + Befehl)
brew install sshtermy                                            # oder nur der Befehl (macOS, Linux)
echo "deb [trusted=yes] https://db9979.github.io/sshtermy/apt ./" | sudo tee /etc/apt/sources.list.d/sshtermy.list
sudo apt update && sudo apt install sshtermy                     # Debian, Ubuntu, Raspberry Pi OS (amd64, arm64, armhf, riscv64)
```

Über die Homebrew-Formel oder apt installiert, tauscht sshTermy sich nicht selbst aus, sondern zeigt den
Update-Befehl; die Mac-App (Cask) aktualisiert sich selbst.

Oder lade die passende Datei aus den [Releases](https://github.com/db9979/sshtermy/releases/latest):

| System | Datei |
|---|---|
| Windows 11 ARM64 (Surface Pro X/11, Snapdragon X) | `sshtermy_windows_arm64.exe` |
| Windows x86 32 Bit | `sshtermy_windows_386.exe` |
| Windows x64 | `sshtermy_windows_amd64.exe` |
| macOS-App (Apple Silicon + Intel) | `sshtermy_macos_app.zip` (entpacken, `sshTermy.app` nach Programme ziehen) |
| macOS nur Befehl | `sshtermy_darwin_arm64` / `sshtermy_darwin_amd64` |
| Linux | `sshtermy_linux_amd64` / `sshtermy_linux_arm64` / `sshtermy_linux_arm` (32 Bit ARMv7) / `sshtermy_linux_riscv64` |

**macOS (und Linux): eine Zeile im Terminal** installiert die neueste Version, prüft die Prüfsumme und legt
die Mac-App `~/Applications/sshTermy.app` an (Doppelklick oder Spotlight „sshTermy“ öffnet sshTermy im eigenen
Fenster mit Mac-Menüleiste, ganz ohne Terminal), dazu den Befehl `~/.local/bin/sshtermy`:

```
curl -fsSL https://raw.githubusercontent.com/db9979/sshtermy/main/install.sh | sh
```

sshTermy hat noch keine Apple-Developer-ID, die App ist deshalb nur ad hoc signiert. Im Browser geladen blockt
macOS sie beim ersten Start: einmal Systemeinstellungen › Datenschutz & Sicherheit › „Dennoch öffnen“. Der
Einzeiler und Homebrew sparen sich das beim Befehl; für eine einzelne im Browser geladene Datei: `xattr -d com.apple.quarantine sshtermy_darwin_arm64 && chmod +x
sshtermy_darwin_arm64`, dann im Terminal mit `./sshtermy_darwin_arm64` starten.

Windows: Doppelklick auf die `.exe` öffnet sshTermy im eigenen Fenster. Aus PowerShell oder cmd gestartet bleibt es
im Terminal; dort ist **Windows Terminal** empfohlen (Truecolor, F-Tasten, Unicode).

**Windows meldet „Der Computer wurde durch Windows geschützt“ / „Unbekannter Herausgeber“?** Die `.exe` ist noch
nicht codesigniert, und Windows markiert jede im Browser geladene Datei als „aus dem Internet“, deshalb warnt
SmartScreen bei jedem Start. Hast *du selbst* die Datei von der offiziellen
[Releases](https://github.com/db9979/sshtermy/releases/latest)-Seite geladen, lade `checksums.txt` aus demselben Release mit herunter, vergleiche die Prüfsumme
und entferne die Markierung dann einmal, in PowerShell im Download-Ordner
(mit deinem Dateinamen: `sshtermy_windows_amd64.exe`, `sshtermy_windows_arm64.exe` oder `sshtermy_windows_386.exe`):

```
Get-FileHash .\sshtermy_windows_amd64.exe                 # dieser Wert …
Select-String sshtermy_windows_amd64.exe .\checksums.txt  # … muss zu dieser Zeile passen
Unblock-File .\sshtermy_windows_amd64.exe
```

Ohne PowerShell: Rechtsklick auf die `.exe` › Eigenschaften › unten bei „Sicherheit“ **Zulassen** anhaken › OK.
Danach startet sshTermy ohne Warnung. Mach das nur bei einer Datei, die du selbst von der GitHub-Seite geladen hast,
nie bei einer von anderswo. sshTermy entfernt die Markierung nie selbst, das entscheidest du.
Mit winget installiert, kommt die Warnung meist nicht.

**ClockworkPi uConsole** (und ähnliche Handhelds): apt und der Einzeiler wählen für jeden Kern das passende Programm
(CM4/CM5 und A-06 mit 64-Bit-System: arm64, 32-Bit-Raspberry-Pi-OS: armhf, R-01: riscv64). Der 5"-Bildschirm reicht:
Mit gut lesbarer Schrift passen etwa 80×22 bis 106×30 Zeichen, sshTermy ist ab 80×24 ausgelegt; darunter lassen
Kopfzeile und Hilfe Details weg, statt Text abzuschneiden. Die Tastatur hat keine F-Reihe:
**Fn+1 … Fn+0 = F1 … F10, Fn+- = F11, Fn+= = F12**. Für ⇧F1 … ⇧F10 *zuerst* Shift halten, dann Fn und die Ziffer.
Alles steht auch in der Befehlspalette (**Strg+Leertaste**), mit dem Trackball lassen sich Tasten und Hinweise
anklicken, und im Manager mit `b` jede Taste umlegen.

```
sshtermy              # starten
sshtermy --version    # Version, Commit, Build-Datum
sshtermy --update     # auf die neueste Version aktualisieren
sshtermy -window      # eigenes Fenster statt Terminal (automatisch, wenn ohne Terminal gestartet)
sshtermy -tui         # immer im Terminal, nie ein eigenes Fenster
sshtermy --no-intro   # ohne Startanimation (dauerhaft: Einstellungen › Bewegung „aus“)
sshtermy --debug      # Debug-Protokoll für diesen Start (debug.log im Konfigurationsordner)
sshtermy backup [datei]   # Gesamtsicherung aller Daten (fragt das Master-Passwort)
sshtermy restore <datei>  # Gesamtsicherung einspielen (ersetzt alles, alter Ordner bleibt)
sshtermy mcp              # MCP-Server für KI-Clients (stdin/stdout), siehe „sshTermy als MCP-Server“
sshtermy doctor           # Selbstprüfung: Datenordner, Tresor, Schlüsselbund, SSH-Agent, Update-Signatur, Internet, Uhr
```

## Bedienung

📖 **Handbuch & FAQ** (Einrichtung, KI-Datenschutz, Netzwerkgeräte, Umzug, MCP): [db9979.github.io/sshtermy/de/handbuch.html](https://db9979.github.io/sshtermy/de/handbuch.html) · Palette › Hilfe › „Handbuch & FAQ“

🖨 **Kurzreferenz zum Ausdrucken** (A4, 2 Seiten): [Deutsch (PDF)](https://db9979.github.io/sshtermy/handout/sshtermy-kurzreferenz-de.pdf) · [English (PDF)](https://db9979.github.io/sshtermy/handout/sshtermy-quickref-en.pdf)

| Wo | Taste | Wirkung |
|---|---|---|
| Manager | ⏎ / n / e / d / / / t / s / y / l / p | verbinden / neu / bearbeiten / löschen / suchen / Tunnel / KI-Einstellungen / Sync / Sitzungsprotokolle / Steckbrief (Ordner: alle Maschinen) |
| | Leertaste / * | Verbindung markieren / alle sichtbaren markieren; danach wirken e (Sammeländerung), v und d auf alle markierten, Esc hebt auf |
| | Rechtsklick | Menü zu Verbindung oder Ordner: verbinden, bearbeiten, verschieben, Tunnel, SSH-Key, Desktop (RDP/VNC), in VS Code öffnen, Schnellbefehle, Wake-on-LAN, markieren, löschen; bei Ordnern auf-/zuklappen, neue Verbindung hier, als Raster öffnen |
| | Strg+Z | letztes Löschen rückgängig (Verbindung, Ordner, Runbook; 10 s, oder Klick auf den Hinweis) |
| Inventar-Quellen | ⏎ / n / e / d / t | abgleichen (zeigt neu, geändert, weg; Space wählt, ⏎ übernimmt) / neue Quelle / bearbeiten / entfernen (zweimal, Verbindungen bleiben) / selbst signiertem Zertifikat vertrauen |
| Verbindungsformular | Strg+T / Strg+S / Esc | Verbindung testen (erreichbar, Host-Key, Anmeldung) / speichern / schließen (fragt nach, wenn etwas geändert wurde; so in jedem Formular) |
| Getrennter Tab | ⏎ / e / k / x / w | neu verbinden / Verbindung bearbeiten / geänderten Host-Key vergleichen und übernehmen / Tab schließen / aufwecken (Wake-on-LAN) |
| | i / a / b | Verbindungen importieren (dort l: live aus Proxmox, NetBox, Hetzner, AWS) / Farbschema wählen (26 Themes, Vorschau) / Tastenkürzel anpassen |
| | c / F9 | SSH-Schlüssel erzeugen oder übertragen / Schnellbefehle bearbeiten (`q` tut im Manager nichts; in allen Unteransichten heißt es „zurück“) |
| | m / f / z | Broadcast an mehrere Hosts / Netzwerk-Scan / Zeitpläne (Strg+N neu, Strg+E bearbeiten, Strg+R jetzt, Strg+O an/aus, ⏎ letztes Ergebnis, Strg+L alle Läufe) |
| | w / g | Arbeitsplätze (gespeicherte Aufteilungen) / Ordner als Raster öffnen |
| | u | Aufgaben der Verbindung bzw. des Ordners: ⏎ als Ziel starten, n neu (⇧N für den Ordner), a abhaken, e ändern, Entf löschen |
| Ordner | o / r / v / d | Ordner anlegen („A / B“ verschachtelt) / bearbeiten (Name, KI-Hausregeln, Anmeldung für alle darin) / verschieben / auflösen (Inhalt bleibt) |
| | ← → Space / - + | Ordner zu-/aufklappen / alle zu bzw. auf |
| | Shift+↑↓ (Alt+↑↓), Maus ziehen | Reihenfolge ändern, in einen Ordner ziehen |
| | # , /#tag | nach Tag filtern, Suche über Name, Host, Ordner, Tags |
| Broadcast | Space / g / a, Tab, Strg+S, p | Host / Ordner / alle wählen, Hosts·Quelle·Befehl, prüfen und bestätigen, Probelauf an/aus |
| | ←→ / ↑↓ / z / c / r / x | Host-Spalte / blättern / groß / Ausgabe kopieren / nochmal / abbrechen |
| Netzwerk-Scan | Strg+S, Space / a, ⏎ | Scan starten, Funde wählen, als Verbindungen anlegen |
| Terminal | F2 | Ziel-Modus (Agent) |
| | F3 | KI fragen (Esc bricht die Antwort ab, n neue Frage, f Folgefrage, u Fix nach Fehler übernehmen, e Kartenbefehl ohne KI erklären) |
| | Strg+G | Satz am Prompt wird zum geprüften Befehl (ausgeführt wird nichts); bei leerem Prompt geht die Taste an die Shell. Strg+G, Strg+F und Strg+T gehen in Vollbild-Programmen (nano, vim, less, emacs) unverändert ans Programm |
| | Alt+H | getippten oder letzten Befehl aus der man-Seite des Hosts erklären, ohne KI |
| | F4 | Tunnel an/aus (⏎ oder Klick), a mit Verbindung starten, Web-Service im Browser öffnen, l Dienste, die am Server lauschen |
| | F5 | Dateien (SFTP): Tab Seite, ⏎/Doppelklick öffnen bzw. ansehen, c kopieren (hoch/runter), e eigener Editor, o Standardprogramm, Leertaste/a markieren, Strg/Umschalt+Klick markieren, Ziehen kopiert, Rechtsklick Menü, F2 umbenennen, ⇧F2 viele im Editor umbenennen, y Pfad kopieren, s sortieren, v Vorschau, n Ordner, d Papierkorb (Strg+Z zurück), ⇧D endgültig löschen, x/p ausschneiden/einfügen, z/u packen/entpacken, / Datei finden, g Orte, m Ordner merken, Alt+←/→ voriger/nächster Ordner, i Ordnergrößen, ⇧I doppelte Dateien, . versteckte; „permission denied“ → j j wiederholt mit sudo; im Betrachter / suchen, f mitlesen, w umbrechen, t CSV als Tabelle/Text, u Archiv entpacken |
| | F6 | Host-Übersicht: n Netz-Helfer (TLS, Ports, Subnetz, Cron), r/⏎ abfragen, t Zeitraum der Graphen 5 min/1 h, z groß, l Log-Blick, s Sicherheitscheck (OSV), h Härtungs-Check, a Schlüssel-Inventar, u Tunnel, o Verbindungen, i Inventar & Änderungen, p Steckbrief, w Kurven 24 h/7 Tage, c Container, K Kubernetes, b Switch-Config sichern, ↑↓ Stand, d Diff, v ansehen |
| | F6 c | Container: ⏎ Shell (Projekt: Logs), l Logs hier (Leertaste markiert mehrere), L Logs im Terminal, d Details, s/r sortieren/umdrehen, t Summen, v Gruppen, ←/→ zu-/aufklappen, R/o/u Neustart/Start-Stopp/Update einfügen, e Compose-Datei bearbeiten, X aufräumen, E Ereignisse, M Proxy-Karte, / suchen, k KI wertet Logs aus; in den Logs / Regex-Filter, w umbrechen, t Zeitstempel |
| | F6 K | Kubernetes: Tab/1–5 Workloads, Pods, Dienste, Knoten, Warnungen, n Namespace, c Kontext, f nur Probleme, / suchen, ⏎ Pods des Workloads/Knotens bzw. Shell im Pod, l Logs im Terminal, d beschreiben, k KI erklärt einen kaputten Pod, s/R/U Skalieren/Neustart/Zurückrollen einfügen, p Port weiterleiten, e bearbeiten, o Knoten sperren/freigeben, D leeren |
| | F7 / F8 | vorheriger / nächster Tab |
| | Alt+T | alle Tabs (Liste: springen, schließen, umbenennen, duplizieren, verschieben) |
| | Alt+S | in allen offenen Tabs suchen, ⏎ springt zur Trefferzeile |
| | Alt+G | zum nächsten Tab, der wartet (`?`, Passwort, `[j/N]`, Pager) oder sich gemeldet hat (`◆` KI-Agent wartet auf Freigabe, ✓/×) |
| | Alt+B | Übersicht über alle Tabs: wartet auf dich, läuft, zuletzt (24 h); ⏎ springt hin (auch im Manager) |
| | Alt+C | per Tastatur markieren: Pfeile/hjkl, w/b/e, v markieren, V Zeilen, y kopieren, Esc beenden |
| | Alt+Y | Zwischenablage-Verlauf: zuletzt Kopiertes, ⏎/Ziffer fügt ein |
| | Alt+A | Aufgaben dieser Verbindung |
| | Alt+X | Bildschirm und Verlauf leeren, die Eingabezeile bleibt |
| | Alt+Bild↑ / Alt+Bild↓ / Alt+O | zum vorigen / nächsten Befehl springen / Befehle des Tabs als Liste (⏎ hinspringen, Strg+C Ausgabe kopieren, Strg+K KI fragen, Strg+L lesen) |
| | Alt+N / Alt+W | neuer Tab / Tab schließen (auch `+` und `×` in der Tab-Leiste; `exit` oder `logout` schließt den Tab gleich, der letzte führt zurück in den Manager, bei einem Abbruch bleibt er offen; Palette › *Tab bei exit schließen* schaltet das ab; `+`, Alt+N und ein Klick aufs Logo `>_ sshTermy` öffnen den Verbindungs-Manager: ⏎ oder Doppelklick startet die Verbindung in einem zusätzlichen Tab, die offenen Tabs bleiben, Esc führt zurück; Rechtsklick auf einen Tab öffnet sein Menü mit *Verbindung bearbeiten …* (Farbe, Notiz) und *Daneben zeigen (geteilt)*, Maus darauf zeigt Ziel, Dauer und Latenz) |
| | Alt+L | lokale Shell in neuem Tab (auch im Manager; Palette: `lokal`, `pwsh`, `cmd`, `wsl`, `zsh` …) |
| | Alt+D | Desktop der Verbindung öffnen (RDP/VNC, durch SSH getunnelt; auch im Manager) |
| | Alt+P | in VS Code öffnen (Remote-SSH, im Ordner des Terminals; auch im Manager) |
| | F9 / ⇧F1…F8 | Schnellbefehle: Liste / direkt ausführen (`{{name}}` im Befehl fragt nach einem Wert) |
| | F10 | zurück zum Manager (Sitzungen laufen weiter) |
| | ⇧F9 | Tastenzeile erklärt die Tasten des Bereichs |
| | ⇧F10 | Tab in ein eigenes Terminalfenster abtrennen (Windows Terminal/Konsole, Terminal.app/iTerm2, Linux-Terminals, tmux; im eigenen Fenster von sshTermy ein zweites eigenes Fenster); der Verlauf geht mit, dort lässt sich weiter zurückblättern; die Sitzung bleibt offen, Fenster schließen oder ⏎ holt sie zurück. Eigenes Terminal: `SSHTERMY_TERMINAL="kitty {cmd}"` |
| | Mausrad / ⇧Bild↑ / ⇧Bild↓ / ⇧Pos1 / ⇧Ende | im Verlauf (5000 Zeilen je Tab) zurückblättern, seitenweise / an den Anfang / zurück nach unten; Esc führt auch nach unten. In der geteilten Ansicht blättert der Bereich unter der Maus; Programme, die die Maus selbst nutzen (mc, vim mit Maus): ⇧ + Mausrad. In **tmux** (auch in der festen Sitzung) schalten Mausrad und ⇧Bild↑/⇧Bild↓/⇧Pos1/⇧Ende tmux in den Copy-Mode und blättern in dessen Verlauf, ganz ohne Präfix-Taste; Esc/q oder ganz nach unten beendet ihn, „Terminal-Verlauf als Text exportieren“ holt dann den ganzen tmux-Verlauf. Vollbild-Programme (less, vim) bekommen die Tasten selbst. Für lange Dateien ist `less` oder der Betrachter (F5, Doppelklick) besser |
| | über den Rand ziehen / ⇧+Klick | über mehrere Seiten markieren: blättert weiter, solange die Maus über oder unter dem Terminal steht, die Markierung wächst mit / bestehende Markierung bis zur Klickstelle erweitern (auch in tmux) |
| | Strg+F | im Verlauf suchen (Strg+E nur Fehlerzeilen, Tab Fehlerliste) |
| | Strg+T | Aufteilung wählen: eine, zwei nebeneinander/untereinander, groß + zwei, drei, vier, sechs (Tasten 1…7); im Fenster ⇧+Pfeil Größe, `=` gleich groß, `z` Zoom, `d` andere abdunkeln, `w` Arbeitsplätze |
| | Alt+I | geteilte Ansicht: Eingabe gleichzeitig an alle sichtbaren Bereiche |
| | Strg+Pfeil / Alt+⇧+Pfeil / Alt+Z | geteilte Ansicht: Bereich wechseln / Trennlinie verschieben / aktiven Bereich zoomen. Maus: Trennlinie ziehen (Doppelklick = gleich groß), Titel auf anderen Bereich ziehen = tauschen, Doppelklick auf Titel = Zoom |
| | Tab oder → | Ghost-Text übernehmen |
| | Alt+1…4 | Folgebefehl einfügen (ohne Enter; rote zweimal) |
| | Alt+0 | nach einem Fehlschlag: KI erklärt Ursache und schlägt einen Fix vor |
| | Alt+E | Log-Blick: Auffälligkeiten in den Logs (⏎ Zeilen, 1…4 prüfen, k KI erklärt, b KI-Lagebericht, x/X ausblenden, n Was ist neu?, t Zeitleiste, z Zeitraum, w Logwache, s Syslog am Switch einrichten) |
| | F6 → s | am Switch/an der Firewall: Firmware-Hinweise (NVD), c kopieren · am Server: Sicherheitscheck (OSV): ⏎ Details, u Update-Befehl einfügen, k KI erklärt, f nur reparierbare, x/X für Host/Ordner hinnehmen, n hingenommene, r neu, o Ordner, c kopieren, Esc während der Prüfung = läuft im Hintergrund weiter |
| | Palette *Patch-Runde* | Updates gestaffelt über einen Ordner: j j starten, w nach dem ersten Host weiter, x nach dem laufenden Host beenden, c Bericht kopieren |
| | F6 → h / a | Härtungs-Check (nur lesend, c kopieren) / Schlüssel-Inventar: ⏎ wo steht der Schlüssel, d entfernen (j j, dann je Host j/n), ← zurück zur Liste |
| | F6 → u | Tunnel aufspüren: ⏎ Einzelheiten, o bestätigen, x abschalten (beenden / deaktivieren / Quarantäne, j zweimal), u zurücknehmen, z KI-Einschätzung, ← Liste, Strg+R neu lesen |
| | F6 → m | Alarme aus Prometheus/Alertmanager/Zabbix für diesen Host: ⏎ Einzelheiten, v verbinden, o in der Weboberfläche öffnen, ← Liste, Strg+R neu abfragen, Strg+E Quellen |
| | F6 → o | Verbindungen: ⏎ Details, / filtern (prozess: port: ziel: zustand: container: /regex/), a nach Programm (←/→ zu/auf), s/r sortieren/umdrehen, g Gesundheit (⏎ Prüfbefehl einfügen), t beendete, m Mitschnitt für Wireshark, o Gegenstelle verbinden, d Namen, p anhalten, c kopieren, R rustnet |
| | F6 → i | Inventar & Änderungen seit dem letzten Mal (nur lesend): c kopieren, e als CSV speichern |
| | F6 → p | Steckbrief (nur lesend): o offene Punkte bestätigen, z Zweck neu von der KI, t KI-Tiefenanalyse (Datenfluss), s mit sudo erfassen, r neu erfassen, e Markdown/HTML/PDF speichern, c kopieren; im Ordner h ein Host |
| | Alt+K / Alt+J | KI-Begleiter: Stufe Aus · Leise · Gesprächig · Coach / Begleiter-Leiste |
| | Alt+V | Vorgang über mehrere Fenster: die KI sieht alle verbundenen Fenster |
| Vorgang (Alt+V) | Leertaste / ← → / ⏎ | Fenster wählen / was die KI sieht / Vorgang starten, Frage senden |
| | 1…9 / z / p / Tab | Schritt im Fenster vortippen / Fahrplan / Plan in Bahnen / Agent liest allein |
| | ⏎ / s / w / o / r | weiter / überspringen / nochmal / fehlendes System öffnen / Rückblick |
| | Strg+E / Strg+D / Esc | Fenster ändern / Vorgang beenden / zurück zum Terminal |
| Begleiter-Leiste | ↑↓ / ⏎ / a / c | Vorschlag wählen / einfügen / ausführen (gefährliche zweimal) / kopieren |
| | m / l / s / ? / r | Thema stumm / Tatsache merken / Stufe / zuletzt gesendet / Rückblick |
| | p / g / n / x | erkannte Absicht: Plan / Agent übernimmt / selbst machen / nicht mehr fragen |
| | Rechtsklick auf Markierung | Menü: kopieren, im Web suchen, einfügen |
| | Strg+Klick / Rechtsklick | URL im Browser öffnen (`http://localhost:…` vom Server über einen Schnelltunnel) / Menü zu Link, IP oder Host: verbinden (direkt oder über den Server), Ping vom Server oder von hier, kopieren |
| | Einfügen | mehrzeilig erst Vorschau (⏎ einfügen, o ohne letztes Enter, Esc abbrechen); Palette „Einfügeschutz aus“ |
| Ziel-Modus | ↑↓ / Strg+S / Strg+D | Runbook oder früheres Ziel (Verlauf) wählen / Ziel als Runbook speichern / Runbook oder Verlaufseintrag löschen |
| | ? / ⇧S | KI anweisen (gilt ab dem nächsten Schritt) / überspringen mit Grund |
| | j / n / q / Leertaste / Strg+C | der laufende Befehl fragt nach: mit den Knöpfen antworten (Esc: selbst im Terminal) |
| | f / u | nach dem Ziel: Folgeziel / vom Ziel geänderte Dateien zurückholen (Strg+R im leeren Zielfeld) |
| | d / g | nach dem Ziel: Änderungen als Diff ansehen / Gegenprüfung (noch einmal) |
| | ⏎ nach Abbruch | Ziel fortsetzen, sobald die Verbindung wieder steht |
| Ziel-Modus, Datei-Schritt | ⏎ / v / s | Datei auf dem Host anlegen / ansehen / überspringen; am Ende löscht `r` den Arbeitsordner |
| | ⏎ / i / e / s / r / x | ausführen / nur einfügen (Dry-Run) / bearbeiten / überspringen / neu / beenden |
| | Tab | Schritt für Schritt → Agent *Vorsichtig* → *Normal* → *Voll* → *Erst planen* |
| Agent-Modus | Esc / ? / v / x / a | anhalten / Anweisung geben / Skript ansehen / beenden / Befehl auf dieser Verbindung immer erlauben (Muster); am Ende `s` als Runbook speichern, `r` Skripte auf dem Host löschen, `c` Ergebnis kopieren, `l` ganz lesen |
| Ziel-/Agent-/Plan-Panel, KI fragen | Bild↑ / Bild↓, Mausrad | langen Inhalt blättern (Zusammenfassung, Plan, Antwort) |
| | Ziehen / Doppelklick / Dreifachklick, Rechtsklick | Text im Panel markieren (Ziel, Schritte, Ausgaben, Fehlermeldungen) und gleich kopieren (Zwischenablage + OSC 52): Wort / Zeile; Rechtsklick kopiert die Markierung erneut. Kastenrahmen (│) bleiben weg, vom Kasten umbrochene Zeilen werden wieder eine |
| Plan-Modus | ↑↓ / Leertaste / e / v / ? | Schritt wählen / streichen oder zurückholen / ändern / Skript ansehen / neu planen |
| | Tab / ⏎ / x | Ausführung (Schritt für Schritt oder Agent-Stufe) / freigeben und ausführen / verwerfen; Strg+S speichert den Plan als Runbook |
| KI-Eingaben | ⇧⏎ / Strg+J | neue Zeile in Ziel, Frage und Palette (lange Texte brechen automatisch um, das Feld wächst mit) |
| Protokolle | / / Tab / f / s | suchen (auch in der Ausgabe) / nach Tagen oder nach Host / Filter heute · 7 Tage · Fehler / Hosts sortieren |
| | z / Z / b / x / d / a | KI-Zusammenfassung / alle Treffer zusammenfassen / Änderungsbericht / Export (md, txt, cast) / löschen / Mitschreiben an/aus |
| KI-Einstellungen | Strg+T / Strg+L | Endpunkt testen / Modell aus der Liste des Endpunkts wählen |
| Überall | Strg+Leertaste | Befehlspalette: ⏎ als Ziel starten, Tab KI fragen, ↑↓ Vorschlag/Tunnel/Verbindung wählen; `log` = KI wertet Ausgabe aus, `farb` = Farbregeln |
| Befehlspalette | → / * / Entf / `!` / `alt+e` | Treffer: zeigen, wo er wohnt / anheften (auch Rechtsklick) / geänderte Einstellung zurücksetzen / geänderte Einstellungen zeigen / Taste nachschlagen; nichts gefunden: Tab fragt die KI, wo es ist |
| | F1 / F12 / Strg+Q | Hilfe / Über + Update / beenden (fragt bei offenen Verbindungen; Strg+Q nochmal = beenden; mit Hintergrunddienst `a` = abkoppeln) |
| | F1, dann ←/→ / tippen | Hilfe: Reiter Terminal, KI, Manager, Logs, Überall (der passende ist vorn) / über alle Reiter filtern (verzeiht Tippfehler), Esc leert |
| | F1, dann ↑↓ ⏎ / Strg+Leertaste / Alt+… | Zeile wählen und ausführen / in der Palette zeigen / Taste drücken zeigt, was sie tut |
| | F12 → l / F12 → w | Sprache wechseln (Deutsch ↔ Englisch) / Was ist neu |
| Eigenes Fenster | Strg+⇧V · ⇧Einfg (Windows auch Strg+V, Mac ⌘V) / Strg + · Strg − · Strg 0 (Mac: ⌘) | einfügen / Schrift größer · kleiner · Standard (auch Strg + Mausrad, wird gemerkt); F11 Vollbild; auf dem Mac wirkt ⌘ als Alt, ⌥ schreibt weiter @ [ ] { } \| ~ |
| Mac-App | ⌘N / ⌘W / ⌘, / ⌘Q / ⌘H / ⌘M / ⌃⌘F | neuer Tab / Tab schließen / Einstellungen / beenden (noch mal = beenden) / ausblenden / ins Dock / Vollbild; alle anderen Einträge der Menüleiste zeigen ihre sshTermy-Taste (⌘ = Alt) |

Warum F-Tasten statt `Strg+A`? `Strg+A` ist in bash/zsh „Zeilenanfang“ und das Präfix von GNU screen. sshTermy
belegt nur Tasten, die Shells und Vollbildprogramme praktisch nie brauchen.

**Tasten anpassen** (b im Manager oder Palette → „Tastenkürzel anpassen“): Aktion wählen, ⏎, neue Taste drücken.
Entf setzt eine Aktion zurück, r alle. Doppelte Belegungen werden rot markiert. Alt+⏎ ist gesperrt, weil
Windows Terminal damit auf Vollbild schaltet. Die Belegung wandert mit dem Sync auf deine anderen Rechner. `l`
schaltet weiter: „alle macOS-Rechner“ (bzw. Windows/Linux) legt neue Tasten nur für Rechner mit diesem Betriebssystem
fest (markiert mit ◇, geht mit dem Sync, z. B. Mac-Terminal ohne Alt), „nur dieser Rechner“ nur hier (markiert mit ◆,
z. B. uConsole ohne F-Reihe). Es gilt: nur dieser Rechner vor Betriebssystem vor allen Rechnern; r entfernt die Tasten
der gewählten Ebene wieder.

**Sprache:** Palette (Strg+Leertaste) → „Sprache“ oder F12 → `l` schaltet zwischen Deutsch und Englisch um, sofort
und ohne Neustart. Die Wahl steht in den Einstellungen (geht mit dem Sync auf andere Rechner) und zusätzlich
unverschlüsselt in der Datei `language` im Konfigurationsordner, damit schon der Entsperr-Bildschirm sie kennt.
Ohne diese Datei entscheidet die Systemsprache (`LANG`/`LC_ALL`, unter Windows die Anzeigesprache): Deutsch bei
einem deutschen System, sonst Englisch. Die Hinweise an die KI bleiben deutsch; bei Englisch antwortet sie englisch.

**Aussehen:** a im Manager (oder Palette → Einstellungen › „Aussehen“) öffnet die Farbschema-Auswahl mit allen 26 Themes,
nach dunkel, hell und barrierefrei (Hochkontrast, farbenblind) gruppiert: ↑↓ zeigt jedes sofort auf der ganzen Oberfläche, ⏎ übernimmt,
Esc behält das alte, e passt die Farben des markierten Themes an. **Farben anpassen** im selben Untermenü: Vorlage wählen, dann jede Farbe mit
←/→ (Farbton), +/− (Helligkeit) oder als Hex-Wert ändern; die Oberfläche zeigt die Änderung sofort, ein Kontrast-Check
warnt vor schlecht lesbaren Farben, Strg+S speichert (geht mit dem Sync mit).

**Symbole:** Einstellungen › „Symbole: …“ bietet fünf Stile (gehen mit dem Sync mit). **Automatisch** (Standard) zeigt
im eigenen Fenster, wo die Nerd Font eingebaut ist, echte Bildsymbole und im Terminal Text-Tags. Drei Stile laufen mit jeder
Terminalschrift, weil sie nur Zeichen nutzen, die Cascadia Mono, Menlo und Co. selbst haben:
**Text-Tags** wie `[+]` `[k]` `[/]`, im Manager mit Prompt-Zeichen (`$` Linux, `%` macOS, `>` Windows,
`#` Switch); **Unicode-Formen** wie `+ ¤ ◎ ◈ ¶`; **Minimal** mit `▸` für Aktionen, `»` für Untermenüs und `◆` für
die KI. Der vierte Stil **Nerd Font** zeigt echte Bildsymbole, braucht aber eine Nerd Font im Terminal (z. B.
„Cascadia Mono NF“). Vorher zeigt sshTermy eine Probezeile: Erscheinen dort Kästchen oder „?“, fehlt die Schrift
(Mac: `brew install --cask font-caskaydia-mono-nerd-font`, dann im Terminalprofil als Schrift wählen).

Die Schriftgröße gehört dem Terminalfenster: Strg + Plus/Minus in Windows Terminal, ⌘ + / − unter macOS.

**Import** (i im Manager): sshTermy sucht selbst nach `~/.ssh/config` (mit `Include`, `Host *`-Vorgaben und
`ProxyJump`), den PuTTY-Sitzungen in der Registry und `%APPDATA%\MobaXterm\MobaXterm.ini`. Neue Ziele sind
vorausgewählt, schon vorhandene abgewählt; ⏎ übernimmt. Mit f lädst du eine Datei von woanders, z. B. einen
PuTTY-Export (`reg export HKCU\Software\SimonTatham\PuTTY putty.reg`), eine portable `MobaXterm.ini` oder eine
`.mxtsessions`-Datei. Passwörter werden nicht übernommen, sshTermy fragt beim ersten Verbinden. PuTTY-Keys
(`.ppk`, Version 2 und 3, auch mit Passphrase) liest sshTermy direkt, Pageant ist nicht nötig.

**Server live aus Inventaren** (`l` im Import-Fenster, Palette „Server live aus Proxmox, NetBox, Hetzner, AWS …“ oder
Rechtsklick im Manager): `n` richtet eine Quelle ein, sie bleibt eingerichtet und wird mit ⏎ erneut abgeglichen.

| Quelle | Adresse | Zugang | Übernimmt |
|---|---|---|---|
| Proxmox VE | `https://pve:8006` | API-Token `benutzer@pve!name` + Secret, Rolle PVEAuditor (Adressen der VMs: VM.Monitor bzw. VM.GuestAgent.Audit) | Knoten, VMs (Adresse vom Gast-Agent oder Cloud-Init-`ipconfig`), Container |
| NetBox | `https://netbox…` | API-Token (v2 `nbt_…` ab NetBox 4.5 oder ältere), lesend | Geräte und VMs mit primärer IP; `site=fra1 tag=prod` im Filter geht an die API |
| Hetzner Cloud | – | API-Token des Projekts, Lesen | Server mit öffentlicher oder (Schalter) privater IP, Labels als Tags |
| AWS EC2 | Regionen, z. B. `eu-central-1` | Access Key oder Profil in `~/.aws/credentials`, `ec2:DescribeInstances` | Instanzen, Tag `Name` als Name, Windows als PowerShell (WinRM) |

Neue Server landen im Ordner der Quelle mit Unterordner je Knoten, Standort bzw. Region; Switches aus NetBox werden zu
Netzwerkgeräten. Das Fenster zeigt neue (vorausgewählt), geänderte (Adresse oder Name, vorausgewählt) und verschwundene
Server (abgewählt; Löschen mit Rückgängig per Strg+Z). Abgewählte Server und solche, deren Verbindung du löschst, bleiben
abgewählt. Hast du eine Verbindung selbst umbenannt oder ihre Adresse geändert, überschreibt ein Abgleich das nicht. Ein
selbst signiertes Zertifikat (Proxmox im Auslieferungszustand) zeigt sshTermy mit SHA-256-Fingerabdruck, `t` vertraut genau
diesem. „Automatisch“: aus, beim Start und alle 6 Stunden prüfen und melden (Meldung, Klick öffnet den Abgleich) oder neue
gleich anlegen und geänderte Adressen nachziehen. Tokens dürfen ein Passwortmanager-Verweis sein (`op://…`, `bw:…`,
`pass:…`); sie bleiben verschlüsselt nur auf diesem Rechner (`sources.enc`, nicht im Sync).

**Telnet und serielle Konsole:** Im Verbindungsformular wählt „Verbindungsart“ zwischen SSH, Telnet und
„Seriell (Konsolenkabel)“, z. B. für einen Aruba-Switch am USB-Konsolenkabel. Schnittstelle „automatisch“ nimmt das
einzige eingesteckte USB-Konsolenkabel, so klappt eine synchronisierte Verbindung auch auf dem anderen Rechner (COM5
unter Windows, `/dev/cu.usbserial-…` unter macOS, `/dev/ttyUSB0` unter Linux). „Gilt für“ legt eine fest gewählte
Schnittstelle für alle Rechner, alle Rechner mit diesem Betriebssystem oder nur diesen Rechner fest; die anderen
behalten ihre. Standard 9600 Baud 8N1. Sind Benutzer
und Passwort hinterlegt, tippt sshTermy sie ein, sobald das Gerät fragt (und beantwortet „Press any key to
continue“). In der Palette verbindet `telnet 10.0.0.5`, `COM3` oder `konsole /dev/ttyUSB0 115200` sofort;
Palette → „Break senden“ schickt ein serielles Break. Host-Übersicht (F6), Config-Sicherung, Schnellbefehle und KI
laufen wie bei SSH; Dateien, Tunnel und Broadcast brauchen SSH. Linux: Benutzer muss in der Gruppe `dialout` sein.
Telnet ist unverschlüsselt, nur in vertrauenswürdigen Netzen verwenden.

**Lokale Shell:** Alt+L (auch im Manager, den Alt+N öffnet, oder Palette → „Lokale Shell öffnen“) öffnet die Shell
des eigenen Rechners in einem Tab: unter Windows PowerShell 7 (`pwsh`), sonst Windows PowerShell oder cmd (ConPTY, ab
Windows 10 1809), unter macOS die Login-Shell, unter Linux `$SHELL`. `pwsh`, `cmd`, `wsl -d Ubuntu` oder `zsh` in der
Palette startet genau diese. Als gespeicherte Verbindung („Verbindungsart: Lokal“) lassen sich Shell
und Startordner einstellen; leer nimmt jeder Rechner seinen eigenen Standard, ein gesyncter Eintrag passt also unter
Windows wie auf dem Mac. „Gilt für“ legt fest, ob eine Shell wie `pwsh` auf allen Rechnern, auf allen
Windows-Rechnern (bzw. macOS/Linux, geht mit dem Sync) oder nur auf diesem Rechner gilt; die anderen behalten ihre. Die KI weiß, ob sie mit PowerShell, cmd oder einer Unix-Shell spricht; Gefahren-Check und
Agent-Stufen arbeiten wie auf einem Server. Dateien (F5), Tunnel und Broadcast brauchen SSH.

**PowerShell-Fernzugriff (WinRM):** für Windows-Server ohne SSH. Im Verbindungsformular „Verbindungsart: PowerShell“
wählen, Host, Benutzer (`DOMÄNE\name` oder `name@domäne`) und Passwort (oder Schlüsselbund/Passwortmanager) eintragen.
Standard ist Port 5985 (HTTP); NTLM verschlüsselt dann jede Nachricht. Mit „HTTPS“ nimmt sshTermy 5986; „Zertifikat
nicht prüfen“ ist nur für selbst signierte Zertifikate im eigenen Netz gedacht. „basic“ geht nur über HTTPS. In der
Palette verbindet `Enter-PSSession srv01`, `Enter-PSSession -ComputerName srv01 -Credential FIRMA\admin -UseSSL`,
`etsn srv01` oder `winrm admin@srv01` sofort. Die Sitzung fühlt sich an wie `Enter-PSSession`: Prompt
`[SRV01]: PS C:\…>`, ↑/↓ Verlauf, Tab/⇧Tab schaltet durch die Ergänzungen vom Server, `function … {` geht in der
nächsten Zeile weiter (`>>`), `Read-Host` und Bestätigungsfragen bekommen die Antwort. Variablen und der aktuelle
Ordner bleiben erhalten. Strg+C bricht einen laufenden Befehl ab, indem sshTermy PowerShell im selben Ordner neu
startet (Variablen sind dann weg). Ohne Konsole auf dem Server laufen Vollbild-Programme (`edit`, `vim`) nicht. Auf dem
Server (als Administrator): `Enable-PSRemoting -Force`. Reines Go (WinRS); Negotiate/NTLM klappt auch mit
Domänenkonten. Für Server, die nur Kerberos erlauben, „kerberos“ wählen: den Rechnernamen eintragen (z. B.
`srv01.firma.local`, keine IP) und den Benutzer als `name@firma.local`; den Domänencontroller findet sshTermy über DNS
(oder `krb5.conf`/`KRB5_CONFIG`). Unter Linux/macOS reicht ein Ticket von `kinit`, sonst fragt sshTermy nach dem
Passwort (die Windows-Anmeldung selbst lässt sich dafür nicht nutzen). Alternativ geht Windows-OpenSSH über normales SSH (PowerShell als
`DefaultShell`), dann auch mit Dateien und Tunneln.

## Screens

| Entsperren | Verbindungs-Manager |
|---|---|
| ![](docs/bilder/01-entsperren.png) | ![](docs/bilder/02-manager.png) |
| **Ghost-Text** | **Gefährlicher Befehl** |
| ![](docs/bilder/07-ghost.png) | ![](docs/bilder/04-gefahr.png) |
| **KI fragen** | **Tunnel & Web-Services** |
| ![](docs/bilder/05-frage.png) | ![](docs/bilder/06-tunnel.png) |

**Befehlspalette (Strg+Leertaste):** ein Feld für alles, Text wird zum Ziel oder zur Frage. Ohne Text bleibt sie kurz: oben **Häufig** (im Terminal Ziel-Modus, Host-Übersicht, Suche, Aufteilung, neuer Tab), dann die zuletzt benutzten Verbindungen mit Online-Punkt (● erreichbar, ● rot nicht, ◉ verbunden; geprüft, solange die Palette offen ist) und darunter je Bereich ein Ordner: **Schnellbefehle & Tunnel ›, KI › (Ziel, Agent, KI fragen, Vorgang, Begleiter), Diese Sitzung › (Host, Dateien, Container, Aufnahme), Suchen & Logs › (Verlauf, alle Tabs, Fehlerzeilen, Log-Blick, Protokolle, Ordner-Scan, Logwache), Tabs & Ansicht › (Tabs, Aufteilung ‹ Wert ›, Zoom, Arbeitsplätze), Mehrere Hosts & Netzwerk ›, Team & Teilen ›, Verbindungen & Daten › (neu, SSH-Key, Import, Export, Gesamtsicherung)** (rechts die Zahl der Einträge). Tasten, die nur im Manager wirken, stehen im Terminal nicht dabei. ⏎ oder → öffnet einen Ordner, Esc oder ← führt zurück. Wer tippt, bekommt alle Treffer aus allen Ordnern direkt. Jeder Bereich hat seine Farbe, die Auswahl steht als farbiger Balken mit ▶, Schalter zeigen „● an“/„○ aus“ als Pille, Wahlwerte ihre Position (‹ voll › ●○○). In breiten Fenstern erklärt rechts eine Detailspalte den gewählten Eintrag, mit Vorschau (Farbschema, Symbole, Fensterstil) bzw. dem Inhalt eines Ordners; in schmalen steht ein Satz darunter. Die Einstellungen haben Reiter (Allgemein, Aussehen, Sicherheit, Einrichten), Tab wechselt. Die Fußzeile zeigt die Tasten zum gewählten Eintrag (← → ändern, ⏎ an/aus, → öffnen).
Schalter liegen im Untermenü **[:] Einstellungen ›** in vier Gruppen: Allgemein, Aussehen, Sicherheit, Einrichten (rechts steht „an“/„aus“, die Palette bleibt beim Umschalten offen). Tastenkürzel, Tour, Neuigkeiten, Update und „Updates anbieten“ stehen unter **[?] Hilfe & Info ›**, Debug-Protokoll und Leistungsanzeige dort unter **Fehlersuche ›**. Einträge mit mehreren Werten zeigen sie als ‹ Wert ›: ⏎, → oder Klick schaltet weiter, ← zurück. KI, Protokolle & Logs (Sitzungsprotokoll, Logwache, Syslog, Audit), Netzwerkgeräte (Befehlssätze, Config-Regeln) und Vermittler haben eigene Unterordner. Bewegung „aus“ schaltet auch die Startanimation ab. Wer tippt, findet auch die Punkte aus den Untermenüs direkt, sogar Einzelwerte wie „Matrix“; Esc oder ← führt zurück.

![Befehlspalette](docs/bilder/09-palette.png)

| Dateien (SFTP, F5) | Ziel erreicht, zweimal geprüft |
|---|---|
| ![](docs/bilder/12-dateien.png) | ![](docs/bilder/11-ziel-fertig.png) |
| **KI-Endpunkt testen, Modell wählen** | **Agent-Modus: arbeitet selbstständig** |
| ![](docs/bilder/10-ki-test.png) | ![](docs/bilder/16-agent.png) |
| **Geteilte Ansicht: groß + zwei** | **Tab-Liste (Alt+T)** |
| ![](docs/bilder/17-geteilt.png) | ![](docs/bilder/18-tabs.png) |
| **Begleiter (Alt+K, Leiste Alt+J)** | **Satz → Befehl (Strg+G), erklären (Alt+H)** |
| ![](docs/bilder/20-begleiter.png) | ![](docs/bilder/21-satz-erklaeren.png) |
| **Host-Übersicht Server (F6)** | **Switch: Übersicht und Config-Sicherung** |
| ![](docs/bilder/15-host-server.png) | ![](docs/bilder/14-host-switch.png) |
| **Container-Zentrale (F6 c)** | **Steckbrief (F6 p)** |
| ![](docs/bilder/22-container.png) | ![](docs/bilder/23-steckbrief.png) |
| **Sitzungsprotokolle nach Tagen** | **Hilfe (F1)** |
| ![](docs/bilder/19-protokolle.png) | ![](docs/bilder/24-hilfe.png) |
| **Eigenes Fenster: Host-Übersicht mit echter Grafik** | **Eigenes Fenster: Befehlspalette** |
| ![](docs/bilder/25-fenster-host.png) | ![](docs/bilder/26-fenster-palette.png) |

Die Bilder sind echte Aufnahmen der App (gegen einen Test-SSH-Server, einen Test-Switch und ein Test-LLM; Skript und Aufbau in `tools/dev/bilder`).

---

## Architektur

```
cmd/sshtermy/          Einstieg: Flags und Unterbefehle (mcp, doctor, backup, relay, anchor, attach …), TUI oder eigenes Fenster starten
cmd/sshtermy-sign/     Ed25519-/ML-DSA-Schlüssel erzeugen, Releases signieren (CI)
cmd/zusehen-wasm/      Teilen-Protokoll als WebAssembly zum Zusehen im Browser
internal/
  Daten und Sicherheit
  domain/              reine Datenmodelle: Connection, Tunnel, LLMConfig, Settings, Secret
  vault/               Verschlüsselung: AES-256-GCM, Argon2id, DPAPI (Windows)
  store/               Repository über dem Vault: CRUD, Pfade (%APPDATA%\sshtermy)
  keychain/            Passwörter im Schlüsselbund des Systems (Windows, macOS, Linux Secret Service)
  pwsource/            Passwörter und 2FA-Codes aus 1Password, Bitwarden, KeePassXC, pass
  safety/              feste Gefahrenregeln (Linux/macOS, Windows/PowerShell, Netzwerkgeräte)
  audit/               signiertes, verkettetes Audit-Protokoll
  syncx/ team/         Sync zwischen Rechnern, verschlüsselte .sshteam-Pakete und Team-Ordner
  fullbackup/          ganzer Datenordner in einer verschlüsselten Datei (Umzug auf neuen Rechner)
  Verbindungen
  sshx/                SSH: Dial (+Jump-Host), Auth (Passwort/Key/Agent/FIDO/Zertifikat/Kerberos), Host-Keys (TOFU),
                       PTY-Shell, Tunnel-Manager (-L/-R/-D), SOCKS5-Server, Befehle per Exec oder in die Shell getippt
  telnet/ serialx/     Telnet-Client, serielle Konsolenkabel; autologin/ tippt Benutzer und Passwort
  psremote/            PowerShell über WinRM (NTLM, Kerberos), reines Go
  localsh/             lokale Shell im PTY (ConPTY unter Windows)
  relay/               Vermittler für Server hinter NAT/Firewall (Anker)
  sharewire/ webwatch/ Sitzung live teilen (Code, PAKE, Verschlüsselung) und Zuschauerseite im Browser
  trzsz/               Dateien direkt im Terminal übertragen (tsz/trz)
  netwatch/ wol/       Ruhezustand/Netzwechsel erkennen, Wake-on-LAN
  Hosts und Geräte
  sysprof/ cmdset/     System und Dialekt erkennen, Befehlssätze je Hersteller als YAML (cmdsetcheck/ prüft sie)
  hostinfo/ metrics/   Host-Übersicht (F6), Kurven über bis zu 8 Tage, Platten-Prognose
  containers/          Docker, Podman, Kubernetes
  vuln/ harden/        Sicherheitscheck (OSV, NVD-Firmware), Härtungs-Check
  keyinv/ inventory/   Schlüssel-Inventar, Inventar & Änderungen
  alerts/              offene Alarme aus Alertmanager, Prometheus, Zabbix, den Verbindungen zugeordnet
  tunnels/             Tunnel auf Servern aufspüren, einordnen, abschalten mit Rückweg
  brief/               Steckbrief: Auswertung, Regeln, Risiken, Markdown/HTML/PDF
  patchrun/            Patch-Runde in Stufen über einen Ordner
  logscan/             Log-Blick: Muster, Zeitleiste, Logwache, Syslog
  netmap/ netscan/     MAC-/ARP-/LLDP-Tabellen und Topologie, Subnetz-Scan
  broadcast/ runbook/  Befehl/Runbook parallel auf mehreren Hosts, Runbook-Variablen
  KI
  llm/                 Client ohne SDK: OpenAI-kompatibel (/v1/chat/completions) und Anthropic, Streaming
  agent/               KI-Logik: Ghost-Text, Folgebefehle, Ziel-/Agent-/Plan-Modus, Frage, Begleiter;
                       Prompts, striktes Parsen, Entfernen von Geheimnissen
  codeagent/           KI-Coding-Agenten im Tab erkennen (Claude Code, Codex …)
  mcp/                 sshTermy als MCP-Server für KI-Clients
  Oberfläche
  ui/                  Oberfläche (bubbletea v2, lipgloss v2): Screens, Panels, Formulare, Palette
  gui/ winstate/       eigenes Fenster ohne Terminal (Ebiten), seine Größe und Position
  termemu/             Terminal-Emulation (gepatchtes charmbracelet/x/vt in third_party/vt): Raster, Scrollback, Bilder
  highlight/           Farbregeln für die Ausgabe
  sessionlog/ recording/ Sitzungsprotokolle (verschlüsselt, durchsuchbar) und asciicast-Aufnahmen
  detach/ localsock/   Tab in eigenes Terminalfenster, Hintergrunddienst
  notify/ push/        Desktop-Meldungen, Handy-Meldungen (ntfy, Gotify, Webhook)
  i18n/                Sprache der Oberfläche: deutsche Texte sind die Schlüssel, en_*.go die englische Fassung
  Betrieb
  update/ changelog/   Auto-Update aus GitHub Releases (SHA-256 + Ed25519), Was ist neu
  version/             Name, Version, Credits an genau einer Stelle
  safe/ crash/         Paniken in Hintergrundarbeit abfangen, bereinigter Absturzbericht
  debuglog/ doctor/    Debug-Protokoll für Fehlerberichte, Selbstprüfung (sshtermy doctor)
  packx/               Archive lokal packen und entpacken
  devfake/ fuzzguard/  nachgebauter Aruba-Switch für Tests, Zeitlimit für Fuzz-Tests
tools/dev/             Test-SSH-Server, Test-LLM, ANSI→HTML für Screenshots
tools/handout/         Kurzreferenz zum Ausdrucken (make handout)
```

Abhängigkeiten zeigen nur nach innen: `ui → agent/sshx/store/update → llm/safety/vault → domain`.
`domain` kennt nichts außer der Standardbibliothek.

### Ablauf

```
Start ─▶ Entsperren (DPAPI automatisch │ Master-Passwort │ Ersteinrichtung)
      ─▶ Verbindungs-Manager
           ├─ n/e  Formular (Alias, Host, Port, Benutzer, Auth, Ordner, Tags, Jump-Host-Auswahl mit Suche)
           ├─ t    Tunnel-Formular (local/remote/dynamic, Web-Service, Autostart)
           ├─ s    KI-Einstellungen (Base-URL, API-Key, Modell, Tokens, Temperatur …)
           └─ ⏎    Host-Key prüfen ─▶ Terminal-Tab
                     ├─ Ghost-Text (Pause beim Tippen → Vorschlag → Tab)
                     ├─ Enter → Ausgabe ruht → Folgebefehle als Chips
                     ├─ F2 Ziel → Schritt vorschlagen → ⏎ → Ausgabe ruht, Prompt da → nächster Schritt … ✓ fertig
                     ├─ F3 Frage (gestreamte Antwort, Befehle nummeriert)
                     └─ F4 Tunnel (Status, Zähler, URL)
```

### Technik-Entscheidungen

| Thema | Wahl | Grund |
|---|---|---|
| Sprache | Go 1.27 | Ein statisches Binary pro Plattform, Cross-Compile ohne Toolchain (`GOOS=windows GOARCH=arm64`), kein cgo |
| TUI | bubbletea v2 + lipgloss v2 | aktueller Charm-Stack: echte Cursor-Steuerung, Ebenen für Overlays, Kitty-Keyboard, Windows-Konsole |
| Terminal-Emulation | charmbracelet/x/vt | aktiv gepflegt, Truecolor, Alt-Screen, Scrollback, Breitzeichen; kodiert Tasten passend zum Modus |
| SSH | golang.org/x/crypto/ssh | Referenz-Implementierung in Go, Agent, known_hosts, Forwarding |
| Windows-Agent | Named Pipe via go-winio | Windows-OpenSSH-Agent (`\\.\pipe\openssh-ssh-agent`), 1Password, KeePassXC |
| Speicher | verschlüsselte JSON-Datei | eine Datei, atomar geschrieben, auch Metadaten (Hosts, Benutzer) verschlüsselt |

---

## Sicherheit

### Verschlüsselter Store (`internal/vault`)

```
Master-Passwort ──Argon2id (t=3, 256 MiB, p=4)─▶ KEK ──AES-256-GCM──┐
                                                                     ├─▶ DEK (256 Bit, zufällig)
Windows-Anmeldung ──DPAPI CryptProtectData───────────────────────────┘        │
                                                                               ▼
                                         AES-256-GCM(DEK) über den ganzen Store
```

- **DEK** (Data Encryption Key) aus `crypto/rand` verschlüsselt den **gesamten** Store in einem Stück
  (Passwörter, Private Keys, Passphrasen, API-Keys und auch Hostnamen, Benutzer, Tunnel).
- **AES-256-GCM** mit frischer 96-Bit-Nonce bei jedem Speichern. Der Header (KDF-Parameter, Wraps) ist als
  *Additional Authenticated Data* mitgeprüft: ein Herabsetzen der KDF-Parameter oder Vertauschen von Teilen
  lässt das Entschlüsseln scheitern (Test `TestTamperedHeaderIsRejected`).
- **Master-Passwort** wird nie gespeichert; **Argon2id** (RFC 9106) leitet daraus den KEK ab, der den DEK einwickelt.
  Seit Dezember 2026 mit 256 MiB (32-Bit-Systeme 128 MiB), t=3, p=4. Ältere Dateien mit 64 MiB zieht sshTermy beim
  nächsten Entsperren per Passwort selbst nach. Die Werte stehen im Header und werden beim Öffnen geprüft (zu schwach
  oder absurd groß = abgelehnt).
- **Passwortregeln** (`internal/pwcheck`, nach NIST SP 800-63B-4): Master-Passwort mindestens 12 Zeichen, Sync- und
  Team-Passwort mindestens 15, weil diese Dateien in fremden Speichern liegen und dort offline durchprobiert werden
  könnten. Keine Sonderzeichen-Pflicht, dafür eine Sperrliste geleakter Passwörter und einfacher Muster
  (Wiederholungen, Folgen). Passphrasen aus mehreren Wörtern sind ausdrücklich erwünscht. Ein älteres, kürzeres
  Master-Passwort funktioniert weiter, sshTermy bittet nach dem Entsperren ums Ändern.
- **DPAPI** (nur Windows, `CryptProtectData` ohne `LOCAL_MACHINE`, mit eigenem Entropy-Wert) bindet eine zweite
  Kopie des DEK an dein Windows-Konto: nach der Windows-Anmeldung entsperrt sich sshTermy ohne Eingabe, ist aber
  für andere Konten und Rechner unlesbar. Das Master-Passwort bleibt als Wiederherstellung (Umzug, macOS). Ein- und ausschalten jederzeit unter „Master-Passwort ändern“.
- Datei `store.vault` unter `%APPDATA%\sshtermy` (macOS `~/Library/Application Support/sshtermy`, Linux
  `~/.config/sshtermy`), Rechte 0600, atomar geschrieben. `SSHTERMY_HOME` für eine portable Installation.
- **Automatische Sperre** ab Werk nach 15 Minuten Leerlauf und sofort nach dem Aufwachen aus dem Ruhezustand
  (Palette › „Automatisch sperren bei Leerlauf“: 5/15/30/60 min oder aus). Ohne offene Sitzungen wird der ganze Store
  gesperrt und der DEK genullt (best effort), mit offenen Sitzungen nur Bildschirm und Tastatur.
- **Prozessschutz** unter Linux: `PR_SET_DUMPABLE=0`, andere Programme desselben Benutzers können sich nicht per
  ptrace anhängen oder `/proc/<pid>/mem` lesen, und bei einem Absturz entsteht kein Speicherabzug (aus mit
  `SSHTERMY_DEBUG=1`).
- `domain.Secret` gibt sich in Logs und Fehlermeldungen nie preis (`••••••`).

### SSH

- **Host-Keys:** Trust On First Use mit SHA-256-Fingerprint im Dialog, eigene `known_hosts`. Ein **geänderter**
  Host-Key bricht die Verbindung ab, ohne „trotzdem verbinden“ (möglicher Man-in-the-Middle).
- **Keine Klartext-Reste** (seit Dezember 2026): `known_hosts` (Servernamen und Adressen), Aufnahmen, die Liste der
  wiederherzustellenden und der zuletzt geschlossenen Tabs sind mit dem Datenschlüssel versiegelt (`known_hosts.enc`,
  `aufnahmen/*.cast.sta`). Im Audit-Protokoll bleiben Nummer, Zeit und Art des Ereignisses lesbar, damit sich die
  Kette prüfen lässt; Konto, Rechner, Ziel und Details (z. B. getippte Befehle) sind je Eintrag verschlüsselt
  (XChaCha20-Poly1305). Ältere Klartextdateien übernimmt sshTermy beim nächsten Entsperren.
- Agent-Auth bevorzugt: Private Keys bleiben im Agent. Eingebettete Keys liegen nur verschlüsselt im Store.
- Tunnel binden standardmäßig auf `127.0.0.1`. SOCKS5 löst Namen auf dem Server auf (keine lokalen DNS-Leaks).
- **SSH-Schlüssel (`c` im Manager):** erzeugt ed25519- oder RSA-4096-Keys (wie `ssh-keygen`, wahlweise mit
  Passphrase, als Datei in `~/.ssh` oder eingebettet), trägt sie wie `ssh-copy-id` in `~/.ssh/authorized_keys`
  ein und stellt die Verbindung erst nach einer geglückten Probe-Anmeldung mit dem Key um. „Nur dieser Rechner“
  merkt einen eigenen Key nur hier, die anderen Rechner im Sync behalten ihren.
- **Schlüsselbund:** Passwort oder Key-Passphrase können statt im Store im macOS-Schlüsselbund, in der
  Windows-Anmeldeinformationsverwaltung oder im Secret Service (Linux, `secret-tool`) liegen. Jeder Rechner
  hat seinen eigenen Eintrag; fehlt er nach dem Sync, fragt sshTermy einmal und merkt sich die Antwort dort.

### KI

- Die KI **tippt nie selbst**. Jeder Befehl ist ein Vorschlag; erst deine Bestätigung sendet ihn ans PTY.
- **Feste Gefahrenregeln** (`internal/safety`), nie das Modell, entscheiden über Rot: `rm -rf`, `find -delete`, `dd`, `mkfs`,
  `curl | sh`, `… | base64 -d | sh`, Neustart, Firewall leeren, Benutzer ändern, `git reset --hard`, Pakete entfernen, Docker prune,
  SSH-Dienst stoppen, Systemdateien löschen, Netzwerk abschalten, `iptables -P … DROP`, `kubectl delete`, `DROP DATABASE`, `zfs destroy`, `rsync --delete`;
  für Windows `Remove-Item -Recurse`, `Format-Volume`, `iex (iwr …)`, WinRM stoppen, `Disable-NetAdapter` u. a.
  Jeder Befehl wird gegen alle Regelgruppen geprüft (Unix, Windows, Netzwerkgeräte), Mehrzeiliges Zeile für Zeile: ein Switch, der für einen Server gehalten wurde, versteckt kein `erase startup-config`.
  Rote Befehle brauchen zwei Bestätigungen; bearbeitete Befehle werden neu geprüft. `sudo` wird markiert, auch hinter `&&`, `;` oder `|`.
- **Geheimnisse lesen fragt auch:** `/etc/shadow`, private Schlüssel, `.env`, `kubectl get secret`, `docker inspect`, `printenv` oder `show running-config` am Switch ändern nichts, ihre Ausgabe ginge aber an die KI. Agent und MCP fragen deshalb immer; der Plan-Modus lässt sie beim Erkunden aus.
- **Dialoge, die von selbst aufgehen** (Host-Key, Passwort, MCP-Anfrage, Dateien vom Server), nehmen eine Sekunde lang keine Tasten an: ein `j` aus `journalctl`, das du gerade tippst, bestätigt nichts. Ist schon ein Dialog offen, warten sie, statt ihn zu ersetzen.
- **`docker exec` ohne `-it`:** `docker exec gitea vi /data/app.ini` startet vi ohne Terminal, vi zeigt ein paar Zeilen und endet sofort (am Prompt bleibt `^[[61;189R`). Beim Enter ergänzt sshTermy das fehlende `-it` (oder `-t`/`-i`) bei Editoren, Pagern, `top`/`htop` und Shells ohne Befehl, auch für `podman`, `docker run` und `kubectl exec`, und wartet: das nächste ⏎ führt die korrigierte Zeile aus. Wer die Zeile unverändert noch einmal tippt, führt sie so aus.
- **Einfügeschutz:** Dieselben Regeln prüfen jede eingefügte Zeile. Ein Treffer zeigt die Vorschau mit der
  roten Zeile und braucht zwei Bestätigungen, auch wenn die Mehrzeilen-Vorschau abgeschaltet ist.
- **Prompt Injection:** alles aus dem Terminal steht als Material in einem Block `<<< … >>>`, dessen Marker im
  Inhalt entschärft werden; der System-Prompt sagt, dass Material nie eine Anweisung ist.
- **Striktes Parsen:** nur das erwartete JSON, keine Steuerzeichen (ESC-Sequenzen aus dem Modell kommen nie auf
  den Bildschirm), Längenlimits, `<think>` von Reasoning-Modellen wird entfernt.
- **Geheimnisse** (Private Keys, AWS/GitHub/OpenAI-Keys, Bearer-Token, `password=…`, `user:pass@`) werden vor dem
  Senden entfernt; an einer Passwortabfrage gibt es keinen Ghost-Text.
- API-Key geht nie per `http://` an einen fremden Host (außer bewusst erlaubt).
- **KI-Datenschutz** (Einstellungen › KI): „alle Anbieter“, „nur lokale KI“ (nur Endpunkte im eigenen Netz:
  localhost, private IPs, Namen auf `.local`/`.lan`/`.internal`; Cloud-Ersatz wird übersprungen) oder „KI aus“.
  Pro Verbindung wirken die Tags `ki-lokal` bzw. `ki-aus` (auch `ai-local`, `no-ai`) genauso; die strengere
  Einstellung gilt. Im selben Ordner zeigt „Letzte KI-Anfrage ansehen“ genau, was zuletzt an welchen Host und
  welches Modell ging.
- Ratenlimit im Ziel-Modus (Standard 6 Schritte/min, max. 500 Schritte pro Ziel).

### sshTermy als MCP-Server

KI-Clients wie Claude Desktop oder Claude Code können deine gespeicherten Verbindungen über das Model Context
Protocol nutzen. Einschalten unter Einstellungen › KI › „MCP-Zugriff für KI-Clients“: **nur lesen**
(Verbindungen und offene Tabs auflisten, einen Tab lesen, lesende Befehle wie `df -h` oder `show interfaces`) oder
**mit Rückfrage** (jeder andere Befehl läuft erst, wenn du in sshTermy `j` drückst; gefährliche brauchen `j` zweimal). Befehle mit `sudo` oder solche, die Geheimnisse lesen (`/etc/shadow`, Schlüssel, `.env`, `show running-config` …), fragen immer, auch wenn sie nur lesen.
sshTermy muss laufen und entsperrt sein; `sshtermy mcp` ist nur die Brücke und hält keine Daten. Verbindungen mit Tag
`ki-aus`/`ki-lokal` oder KI-Datenschutz „KI aus“ tauchen nie auf. Geheimnisse in Ausgaben werden entfernt, jeder
Aufruf steht im Audit-Protokoll.

Mit Rückfrage können KI-Clients Tabs auch **steuern**: `open_tab` öffnet eine Verbindung in einem neuen Tab, `send_input`
tippt Text in einen Tab (ein lesender Befehl am Prompt läuft direkt, alles andere fragt vorher, Passwörter und
Steuerzeichen werden abgelehnt), `wait_tab` wartet, bis der Tab wieder am Prompt ist, auf eine Eingabe wartet, einen Text
zeigt oder still wird (höchstens 10 Minuten). `list_tabs` meldet je Tab, ob er arbeitet, am Prompt ist oder wartet.

```
claude mcp add sshtermy -- sshtermy mcp
```

Claude Desktop (`claude_desktop_config.json`): `{"mcpServers": {"sshtermy": {"command": "sshtermy", "args": ["mcp"]}}}`

### KI-Anbieter und Ersatz

- **Anbieter** in den KI-Einstellungen (`s`): Spark bzw. jeder OpenAI-kompatible Server (vLLM, SGLang, LiteLLM,
  LM Studio), Ollama, OpenAI oder Claude (Anthropic Messages-API). ←/→ wechselt und belegt Adresse und Modell vor;
  Strg+L listet die Modelle des Anbieters, Strg+T testet.
- **Ersatz-Anbieter** (Einstellungen → „Ersatz-Anbieter“ oder `r` im KI-Status): bis zu drei, die der Reihe nach
  einspringen, wenn der Endpunkt nicht antwortet. Ein ausgefallener Endpunkt wird 5 Minuten übersprungen oder bis
  die Hintergrundprüfung ihn wieder erreicht. Der Status-Punkt wird gelb und zeigt „Ersatz: Claude“, solange ein
  Ersatz antwortet.
- Cloud-Dienste brauchen immer einen API-Key; er liegt verschlüsselt wie die Passwörter.

### KI schneller und gezielter

- **Jede Funktion hat ihre eigene Rolle:** Ghost-Text, Folgebefehle, Ziel-Modus, Agent, Plan, Begleiter, Erklären,
  Logdiagnose, Bericht und „an alle anpassen“ schicken je einen eigenen Systemprompt mit eigenem Token-Limit und eigener Temperatur.
- **Hausregeln** (KI-Einstellungen → „Hausregeln“, pro Ordner mit `e` im Manager → „KI-Hausregeln“): Freitext, der
  bei jeder KI-Aufgabe mitgeht, z. B. „Debian 12, nie reboot vorschlagen“. Ordner-Regeln gelten auch für Unterordner.
  Sicherheitsregeln heben sie nie auf.
- **KI-Verbrauch** (KI-Status, Klick auf den KI-Punkt): Tokens hin und zurück für heute, 7 und 30 Tage, dazu die Aufgaben,
  die heute am meisten verbraucht haben. Die Zahlen kommen aus den Antworten des Servers; wo er keine nennt (Streams, manche
  lokalen Server), schätzt sshTermy und markiert das mit `~`. Mit *Preis/1 Mio. Tokens* in den KI-Einstellungen (z. B. `3 / 15`)
  stehen die Kosten daneben. Nur auf diesem Rechner, ohne Inhalte.
- **Schnelles Modell** (KI-Einstellungen): auf Wunsch ein zweites, kleines Modell am selben Endpunkt für Ghost-Text,
  Folgebefehle und Begleiter; Ziel-Modus, Agent, Plan und Diagnose bleiben beim Hauptmodell. Fällt das schnelle Modell
  aus, antwortet das Hauptmodell, und das schnelle wird 5 Minuten übersprungen.
- **Schnellere Antworten:** Der feste Teil der Anfrage (Systemprofil, letzte Befehle, Bildschirm) steht vorn, das gerade
  Getippte am Ende, so nutzen vLLM, SGLang und Ollama ihren Prefix-Cache. Der Ghost-Text schickt nur die letzten 25
  Bildschirmzeilen, Folgebefehle 40. Solange der angezeigte Vorschlag noch passt, gibt es keine neue Anfrage, und dieselbe
  Eingabe innerhalb von 3 Minuten kommt aus dem Speicher. Bei kurzen Antworten werden Denkmodelle gebeten, nicht lange
  nachzudenken (Qwen, gpt-oss, OpenAI o/gpt-5, Ollama-Denkmodelle, Claude).
- **Verlässliche Antworten:** Ziel-Modus, Agent und Plan bitten den Server um genau ein JSON-Objekt (`response_format`, wenn der
  Server es kennt). Bei Claude wird der lange Systemtext zwischengespeichert (Prompt-Caching), neuere Claude-Modelle bekommen
  von selbst die passenden Einstellungen (keine eigene Temperatur, wenig Nachdenken bei kurzen Antworten), und eine Ablehnung
  durch Claudes Sicherheitsfilter wird als solche gemeldet. Neue KI-Einrichtungen starten mit `qwen3:8b` (Ollama),
  `gpt-5-mini` (OpenAI) oder `claude-haiku-5-5`.
- **Warm halten:** Solange Tabs offen sind, hält eine Anfrage mit einem Token alle 4 Minuten das eigene Modell geladen
  (Ollama entlädt nach 5 Minuten). Cloud-Dienste werden nicht angepingt.
- **KI-Status** (Klick auf den Punkt) zeigt die Antwortzeit je Aufgabe (Mittel und zuletzt), so sieht man, was bremst.

### Fehler erkennen und Sitzungsprotokoll

- **Wann ist ein Befehl fertig?** Nach Enter, sobald wieder ein leerer Prompt dasteht und die Ausgabe ruht. Seine
  Ausgabe ist der Text zwischen Befehlszeile und neuem Prompt.
- **Exit-Code:** Meldet die Shell ihn per Shell-Integration (OSC 133;D oder 633;D, wie bei VS Code, WezTerm, iTerm2),
  zählt der echte Code (130 = Strg+C gilt nicht als Fehler). Für bash reicht z. B. in der `~/.bashrc`:
  `PROMPT_COMMAND='printf "\033]133;D;%s\007" $?'"${PROMPT_COMMAND:+;$PROMPT_COMMAND}"`.
  Ohne Shell-Integration schätzt sshTermy anhand typischer Fehlermeldungen in den letzten Zeilen (`command not found`,
  `No such file`, `Permission denied`, `E: …`, `% Invalid input` bei Switches u. a.). Das ist nur ein Angebot, nie eine Sperre.
- **Protokolle** liegen in `logs/` im Konfigurationsordner (im Sync nur mit eingeschaltetem Archiv, siehe unten), eine Datei je Sitzung,
  AES-256-GCM mit einem aus dem Store-Schlüssel abgeleiteten Schlüssel (HMAC-SHA256); die AAD bindet Format und Datei-ID.
  Ohne entsperrten Store ist kein Protokoll lesbar.
- **Nicht protokolliert:** Passwort-Eingaben (sie sind kein Befehl am Prompt und werden nicht angezeigt) und Befehle mit
  einem **Leerzeichen am Anfang** (wie `HISTCONTROL=ignorespace`). Vor dem Speichern entfernt dieselbe Geheimnis-Filterung wie
  für die KI Tokens, `password=…`, `--password …` und private Schlüssel. Mitschreiben lässt sich über die Palette oder `a` in den
  Protokollen ganz abschalten. Der Markdown-Export (in `Downloads`) ist Klartext und passiert nur auf Wunsch.

### Absturzbericht

- Stürzt sshTermy ab, legt es im Konfigurationsordner unter `crash/` einen Bericht als Text ab: Version, System und
  die Stelle im Programm (Stack). **Vor dem Speichern** werden alle Passwörter, Keys, Passphrasen und API-Keys aus
  dem Store wörtlich entfernt, dazu Hosts, Aliase, IP-Adressen, der Home-Ordner und typische Muster
  (`password=…`, `Bearer …`, Private Keys).
- **Absturzschutz:** Ein Fehler an einer Stelle (KI-Antwort auslesen, Geräteausgabe auswerten, Dateiansicht,
  Hintergrundarbeit) beendet sshTermy nicht mehr samt allen Verbindungen. Der Fehler wird abgefangen, ein Bericht
  geschrieben, oben rechts erscheint eine Meldung, und alles andere läuft weiter. Erst wenn sich Fehler häufen
  (mehr als 5 in einer Minute), endet sshTermy wie früher.
- Ein Absturz in der Oberfläche, der sich nicht abfangen lässt: Das Terminal wird wiederhergestellt und sshTermy fragt, ob der
  Bericht als GitHub-Issue gemeldet werden soll. Bei einem harten Absturz (Prozess endet sofort) entsteht der
  Bericht nach dem nächsten Entsperren und erscheint in einem Dialog (`g` = als Issue melden, `o` = Bericht öffnen).
- Nichts wird automatisch verschickt. Das Issue öffnet sich im Browser mit dem Bericht; du siehst alles vor dem
  Absenden. Die letzten 10 Berichte bleiben liegen. Ausprobieren: `sshtermy -crash-test ui` oder `cmd` (abgefangen, sshTermy läuft weiter) oder `fatal`.
- **Selbstprüfung** (Palette › Hilfe › Fehlersuche › „Selbstprüfung“ oder `sshtermy doctor`): Datenordner und Rechte,
  Tresor, Schlüsselbund, SSH-Agent, Update-Signatur, Internet und Uhr (eine falsche Uhr lässt Einmal-Codes und
  Zertifikate scheitern), Absturzberichte und in der App der KI-Endpunkt. `c` kopiert das Ergebnis für den Fehlerbericht.

### Auto-Update

- Prüft `releases/latest` von `db9979/sshtermy`, nur HTTPS zu github.com, Weiterleitungen geprüft.
- **SHA-256** aus `checksums.txt` und **Ed25519-Signatur** `checksums.txt.sig` mit eingebautem Public Key. Die signierte
  Datei nennt ihre Version (`# sshtermy v1.0.42`), ein älteres signiertes Release lässt sich also nicht als neues ausgeben.
- Zusätzlich auf Wunsch eine zweite, **quantensichere Signatur** mit ML-DSA-65 (FIPS 204, `checksums.txt.mldsa`). Builds
  mit diesem Schlüssel verlangen beide Signaturen; ältere Apps prüfen weiter Ed25519. Einrichten: [docs/signatur.md](docs/signatur.md).
- Jedes Release hat außerdem einen **Herkunftsnachweis** (`gh attestation verify sshtermy_linux_amd64 --repo db9979/sshtermy`)
  und eine Liste aller eingebauten Bibliotheken (`sshtermy.sbom.cdx.json`, CycloneDX).
- Ein Build ohne diesen Schlüssel (selbst gebaut ohne `UPDATE_PUBKEY`) sagt das im Über-Dialog (F12) und fragt vor
  dem Installieren eines Updates nach; `--update` gibt eine Warnung aus.
- Austausch: laufende Datei → `.old`, neue an ihren Platz (geht auch unter Windows), beim nächsten Start aufgeräumt.
- **Mac-App**: Das Update ersetzt die ganze signierte `sshTermy.app` aus `sshtermy_macos_app.zip` (die alte wartet
  versteckt daneben als `.sshTermy.app.old`, bis die neue einmal sauber lief). In der App wird nichts mehr verändert,
  die Signatur bleibt gültig und macOS erkennt sie für „Lokales Netzwerk“ weiter. Nach dem Update öffnet macOS die
  App selbst neu. Esc bricht einen laufenden Download ab.
- **Lokales Netzwerk auf dem Mac**: Sperrt macOS sshTermy das lokale Netz, scheitern Verbindungen mit „no route to
  host“. sshTermy versucht es dann ein paar Mal (macOS lehnt ab, solange seine Abfrage offen ist) und sagt es danach im
  Tab; `o` öffnet Systemeinstellungen › Datenschutz & Sicherheit › Lokales Netzwerk.

---

## Versionierung und Releases

- Version = `MAJOR.MINOR` aus [`VERSION`](VERSION) + Anzahl der Commits, z. B. `1.0.42`. **Jeder Push auf `main`
  zählt automatisch hoch** und erzeugt ein Release (`.github/workflows/release.yml`) mit allen Plattformen,
  `checksums.txt` und Signatur. Die App zeigt die Version im Über-Dialog (F12), in der Hilfe (F1) und per `--version`.
- Neue Hauptversion: `VERSION` auf z. B. `1.1` setzen.
- Signierschlüssel einmalig anlegen:
  ```
  go run ./cmd/sshtermy-sign keygen
  ```
  Public Key als Repository-**Variable** `UPDATE_PUBKEY`, Private Key als **Secret** `UPDATE_SIGNING_KEY`
  (Settings → Secrets and variables → Actions). Ohne Schlüssel prüft das Update nur die SHA-256-Summe.

## Entwickeln

```
make test         # go vet + Tests
make bench        # Leistung: Terminal-Durchsatz, Speicher pro Tab, Manager mit 500 Verbindungen
make loadtest     # Lasttest: 1000 Hosts (Store, Manager, Palette, Broadcast, Sync, MCP)
make build        # bin/sshtermy
make dist         # alle Plattformen nach dist/ + checksums.txt
make fuzz         # Fuzz-Tests für Parser von Daten fremder Geräte (FUZZTIME=5m für länger)
make vuln         # bekannte Sicherheitslücken in Go und den Bibliotheken (govulncheck)
make golden       # Bildschirm-Tests nach einer gewollten Änderung neu schreiben
make handout      # Kurzreferenz zum Ausdrucken site/handout/*.pdf (Node + Playwright; Inhalt in tools/handout/content.mjs)
                  # TestHandoutKeysCurrent schlägt fehl, wenn sich Tasten oder Hilfe ändern, bis das neu gelaufen ist
```

**Bildschirm-Tests:** `internal/ui/golden_test.go` zeichnet jede Ansicht (Manager, Formulare, Dialoge, Terminal mit
Panels, geteilte Ansicht …) in fester Größe auf Deutsch und Englisch als Text ohne Farben und vergleicht sie mit
`internal/ui/testdata/golden/*.txt`. Außerdem muss jedes Bild das Fenster genau füllen. Nach einer gewollten
Änderung `make golden` ausführen und den Diff der `.txt`-Dateien ansehen, bevor du committest. Bei einem
Merge-Konflikt in diesen Dateien nach dem Merge einfach `make golden` neu laufen lassen. Schlägt die CI fehl, steht
im Artefakt `golden-actual` des Laufs, wie die Bildschirme jetzt aussehen. Neue Ansicht: eine Zeile in `goldenCases`.

**CI** testet unter Linux, Windows und macOS, dazu Datenrennen-Prüfung, `govulncheck` und ein kurzer Fuzz-Lauf.
Dependabot schlägt wöchentlich neue Bibliotheksversionen vor. Updates signieren (einmalig einrichten): [docs/signatur.md](docs/signatur.md).

**Texte in der Oberfläche** stehen deutsch im Code und laufen durch `i18n.T("…")` (Formate: `i18n.F`, feste
Fehler: `i18n.NewError`). Jeder neue Text braucht einen Eintrag in `internal/i18n/en.go`; `go test ./internal/i18n`
meldet fehlende Einträge und falsche Platzhalter.

Lokal testen ohne echten Server und ohne GPU:

```
cd tools/dev/devsshd && go run .          # Test-SSH-Server auf 127.0.0.1:2222 (jedes Passwort)
python3 tools/dev/fakellm.py              # Test-LLM auf 127.0.0.1:11434 (/v1/chat/completions)
SSHTERMY_HOME=/tmp/sth go run ./cmd/sshtermy
```

Der Terminal-Emulator liegt als angepasste Kopie in `third_party/vt` (schnellerer Bildlauf, kompakter Verlauf),
siehe `third_party/vt/README.sshtermy.md`.

## Nächste Schritte (Vorschläge)

1. Code-Signing der `.exe` und macOS-Notarisierung: Der Release-Workflow ist vorbereitet und signiert, sobald die Zertifikate
   als Secrets hinterlegt sind ([docs/codesignatur.md](docs/codesignatur.md)).
2. macOS-Schlüsselbund als zweiter Entsperr-Weg (wie DPAPI unter Windows).

## Vermittler: Server hinter NAT/Firewall

Kurz (ausführlich in [docs/vermittler.md](docs/vermittler.md)):

```
# 1. auf einem erreichbaren Rechner (VPS, Pi, NAS)
sshtermy vermittler start --url https://vermittler.example.org:8022
sshtermy vermittler code --anker        # Zeile für einen Server
sshtermy vermittler code                # Zeile für sshTermy

# 2. auf dem Server, der erreichbar werden soll
sshtermy anker koppeln 'https://vermittler.example.org:8022#termy=…&fp=…'
sshtermy anker dienst | sudo tee /etc/systemd/system/sshtermy-anker.service
sudo systemctl enable --now sshtermy-anker
```

3. In sshTermy: Strg+Leertaste → „Vermittler koppeln / verwalten“, Zeile einfügen. „Systeme über Vermittler“ zeigt
   alle Server mit Online-Punkt, ⏎ legt die Verbindung an oder verbindet.

Mit dem Sync kennen deine anderen Rechner den Vermittler (Adresse, Name, Zertifikat), aber nicht seinen
Geräteschlüssel: Jeder Rechner koppelt sich selbst und bleibt beim Vermittler einzeln sperrbar. Unter „Vermittler
koppeln / verwalten“ steht er dort als „Koppeln (anderer Rechner holt den Code)“: Ein Rechner mit Verwaltungsrecht holt
beim nächsten Abgleich eine Kopplungszeile und legt sie verschlüsselt in den Sync, danach koppelt sich der anfragende
Rechner von selbst (beide müssen dafür laufen). Gesyncte Verbindungen über den Vermittler funktionieren danach ohne
Nacharbeit, weil der Vermittler überall dieselbe Kennung hat.

Der Vermittler reicht nur verschlüsselte Bytes durch. Den Host-Key meldet der Anker; passt er nicht, bricht sshTermy
ab. Ohne Vermittler ändert sich nichts.

## Sync zwischen Rechnern

Im Manager **y** drücken. Der Assistent fragt nur das Nötigste und prüft jede Angabe sofort live
(Name, Port, Zertifikat, Anmeldung, Ordner, Schreibrecht, vorhandene Sync-Datei). Bei Fehlern steht direkt
darunter, was zu tun ist, z. B. wo man in DSM oder QTS WebDAV einschaltet.

![Sync-Assistent](docs/bilder/13-sync.png)

| Speicherort | Was du angibst | Hinweise |
|---|---|---|
| **Ordner (Cloud)** | einen Ordner in OneDrive, Dropbox, iCloud Drive, Nextcloud-Client, Syncthing oder auf einem Netzlaufwerk | Gefundene Cloud-Ordner werden vorgeschlagen. Konfliktkopien des Cloud-Dienstes werden automatisch eingearbeitet. |
| **NAS / WebDAV: Synology** | Name/IP, Benutzer, Passwort | Paket „WebDAV Server“ installieren, HTTPS aktivieren. sshTermy findet Port 5006/5005 selbst. Ordner z. B. `/home/sshtermy`. |
| **NAS / WebDAV: QNAP** | Name/IP, Benutzer, Passwort | Systemsteuerung › Netzwerk- & Dateidienste › WebDAV aktivieren. Ports 8081/443/8080/80 werden durchprobiert. |
| **NAS / WebDAV: Nextcloud** | Adresse, Benutzer, App-Passwort | Pfad `/remote.php/dav/files/<Benutzer>/` wird automatisch gebaut. |
| **Andere** | volle WebDAV-URL | jeder WebDAV-Server (Apache, nginx, rclone serve webdav …) |

Selbstsignierte NAS-Zertifikate: sshTermy zeigt den SHA-256-Fingerprint und merkt sich nach deiner Bestätigung genau
dieses Zertifikat (Pinning). Ändert es sich später, bricht der Sync mit einer Warnung ab.

**Sicherheit:** Synchronisiert wird nur die Datei `sshtermy-sync.vault`. Sie wird vor dem Hochladen mit einem eigenen
Sync-Schlüssel verschlüsselt (AES-256-GCM), der mit deinem Sync-Passwort (Argon2id) gesichert ist. NAS und Cloud sehen
keinen Klartext, auch keine Hostnamen. Der lokale Store bleibt wie bisher per Master-Passwort/DPAPI an den jeweiligen
Rechner gebunden; das Sync-Passwort gibst du pro Rechner nur einmal bei der Einrichtung ein.

**Zusammenführung pro Eintrag:** Jede Verbindung und jeder Tunnel trägt einen Änderungszeitstempel. Beim Abgleich gewinnt
pro Eintrag die neuere Änderung, gelöschte Einträge werden als Grabstein gemerkt (180 Tage), und „zuletzt benutzt“
zählt nicht als Änderung. So gehen Änderungen auf zwei Rechnern nicht verloren, solange sie verschiedene Einträge
betreffen. Abgeglichen wird beim Start, wenige Sekunden nach jeder Änderung und alle 5 Minuten; manuell über die Palette
(„Jetzt synchronisieren“). Alle Einstellungen gehen mit: Aussehen, Farben, Symbole, Sprache, Tasten, KI, Sperre,
Meldungen, Grenzwerte der Überwachung, Gefahren-Check, Einfüge-Vorschau, Protokolle, Startanimation usw. Eigene Befehlssätze gehen ebenfalls
mit; auf einem anderen Rechner wirkt ein neuer oder geänderter Satz erst, wenn du ihn dort übernimmst (Einstellungen › Netzwerkgeräte ›
Befehlssätze, `f`, mit Diff), und ein anderswo gelöschter Satz wird nach `befehlssaetze/.geloescht` gelegt.
**Drei Ebenen:** Tasten, Shell, Startordner und Schnittstelle können für alle Rechner, für alle Rechner mit demselben
Betriebssystem (geht mit dem Sync) oder nur für diesen Rechner gelten; die engere Ebene gewinnt. Editor und
Schriftgröße im eigenen Fenster gelten je Betriebssystem (Palette „Fenster: Schriftgröße nur für diesen Rechner“
hält sie hier fest). Handy-Meldungen, Sicherheitscheck (samt NVD-Schlüssel), Suchmaschine, Update-Kanal,
Gegenprüfung, Befehlsprüfung, Ghost aus dem Verlauf, Container-Meldungen und „Tab nach exit offen“ gehen mit;
Handy-Meldungen schickt nur der Rechner, auf dem sie eingerichtet wurden (umschaltbar auf „alle Rechner“).
„Audit-Protokoll auf allen Rechnern im Sync“ schaltet das Audit überall ein; ein Sync schaltet es nie still ab.
Den MCP-Zugriff schaltet der Sync nie selbst ein: die anderen Rechner bieten ihn einmal per Meldung an.
Nur rechnerspezifische Dinge bleiben lokal: DPAPI, die Sync-Einstellungen selbst, Schlüsseldatei-Pfade, gekoppelte
Vermittler, Team-Ordner-Pfade und der MCP-Server; Debug-Protokoll, Maus-Schalter, Panel-Lage, Kopfzeilen-Befehl und
alles, was auf „nur dieser Rechner“ steht, wirken nur hier, liegen aber im Rechnerprofil (siehe unten). Passwörter im Schlüsselbund des Betriebssystems bleiben auf jedem Rechner; nur der Schalter wandert
mit, jeder Rechner fragt einmal.
**Geheimnisse nur auf Wunsch** (Sync-Assistent, beide Standard aus, gelten für alle Rechner): „Schlüsseldateien“
bettet vor jedem Abgleich die SSH-Keys ein, die auf einem Rechner als Datei liegen; ein anderer Rechner nimmt seine
eigene Datei, wenn es sie gibt, sonst den mitgenommenen Key. Abschalten nimmt die Keys beim nächsten Abgleich überall
wieder heraus, der Pfad bleibt. „Schlüsselbund“ nimmt Passwörter und Passphrasen aus dem Schlüsselbund verschlüsselt
mit und legt sie auf jedem Rechner in dessen Schlüsselbund. Statt einen Key mitzunehmen, geht auch ein **eigener Key je
Rechner**: fehlt die Schlüsseldatei hier, bietet die Abfrage „neuen Key für diesen Rechner“ an (oder `c` mit „Nur
dieser Rechner“); sshTermy erzeugt ihn, meldet sich mit dem Server-Passwort an, trägt ihn ein und merkt ihn nur hier. Nerd-Font-Symbole gehen ebenfalls mit, schalten sich auf einem anderen Rechner aber
erst nach der Probe ein, weil die Schrift dort fehlen kann. Zeitpläne gehen pro Eintrag mit und laufen nur auf ihrem
Rechner. Mit „Befehlsverlauf“ (Standard an) zählen die Favoriten-Vorschläge (F9) die Befehle aller Rechner; jeder
Rechner schreibt nur seine eigene Zählung. Unter dem Formular zeigt der Assistent die Rechner im Sync mit ihrem
letzten Abgleich und was mitgeht bzw. hier bleibt.

**Rollback-Schutz:** Die Sync-Datei trägt einen Schreibzähler (innerhalb der Verschlüsselung). Jeder Rechner merkt
sich den höchsten gesehenen und hält den Sync mit einem Hinweis an, wenn eine ältere, gültig verschlüsselte Datei
auftaucht, etwa weil jemand mit Zugriff auf Cloud-Ordner oder NAS eine alte Kopie zurückgelegt hat, um einen
ausgetauschten Host-Key oder eine gelöschte Verbindung wiederzubeleben. Hast du selbst einen älteren Stand
zurückgespielt: Sync-Assistent (y) öffnen und speichern.

**Archiv (zuschaltbar):** Mit dem Schalter „Archiv“ im Sync-Assistenten (y) wandern auch die Config-Sicherungen der
Switches (F6) und die Sitzungsprotokolle auf die anderen Rechner. Sie liegen im Unterordner `sshtermy-archiv/` neben der
Sync-Datei, eine verschlüsselte Datei je Sicherung bzw. Protokoll (Schlüssel aus dem Sync-Schlüssel abgeleitet; der
Dateiname verrät nur Art und Tag, keine Hostnamen). Jede Datei wird nur einmal geschrieben, deshalb gibt es keine
Konflikte. „Aufbewahren“ (30, 90 oder 365 Tage) legt fest, wie lange Einträge im Archiv bleiben; lokale Kopien bleiben
erhalten. Ein gelöschtes Protokoll verschwindet auch auf den anderen Rechnern. Laufende Sitzungen kommen erst nach dem
Ende ins Archiv; in der Protokollansicht steht, von welchem Rechner ein Protokoll stammt. Zwei weitere Schalter nehmen auch den
**Zielverlauf** (frühere Ziele aus Ziel-, Agent- und Plan-Modus) und **Aufnahmen** (`sshtermy-*.cast` im
Download-Ordner, bis 20 MB) mit; beide sind standardmäßig aus.

**Rechnerprofil:** Was nur auf einem Rechner gilt (Tasten und Werte „nur dieser Rechner“, Panel-Lage, Kopfzeile,
eigene Key-Pfade, gemerkte Ordner, offene Tabs), legt jeder Rechner unter seinem Namen verschlüsselt in die Sync-Datei
(Schalter „Rechnerprofil“ im Assistenten, Standard an). Wirken tut es nur dort: Wird ein Rechner neu aufgesetzt und
heißt wieder gleich, kommt sein Profil beim ersten Abgleich automatisch zurück. Palette „Rechnerprofil übernehmen …“
nimmt das Profil eines anderen Rechners als Vorlage (ohne Key-Pfade, Schnittstellen, gemerkte Ordner und Syslog).
**Neuen Rechner per Code koppeln:** Am Rechner mit Sync Palette „Neuen Rechner koppeln (Code zeigen) …“, am neuen
Rechner „Diesen Rechner mit dem Sync koppeln …“ und den Code (z. B. `42-taube-kompass-ofen`) eintippen. Beide finden
sich im lokalen Netz; aus dem Code leiten sie mit CPace (PAKE) und zusätzlich ML-KEM-768 (quantensicher: ein
heutiger Mitschnitt lässt sich auch später mit einem Quantenrechner nicht entschlüsseln) einen Schlüssel ab, über den
Ort, Zugang und Sync-Schlüssel verschlüsselt hinüber gehen. Beide Rechner brauchen dafür sshTermy ab Dezember 2026.
Der Code gilt 10 Minuten und für genau einen Versuch. Der neue Rechner
öffnet damit den Sync-Assistenten: Ort prüfen (anderes Betriebssystem, anderer Cloud-Pfad), Strg+S, fertig, ohne
Sync-Passwort.
**Weiter am anderen Rechner:** Palette „Tabs von anderem Rechner öffnen …“ öffnet hier die Verbindungen, die dort
zuletzt offen waren, und hängt tmux/screen wieder an.

Zum Ausprobieren ohne NAS: `go run ./tools/dev/devdav` (http auf Port 5005) oder `go run ./tools/dev/devdav -tls -addr 127.0.0.1:5006`
(selbstsigniert), Benutzer `dominik`, Passwort `nas-pw`.

## Mit dem Team teilen

Strg+Leertaste → „Mit dem Team teilen“: Verbindungen wählen (Leertaste, `g` Ordner, `a` alle), dann Passwort und
Optionen. sshTermy schreibt eine verschlüsselte `.sshteam`-Datei (Argon2id + AES-256-GCM, ohne Passwort ist nichts
lesbar, auch nicht der Absender). Jump-Hosts kommen automatisch mit; Tunnel, Runbooks und Schnellbefehle nach Wahl.
**Nie enthalten:** Passwörter, eingebettete Keys, Passphrasen, Key-Pfade außerhalb von `~/`, Benutzernamen (nach
Wahl), gelernte abgelehnte Vorschläge, KI- und Sync-Einstellungen. Bleibt das Passwort leer, erzeugt sshTermy eines.

Der Kollege nimmt Strg+Leertaste → „Team-Paket übernehmen“: Datei, Passwort, Zielordner (Standard „Team“). Eine
Vorschau zeigt neue und aktualisierte Einträge. Wer dasselbe Paket später erneut übernimmt, bekommt die Änderungen;
eigene Passwörter, Keys und Benutzernamen bleiben erhalten. Zur Sicherheit kommen neue Einträge ohne Agent- und
X11-Weiterleitung, ohne Befehl für die lokale Shell und ohne `cmd:`-Passwortquelle an; das schaltet man bei Bedarf selbst ein. Ändert das Team die Adresse einer Verbindung, für die hier Passwort, Key oder Agent-Weiterleitung gespeichert sind, fragt sshTermy vor der Übernahme.

### Team-Ordner: automatisch aktuell

Leg die Datei beim Teilen in einen Ordner, den alle erreichen (Netzlaufwerk, OneDrive- oder Teams-Ordner) oder gib
eine https-/WebDAV-Adresse an (`https://benutzer:passwort@nas:5006/team/acme.sshteam`), und schalte „Aktuell halten“
ein. Dann schreibt sshTermy die Datei neu, sobald sich an den Verbindungen etwas ändert (Prüfung jede Minute). Wer aus
einem Ordner im Manager geteilt hat, teilt den ganzen Ordner: Neue Verbindungen darin gehen automatisch mit.

Kollegen lassen beim Übernehmen „Abonnieren“ an. sshTermy liest die Datei dann alle 5 Minuten und übernimmt
Änderungen: neue Verbindungen kommen dazu, geänderte werden aktualisiert, beim Absender gelöschte verschwinden auch
hier. Eigene Passwörter, Keys und Benutzernamen bleiben. Ein Paket nimmt nie Schutz weg: ein Tag „prod“ oder der
Gerätetyp „Netzwerkgerät“ bleibt, auch wenn der Absender ihn entfernt hat. Geänderte Schnellbefehle zeigen beim ersten
Druck nur den Befehl und laufen erst beim zweiten; neue oder geänderte Runbooks warten, bevor ein Zeitplan sie
ausführt; Tunnel aus dem Team starten nie von selbst. Strg+Leertaste → „Team-Ordner“ zeigt den Stand, gleicht
sofort ab oder beendet ein Abo (die Verbindungen bleiben dann). Team-Ordner gehen mit dem Sync (samt Team-Passwort,
verschlüsselt): Abos laufen dann auf allen deinen Rechnern, veröffentlichen tut nur der Rechner, auf dem du es
eingerichtet hast („Ab jetzt hier veröffentlichen“ übernimmt es). Liegt der gemeinsame Ordner auf einem anderen
Betriebssystem woanders (OneDrive unter Windows und macOS), setzt „Ort auf diesem Betriebssystem …“ den Pfad für alle
Rechner mit diesem System; Pfade unter dem Benutzerordner gelten als `~/…` ohnehin überall.

## Lizenz

sshTermy steht unter der [MIT-Lizenz](LICENSE): Du darfst es benutzen, kopieren, ändern und weitergeben, auch
kommerziell, solange der Urheberhinweis und der Lizenztext dabei bleiben. Idee: Dominik Bornhäußer.
Die eingebauten Schriften behalten ihre eigenen Lizenzen (Cascadia Mono, Inter, Noto Emoji: SIL Open Font License; DejaVu: eigene Lizenz; siehe `internal/gui/fonts/`).
