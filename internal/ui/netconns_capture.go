package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/netconns"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Mitschnitt für Wireshark (m im Verbindungs-Blick): tcpdump auf dem Server
// für einige Sekunden, gefiltert auf die gewählte Verbindung. Die pcap-Daten
// kommen über die SSH-Sitzung zurück und landen in Downloads; auf dem Server
// bleibt nichts liegen. tcpdump braucht root: sudo ohne Passwort, sonst ein
// gespeichertes Passwort (über stdin, nie in der Befehlszeile).

const ncCapMaxBytes = 200 << 20

type ncCapMsg struct {
	file  string
	bytes int64
	err   error
}

var errNoTcpdump = errors.New("no tcpdump")

// ncCapture: Mitschnitt ausführen (in Tests austauschbar).
var ncCapture = func(ctx context.Context, cl *sshx.Client, c domain.Connection, script string, w io.Writer) error {
	if cl == nil {
		return errors.New(i18n.T("Keine Verbindung"))
	}
	cmd, stdin := "sh -c "+sshx.Quote(script), ""
	if c.Username != "root" {
		if res, err := cl.ExecInput(ctx, "LC_ALL=C sudo -n true", nil); err == nil && res.Exit == 0 {
			cmd = "LC_ALL=C sudo -n sh -c " + sshx.Quote(script)
		} else {
			seen := map[string]bool{}
			for _, cand := range []string{briefSudoPW.get(c.ID), c.Password.Reveal(), keychainIf(c, sshx.SecretSudo), keychainIf(c, sshx.SecretPassword)} {
				if cand == "" || seen[cand] {
					continue
				}
				seen[cand] = true
				if res, err := cl.ExecInput(ctx, "LC_ALL=C sudo -S -p '' true", []byte(cand+"\n")); err == nil && res.Exit == 0 {
					cmd, stdin = "LC_ALL=C sudo -S -p '' sh -c "+sshx.Quote(script), cand+"\n"
					break
				}
			}
		}
	}
	sess, err := cl.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()
	sess.Stdout = w
	sess.Stdin = strings.NewReader(stdin)
	done := make(chan error, 1)
	go func() { done <- sess.Run(cmd) }()
	select {
	case err = <-done:
	case <-ctx.Done():
		_ = sess.Close()
		return ctx.Err()
	}
	return err
}

// ncAskCapture: Dauer wählen, dann mitschneiden.
func (a *App) ncAskCapture(s *session, v netconns.View) tea.Cmd {
	d := &a.nc
	if d.capturing {
		a.flash(i18n.T("Es läuft schon ein Mitschnitt"))
		return nil
	}
	tr := a.ncTracker()
	sshPort := 0
	if !s.isLocal() {
		sshPort = orPort(s.conn)
	}
	filter := netconns.CaptureFilter(v.Conn, tr.ListenPorts(), sshPort)
	if d.local {
		file := filepath.Join(exportDir(), ncCapName("lokal", runtime.GOOS == "windows"))
		cmd := netconns.LocalCaptureCommand(filter, 30, file, runtime.GOOS)
		a.leaveConns()
		a.flash(i18n.T("Mitschnitt braucht Administrator-Rechte: Befehl eingefügt, ⏎ startet ihn"))
		return a.insertCommand(s, cmd)
	}
	if d.windows {
		a.flash(i18n.T("Mitschnitt geht bei Windows-Servern nicht von hier aus: auf dem Server „pktmon start --capture“ nutzen"))
		return nil
	}
	if tr.Last.Source != "" && !tr.Last.Tcpdump {
		a.flashErr(i18n.T("tcpdump ist auf dem Server nicht installiert (Paket tcpdump)"))
		return nil
	}
	body := i18n.T("tcpdump läuft auf dem Server und schreibt nichts dorthin; die Datei landet in ") + exportDir() + ".\n" +
		i18n.T("Filter: ") + filter + "\n" +
		fmt.Sprintf(i18n.T("Höchstens %d Pakete. Braucht root (sudo ohne Passwort oder ein gespeichertes Passwort)."), netconns.CaptureMaxPackets)
	start := func(secs int) func() tea.Cmd {
		return func() tea.Cmd { return a.ncStartCapture(s, filter, secs) }
	}
	a.modal = &modal{kind: mMenu, title: i18n.T("Mitschnitt für Wireshark"), body: body, items: []menuItem{
		{label: i18n.T("10 Sekunden mitschneiden"), run: start(10)},
		{label: i18n.T("30 Sekunden mitschneiden"), run: start(30)},
		{label: i18n.T("60 Sekunden mitschneiden"), run: start(60)},
	}}
	return nil
}

var ncUnsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func ncCapName(host string, etl bool) string {
	ext := ".pcap"
	if etl {
		ext = ".pcapng"
	}
	return "sshtermy-" + strings.Trim(ncUnsafe.ReplaceAllString(host, "_"), "_") + "-" + time.Now().Format("20060102-150405") + ext
}

func (a *App) ncStartCapture(s *session, filter string, secs int) tea.Cmd {
	d := &a.nc
	file := filepath.Join(exportDir(), ncCapName(s.tabName(), false))
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		a.flashErr(i18n.T("Datei ließ sich nicht anlegen: ") + humanErr(err))
		return nil
	}
	d.capturing = true
	script := netconns.CaptureScript(filter, secs)
	cl, c, ev, capture := s.client, s.conn, a.events, ncCapture
	a.flash(fmt.Sprintf(i18n.T("Mitschnitt läuft (%d s) …"), secs))
	safe.Go("ui/netconns_capture.go", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(secs+30)*time.Second)
		defer cancel()
		w := &ncCapWriter{f: f, cancel: cancel}
		err := capture(ctx, cl, c, script, w)
		_ = f.Close()
		n, head := w.n, w.head
		switch {
		case strings.HasPrefix(string(head), "@nocap"):
			err = errNoTcpdump
		case n > 0 && !netconns.PcapMagic(head):
			err = fmt.Errorf("%s", strings.TrimSpace(string(head)))
		case n == 0 && err == nil:
			err = errors.New(i18n.T("tcpdump lieferte nichts: braucht root (sudo ohne Passwort oder ein gespeichertes Passwort)"))
		default:
			if errors.Is(err, context.DeadlineExceeded) || w.full {
				err = nil
			}
			var ee interface{ ExitStatus() int }
			if errors.As(err, &ee) && n > 24 {
				err = nil // tcpdump nach Ablauf beendet
			}
		}
		if err != nil {
			_ = os.Remove(file)
		}
		ev <- ncCapMsg{file: file, bytes: n, err: err}
	})
	return nil
}

// ncCapWriter: schreibt in die Datei, merkt sich den Anfang, hört bei 200 MB auf.
type ncCapWriter struct {
	mu     sync.Mutex
	f      *os.File
	n      int64
	head   []byte
	full   bool
	cancel context.CancelFunc
}

func (w *ncCapWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.head) < 64 {
		w.head = append(w.head, p[:min(len(p), 64-len(w.head))]...)
	}
	if w.n+int64(len(p)) > ncCapMaxBytes {
		w.full = true
		w.cancel()
		return 0, io.ErrShortWrite
	}
	n, err := w.f.Write(p)
	w.n += int64(n)
	return n, err
}

func (a *App) ncCapDone(m ncCapMsg) tea.Cmd {
	a.nc.capturing = false
	if m.err != nil {
		if errors.Is(m.err, errNoTcpdump) {
			a.flashErr(i18n.T("tcpdump ist auf dem Server nicht installiert (Paket tcpdump)"))
		} else {
			a.flashErr(i18n.T("Mitschnitt: ") + humanErr(m.err))
		}
		return nil
	}
	file := m.file
	a.pushToastOpen(toastOK, fmt.Sprintf(i18n.T("Mitschnitt gespeichert: %s (%s) · Klick öffnet ihn in Wireshark"), filepath.Base(file), humanBytes(m.bytes)), func() tea.Cmd {
		if err := sshx.OpenBrowser(file); err != nil {
			a.flashErr(i18n.T("Ließ sich nicht öffnen: ") + humanErr(err))
		}
		return nil
	})
	return nil
}
