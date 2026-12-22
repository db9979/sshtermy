// sshTermy: SSH-Terminal mit KI-Copilot für Windows (ARM64/x86), macOS und Linux.
// Idee: Dominik Bornhäußer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/db9979/sshtermy/assets/icon"
	"github.com/db9979/sshtermy/internal/crash"
	"github.com/db9979/sshtermy/internal/fullbackup"
	"github.com/db9979/sshtermy/internal/gui"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/mcp"
	"github.com/db9979/sshtermy/internal/procsec"
	"github.com/db9979/sshtermy/internal/sshx"
	"github.com/db9979/sshtermy/internal/store"
	"github.com/db9979/sshtermy/internal/ui"
	"github.com/db9979/sshtermy/internal/update"
	"github.com/db9979/sshtermy/internal/version"
)

func main() {
	// als SSH_ASKPASS von ssh-add gestartet (Sicherheitsschlüssel, sshx/sk.go)
	if sshx.AskpassMain() {
		return
	}
	// Speicher dieses Prozesses vor anderen Programmen und Speicherabzügen
	// schützen (Linux: PR_SET_DUMPABLE, internal/procsec).
	procsec.Harden()
	// Sprache vor allem anderen: auch Hilfe zu den Schaltern und der
	// Entsperr-Bildschirm sollen sie schon haben.
	dir, _ := store.Dir()
	// Gesamtsicherung aus dem letzten Lauf einspielen, bevor irgendetwas
	// den Datenordner öffnet (internal/fullbackup).
	restoredFrom, restoreErr := "", error(nil)
	if dir != "" && (len(os.Args) < 2 || os.Args[1] != "mcp") { // die MCP-Brücke läuft neben der App
		restoredFrom, restoreErr = fullbackup.ApplyPending(dir)
	}
	i18n.Load(dir)

	// Unterbefehle ohne Oberfläche (eigener Vermittler, Anker auf Servern)
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "vermittler", "relay":
			os.Exit(runRelay(os.Args[2:]))
		case "anker", "anchor":
			os.Exit(runAnchor(os.Args[2:]))
		case "backup", "sicherung":
			os.Exit(runBackup(os.Args[2:]))
		case "restore", "einspielen":
			os.Exit(runRestore(os.Args[2:]))
		case "doctor", "pruefen", "prüfen":
			// Selbstprüfung für Fehlerberichte (internal/doctor)
			os.Exit(runDoctor(dir))
		case "mcp":
			// MCP-Server für KI-Clients über stdin/stdout (internal/mcp)
			if err := mcp.Serve(os.Stdin, os.Stdout, &mcp.Remote{DataDir: dir}); err != nil {
				fail(err)
			}
			return
		case "keep-serve":
			// Hintergrunddienst ohne Terminal (keep.go), von „sshtermy“ gestartet
			var noIntro, debug bool
			for _, a := range os.Args[2:] {
				noIntro = noIntro || a == "-no-intro"
				debug = debug || a == "-debug"
			}
			os.Exit(runKeepServe(dir, noIntro, debug))
		case "attach":
			// neues Fenster eines abgetrennten Tabs (⇧F10), siehe internal/detach;
			// „-window“: aus dem eigenen Fenster heraus, also wieder ein eigenes
			if len(os.Args) == 4 && os.Args[3] == "-window" && gui.Available() {
				os.Exit(gui.RunAttach(os.Args[2], gui.Options{Title: version.Name, Icon: icon.Window(), FontSize: attachFont(dir)}))
			}
			if len(os.Args) != 3 {
				fail(fmt.Errorf("attach <ordner> [-window]"))
			}
			os.Exit(ui.Attach(os.Args[2]))
		}
	}

	showVersion := flag.Bool("version", false, i18n.T("Version anzeigen"))
	noIntro := flag.Bool("no-intro", false, i18n.T("ohne Startanimation starten (dauerhaft: Palette „Startanimation aus“)"))
	doUpdate := flag.Bool("update", false, i18n.T("auf die neueste Version aus GitHub aktualisieren und beenden"))
	debug := flag.Bool("debug", false, i18n.T("Debug-Protokoll für diesen Start schreiben (debug.log im Datenordner)"))
	forceWindow := flag.Bool("window", false, i18n.T("im eigenen Fenster starten statt im Terminal"))
	forceTUI := flag.Bool("tui", false, i18n.T("im Terminal starten, auch ohne Terminal kein eigenes Fenster öffnen"))
	crashTest := flag.String("crash-test", "", i18n.T("nur zum Ausprobieren des Absturzberichts: ui, cmd oder fatal"))
	rpg := takeArg("rpg") // steht nicht in -help: Easter Egg
	flag.Parse()
	fixMacApp() // auch bei -version: Icon, Version und Aufbau der .app (macicon_darwin.go)

	if *showVersion {
		fmt.Println(version.Long())
		return
	}
	if rpg {
		ui.EnableRPG() // auch für den Hintergrunddienst (erbt die Umgebung)
	}
	windowed := wantWindow(*forceWindow, *forceTUI)
	update.SetWindowed(windowed) // Mac-App: Neustart über das System statt exec
	if update.Guard() {          // räumt auf; nimmt ein Update zurück, das zweimal nicht sauber gestartet ist
		return // die alte Version startet gerade neu
	}
	if *doUpdate {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		rel, err := update.Check(ctx)
		switch {
		case err != nil:
			fail(err)
		case rel == nil:
			fmt.Println(version.Short(), i18n.T("ist aktuell."))
		default:
			if !update.Signed() {
				fmt.Fprintln(os.Stderr, i18n.T("Warnung: Dieser Build prüft die Signatur von Updates nicht (selbst gebaut, ohne UPDATE_PUBKEY). Nur die Prüfsumme wird geprüft."))
			}
			fmt.Println(i18n.T("Aktualisiere auf v") + rel.Version + " …")
			if err := update.Apply(ctx, rel); err != nil {
				fail(err)
			}
			fmt.Println(i18n.T("Fertig. Bitte sshTermy neu starten."))
		}
		return
	}

	// Hintergrunddienst: andocken statt selbst starten (keep.go)
	if !windowed && *crashTest == "" && keepWanted(dir) {
		var flags []string
		if *noIntro {
			flags = append(flags, "-no-intro")
		}
		if *debug {
			flags = append(flags, "-debug")
		}
		if code, ok := keepAttach(dir, flags); ok {
			os.Exit(code)
		}
	}
	if windowed {
		hideConsole()
		ui.EnablePixelImages()
	}
	st, err := store.Open()
	if err != nil {
		fail(err)
	}
	app, err := ui.New(st)
	if err != nil {
		fail(err)
	}
	if *noIntro {
		app.SkipIntro()
	}
	if rpg {
		app.StartRPG()
	}
	if restoreErr != nil {
		app.StartNotice(false, i18n.T("Gesamtsicherung nicht eingespielt: ")+restoreErr.Error())
	} else if restoredFrom != "" {
		app.StartNotice(true, i18n.T("Gesamtsicherung eingespielt. Bisheriger Stand: ")+restoredFrom)
	}
	app.CrashTest(*crashTest)
	if *debug {
		app.ForceDebug()
	}
	// Absturzbericht: ab hier landen Paniken im crash-Ordner (internal/crash).
	guard := crash.Start(st.Dir)
	// Absturzschutz: einzelne Fehler abfangen statt alles zu beenden (internal/safe)
	app.CatchPanics()
	// Bibliotheken (z. B. der SSH-Agent bei der Weiterleitung) schreiben
	// Meldungen mit log.Printf nach stderr: das würde das Bild zerreißen.
	log.SetOutput(io.Discard)
	if windowed {
		app.SetWindowed()
		app.SetMenuHook(gui.SetMenu) // Mac-Menüleiste, folgt Sprache und Tasten
		app.SetFontHook(gui.SetFont) // Schriftgröße je Betriebssystem aus dem Sync
		gui.OnFont(app.WindowFont)
		_, err = gui.Run(app, gui.Options{Title: version.Name, Icon: icon.Window(), CloseMsg: ui.WindowClosedMsg{}, StateDir: st.Dir})
	} else {
		_, err = tea.NewProgram(app).Run()
	}
	if errors.Is(err, tea.ErrProgramPanic) {
		crashed(guard, st)
	}
	guard.Close()
	if err != nil {
		fail(err)
	}
	update.Confirm() // sauber beendet: die Version funktioniert
	if app.Restart() {
		// Update installiert: Terminal ist wiederhergestellt, Sitzungen sind
		// zu, Store ist gesperrt. Jetzt die neue Programmdatei starten.
		fmt.Println(i18n.T("Starte ") + version.Name + i18n.T(" neu …"))
		// Terminal: exec, kehrt nicht zurück. Mac-App: das System öffnet sie
		// neu, sobald dieser Prozess beendet ist.
		if err := update.Restart(); err != nil {
			fail(fmt.Errorf(i18n.T("Neustart fehlgeschlagen, bitte von Hand starten: %w"), err))
		}
	}
}

