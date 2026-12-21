package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"github.com/pkg/sftp"
	"io"
	"log"
	"net"
	"os"
	"os/exec"

	"github.com/creack/pty"
	"golang.org/x/crypto/ssh"
)

func main() {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(priv)
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) { return nil, nil },
		// Keys aus $HOME/.ssh/authorized_keys (zum Testen von „SSH-Key übertragen“)
		PublicKeyCallback: func(_ ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			home, _ := os.UserHomeDir()
			b, _ := os.ReadFile(home + "/.ssh/authorized_keys")
			for len(b) > 0 {
				pk, _, _, rest, err := ssh.ParseAuthorizedKey(b)
				if err != nil {
					break
				}
				if string(pk.Marshal()) == string(k.Marshal()) {
					return nil, nil
				}
				b = rest
			}
			return nil, errors.New("unknown key")
		}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:2222")
	if err != nil {
		log.Fatal(err)
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go handle(c, cfg)
	}
}

func handle(c net.Conn, cfg *ssh.ServerConfig) {
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go func() {
		for r := range reqs {
			if r.Type == "tcpip-forward" {
				r.Reply(false, nil)
				continue
			}
			if r.WantReply {
				r.Reply(true, nil)
			}
		}
	}()
	for nc := range chans {
		switch nc.ChannelType() {
		case "session":
			go session(nc, sc.User())
		case "direct-tcpip":
			go direct(nc)
		default:
			nc.Reject(ssh.UnknownChannelType, "no")
		}
	}
	_ = sc
}

func direct(nc ssh.NewChannel) {
	var d struct {
		Host  string
		Port  uint32
		OHost string
		OPort uint32
	}
	ssh.Unmarshal(nc.ExtraData(), &d)
	out, err := net.Dial("tcp", net.JoinHostPort(d.Host, itoa(d.Port)))
	if err != nil {
		nc.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	ch, reqs, _ := nc.Accept()
	go ssh.DiscardRequests(reqs)
	go func() { io.Copy(out, ch); out.Close() }()
	io.Copy(ch, out)
	ch.Close()
}

func itoa(p uint32) string {
	return string([]byte(func() []byte {
		b := []byte{}
		for p > 0 {
			b = append([]byte{byte('0' + p%10)}, b...)
			p /= 10
		}
		return b
	}()))
}

// session: Shell, Exec oder SFTP. DEVSSHD_USER (der Anmeldename) steht den
// Befehlen zur Verfügung, z. B. für Attrappen wie tools/dev/bilder/fakebin/hostname.
func session(nc ssh.NewChannel, user string) {
	ch, reqs, _ := nc.Accept()
	var f *os.File
	var cols, rows uint32 = 80, 24
	var running *exec.Cmd
	defer func() { // Kanal zu: laufenden Befehl beenden
		if running != nil && running.Process != nil {
			_ = running.Process.Kill()
		}
	}()
	for r := range reqs {
		switch r.Type {
		case "pty-req":
			l := binary.BigEndian.Uint32(r.Payload)
			p := r.Payload[4+l:]
			cols, rows = binary.BigEndian.Uint32(p), binary.BigEndian.Uint32(p[4:])
			r.Reply(true, nil)
		case "window-change":
			cols, rows = binary.BigEndian.Uint32(r.Payload), binary.BigEndian.Uint32(r.Payload[4:])
			if f != nil {
				pty.Setsize(f, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
			}
		case "shell":
			cmd := exec.Command("bash", "--norc", "-i")
			cmd.Env = append(os.Environ(), "TERM=xterm-256color", "DEVSSHD_USER="+user, "PS1="+prompt(user))
			cmd.Dir = home()
			f, _ = pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
			r.Reply(true, nil)
			go io.Copy(f, ch)
			go func() {
				io.Copy(ch, f)
				cmd.Wait()
				ch.SendRequest("exit-status", false, []byte{0, 0, 0, 0})
				ch.Close()
			}()
		case "subsystem":
			l := binary.BigEndian.Uint32(r.Payload)
			if string(r.Payload[4:4+l]) != "sftp" {
				r.Reply(false, nil)
				continue
			}
			r.Reply(true, nil)
			go func() {
				srv, err := sftp.NewServer(ch, sftp.WithServerWorkingDirectory(home()))
				if err == nil {
					srv.Serve()
					srv.Close()
				}
				ch.SendRequest("exit-status", false, []byte{0, 0, 0, 0})
				ch.Close()
			}()
		case "exec":
			l := binary.BigEndian.Uint32(r.Payload)
			cmd := exec.Command("bash", "-c", string(r.Payload[4:4+l]))
			cmd.Env = append(os.Environ(), "DEVSSHD_USER="+user)
			cmd.Stdin = ch // z. B. "sh -s" der Host-Übersicht
			// laufend weitergeben (Live-Graphen, docker stats), nicht erst am Ende
			cmd.Stdout, cmd.Stderr = ch, ch.Stderr()
			r.Reply(true, nil)
			if err := cmd.Start(); err != nil {
				ch.Close()
				continue
			}
			running = cmd
			go func() {
				_ = cmd.Wait()
				code := make([]byte, 4) // echter Exit-Code (sudo-Tests)
				binary.BigEndian.PutUint32(code, uint32(cmd.ProcessState.ExitCode()))
				ch.SendRequest("exit-status", false, code)
				ch.Close()
			}()
		default:
			if r.WantReply {
				r.Reply(true, nil)
			}
		}
	}
}

// home: Ordner, in dem Shell und SFTP starten (DEVSSHD_HOME, sonst /tmp/sftp-home).
func home() string {
	if h := os.Getenv("DEVSSHD_HOME"); h != "" {
		return h
	}
	return "/tmp/sftp-home"
}

// prompt: wie früher „dominik@dgx-spark“; mit DEVSSHD_PS1_HOST=1 der
// Anmeldename und was „hostname“ liefert (Attrappe je Benutzer).
func prompt(user string) string {
	host := "dgx-spark"
	if os.Getenv("DEVSSHD_PS1_HOST") == "" {
		user = "dominik"
	} else {
		host = "$(hostname)"
	}
	return `\[\e[1;32m\]` + user + "@" + host + `\[\e[0m\]:\[\e[1;34m\]\w\[\e[0m\]$ `
}
