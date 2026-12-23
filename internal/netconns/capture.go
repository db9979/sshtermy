package netconns

import (
	"bytes"
	"fmt"
	"net"
	"strconv"
)

// Mitschnitt für Wireshark: tcpdump läuft auf dem Server, die pcap-Datei
// kommt über die Standardausgabe zurück (nichts bleibt auf dem Server liegen).

// CaptureMaxPackets: Obergrenze je Mitschnitt.
const CaptureMaxPackets = 50000

// CaptureFilter: BPF-Filter für eine Zeile. sshPort wird ausgeschlossen, damit
// sich der Mitschnitt nicht selbst aufnimmt (außer die Zeile ist selbst SSH).
// Nur Adressen und Zahlen landen im Filter.
func CaptureFilter(c Conn, listen map[string]bool, sshPort int) string {
	port, _ := ServicePort(c, listen)
	var f string
	switch {
	case c.PeerIP != "" && net.ParseIP(c.PeerIP) != nil && port > 0:
		f = fmt.Sprintf("host %s and %s port %d", c.PeerIP, c.Proto, port)
	case port > 0:
		f = fmt.Sprintf("%s port %d", c.Proto, port)
	case c.PeerIP != "" && net.ParseIP(c.PeerIP) != nil:
		f = "host " + c.PeerIP
	}
	if sshPort > 0 && port != sshPort {
		if f == "" {
			return fmt.Sprintf("not tcp port %d", sshPort)
		}
		f = "(" + f + ") and not tcp port " + strconv.Itoa(sshPort)
	}
	return f
}

// CaptureScript: sh-Skript, das secs Sekunden mitschneidet und die pcap-Daten
// auf stdout schreibt. Fehlt tcpdump, kommt „@nocap“.
func CaptureScript(filter string, secs int) string {
	if secs < 1 {
		secs = 30
	}
	return fmt.Sprintf(`command -v tcpdump >/dev/null 2>&1 || { echo "@nocap"; exit 3; }
IF=any
if [ "$(uname)" != Linux ]; then
  IF=$(route -n get default 2>/dev/null | awk '/interface:/{print $2}')
  [ -n "$IF" ] || IF=$(netstat -rn 2>/dev/null | awk '$1=="default"||$1=="0.0.0.0"{print $NF; exit}')
fi
tcpdump -i "$IF" -U -s 0 -c %d -w - '%s' 2>/dev/null &
P=$!
( sleep %d; kill $P 2>/dev/null ) >/dev/null 2>&1 &
wait $P
`, CaptureMaxPackets, filter, secs)
}

// LocalCaptureCommand: Befehl für die lokale Shell (braucht root bzw.
// Administrator, darum wird er nur eingefügt). file: Zielpfad, goos wie
// runtime.GOOS. Windows nimmt pktmon (ab Windows 10) und wandelt nach pcapng.
func LocalCaptureCommand(filter string, secs int, file, goos string) string {
	switch goos {
	case "windows":
		return fmt.Sprintf(`pktmon start --capture --pkt-size 0 --file-name "%s.etl"; Start-Sleep %d; pktmon stop; pktmon etl2pcap "%s.etl" --out "%s"`, file, secs, file, file)
	case "darwin":
		return fmt.Sprintf("sudo tcpdump -i pktap,all -U -s 0 -c %d -w '%s' '%s'", CaptureMaxPackets, file, filter)
	}
	return fmt.Sprintf("sudo timeout %d tcpdump -i any -U -s 0 -c %d -w '%s' '%s'", secs, CaptureMaxPackets, file, filter)
}

// PcapMagic: beginnt b mit dem Kopf einer pcap-Datei?
func PcapMagic(b []byte) bool {
	if len(b) < 4 {
		return false
	}
	for _, m := range [][]byte{{0xd4, 0xc3, 0xb2, 0xa1}, {0xa1, 0xb2, 0xc3, 0xd4}, {0x4d, 0x3c, 0xb2, 0xa1}, {0xa1, 0xb2, 0x3c, 0x4d}, {0x0a, 0x0d, 0x0d, 0x0a}} {
		if bytes.Equal(b[:4], m) {
			return true
		}
	}
	return false
}