// crashed: Die Oberfläche ist abgestürzt, bubbletea hat das Terminal schon
// wiederhergestellt. Bericht schreiben und fragen, ob er als Issue gehen soll.
func crashed(g *crash.Guard, st *store.Store) {
	raw := g.Panic()
	r, err := crash.Write(st.Dir, crash.KindUI, raw, st.Sensitive())
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("Absturzbericht ließ sich nicht schreiben: ")+err.Error())
		os.Exit(2)
	}
	crash.Fprint(os.Stdout, r)
	if term.IsTerminal(os.Stdin.Fd()) {
		fmt.Print(i18n.T("Als GitHub-Issue melden? Der Browser zeigt den Bericht vor dem Absenden. [j/N] "))
		var answer string
		_, _ = fmt.Scanln(&answer)
		if a := strings.ToLower(strings.TrimSpace(answer)); a == "j" || a == "y" || a == "ja" || a == "yes" {
			if err := sshx.OpenBrowser(crash.IssueURL(r)); err != nil {
				fmt.Println(i18n.T("Browser ließ sich nicht öffnen: ") + err.Error())
			}
		}
	}
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, version.Name+":", err)
	os.Exit(1)
}

// takeArg nimmt den Schalter -name bzw. --name aus der Befehlszeile und meldet,
// ob er da war (für Schalter, die -help nicht nennt).
func takeArg(name string) bool {
	n := len(os.Args)
	os.Args = slices.DeleteFunc(os.Args, func(a string) bool { return a == "-"+name || a == "--"+name })
	return len(os.Args) < n
}
