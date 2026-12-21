// Package rpg ist das Dach des Spielmodus „Deimelis“, eines Roguelike-RPGs
// mit genau einem Helden je Lauf (Konzept: Projektordner rpg-deimelis).
//
// Unterpakete:
//
//	seed  lesbarer Welt-Seed aus festen Wortlisten (deutsch und englisch gleichwertig)
//	save  Spielstand im Datenordner: atomar schreiben, Sperre, Prüfsumme
//	game  Spielzustand und Regeln, ohne Bildschirm
//	view  Zeichnen des Spiels für das Terminal
//
// Grenzen, die imports_test.go prüft: kein Netz, kein os/exec, kein Zugriff
// auf Sitzungen (sshx, telnet, psremote, localsh, serialx). Das Spiel
// schreibt nur in seinen eigenen Ordner und braucht keine KI.
package rpg
