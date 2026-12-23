# charmbracelet/x/vt v0.1.2 mit Anpassungen für sshTermy

Kopie von github.com/charmbracelet/x/vt v0.1.2 (MIT, siehe LICENSE), eingebunden
über `replace` in der go.mod von sshTermy. Geändert ist nur, was mit `sshTermy:`
markiert ist:

- `scrollback.go` (`pushRow`), `emulator.go`: `SetScrollbackHook` – Zeilen, die oben aus dem
  Bild laufen, gehen an sshTermy (`internal/termemu/scrollback.go`), das sie kompakt
  speichert (8 statt 112 Byte pro Zeichen).
- `csi_cursor.go`, `csi_screen.go`: Obergrenzen für Zählparameter (REP höchstens ein
  Bildschirm, ECH/CHT/CBT höchstens eine Zeile). Ohne sie hielt `CSI 2147483647 b`
  den Emulator minutenlang fest. Test: `internal/termemu/bounds_test.go`.

Beim Wechsel auf eine neuere vt-Version: Dateien ersetzen, die markierten Stellen
wieder einbauen, `go test ./...` hier und im Hauptmodul laufen lassen.

Seit v0.1.2 verschiebt vt beim Zeilen löschen/einfügen selbst nur die Zeilen
(`rotateLines`, Test `fastpath_test.go`); die frühere sshTermy-Fassung davon ist entfallen.

Upstream hat x/vt ab v0.1.2 als veraltet markiert (Nachfolger `charm.land/cvt`). Der
Hinweis `Deprecated` in `go.mod` und `vt.go` ist hier entfernt, weil sshTermy diese Kopie selbst
pflegt; ein Umstieg auf cvt wäre ein eigener Schritt.
