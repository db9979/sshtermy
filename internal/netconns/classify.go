package netconns

import (
	"strconv"
	"strings"
)

func itoa(n int) string { return strconv.Itoa(n) }

// services: bekannte Ports für die Spalte „Dienst“.
var services = map[int]string{20: "FTP-data", 21: "FTP", 22: "SSH", 23: "Telnet", 25: "SMTP", 53: "DNS", 67: "DHCP", 68: "DHCP",
	69: "TFTP", 80: "HTTP", 88: "Kerberos", 110: "POP3", 111: "RPC", 123: "NTP", 135: "MS-RPC", 137: "NetBIOS", 138: "NetBIOS",
	139: "NetBIOS", 143: "IMAP", 161: "SNMP", 162: "SNMP-Trap", 179: "BGP", 389: "LDAP", 443: "HTTPS", 445: "SMB", 465: "SMTPS",
	500: "IKE", 512: "rexec", 513: "rlogin", 514: "rsh/Syslog", 515: "LPD", 587: "Submission", 631: "IPP", 636: "LDAPS",
	853: "DoT", 873: "rsync", 993: "IMAPS", 995: "POP3S", 1080: "SOCKS", 1194: "OpenVPN", 1433: "MSSQL", 1521: "Oracle",
	1883: "MQTT", 2049: "NFS", 2375: "Docker-API", 2376: "Docker-TLS", 2379: "etcd", 3128: "Proxy", 3268: "AD-GC",
	3306: "MySQL", 3389: "RDP", 4500: "IPsec", 5353: "mDNS", 5432: "PostgreSQL", 5672: "AMQP", 5900: "VNC", 5985: "WinRM",
	5986: "WinRM-TLS", 6379: "Redis", 6443: "Kubernetes", 8006: "Proxmox", 8080: "HTTP-alt", 8443: "HTTPS-alt", 8883: "MQTTS",
	9000: "HTTP-alt", 9090: "Prometheus", 9092: "Kafka", 9100: "node-exp", 9200: "Elasticsearch", 9443: "HTTPS-alt",
	10250: "kubelet", 11211: "memcached", 27017: "MongoDB", 51820: "WireGuard"}

// cleartext: Dienste, die ihre Daten unverschlüsselt übertragen. Wert = was
// stattdessen zu nehmen ist. Nur eindeutige Fälle: Postgres, MySQL und SMTP
// können auf demselben Port TLS sprechen, die bleiben unmarkiert.
var cleartext = map[string]string{
	"tcp/21": "SFTP/FTPS", "tcp/23": "SSH", "tcp/80": "HTTPS", "tcp/110": "POP3S (995)", "tcp/143": "IMAPS (993)",
	"tcp/389": "LDAPS (636) oder StartTLS", "tcp/512": "SSH", "tcp/513": "SSH", "tcp/514": "SSH", "udp/69": "SFTP/SCP",
	"udp/161": "SNMPv3", "tcp/1883": "MQTTS (8883)", "tcp/2375": "Docker-API mit TLS (2376) oder SSH",
	"tcp/5900": "VNC über SSH-Tunnel", "tcp/6379": "Redis mit TLS oder nur lokal", "tcp/8080": "HTTPS",
	"tcp/11211": "nur lokal lauschen", "tcp/9200": "HTTPS mit Anmeldung",
}

// ServicePort: Port des Dienstes, um den es geht. Lauscht etwas auf dem
// lokalen Port, ist es eine eingehende Verbindung (lokaler Port), sonst der
// Port der Gegenstelle.
func ServicePort(c Conn, listen map[string]bool) (port int, incoming bool) {
	if c.Listening() {
		return c.LocalPort, true
	}
	if listen[c.Proto+"/"+itoa(c.LocalPort)] {
		return c.LocalPort, true
	}
	if c.PeerPort != 0 && (c.PeerPort < c.LocalPort || c.LocalPort >= 32768 || services[c.PeerPort] != "") {
		return c.PeerPort, false
	}
	if services[c.LocalPort] != "" {
		return c.LocalPort, true
	}
	return c.PeerPort, false
}

// Service: Name des Dienstes zum Port (leer, wenn unbekannt).
func Service(port int) string { return services[port] }

// Cleartext: unverschlüsseltes Protokoll über eine echte Leitung (nicht
// Loopback)? better = was stattdessen.
func Cleartext(c Conn, listen map[string]bool) (better string, ok bool) {
	if c.PeerIP == "" || c.Loopback() {
		return "", false
	}
	if c.Proto == "tcp" && c.State != StEstab {
		return "", false
	}
	port, _ := ServicePort(c, listen)
	b, ok := cleartext[c.Proto+"/"+itoa(port)]
	return b, ok
}

// Direction: „ein“ oder „aus“ (für Anzeige und Filter).
func Direction(c Conn, listen map[string]bool) string {
	if c.Listening() {
		return ""
	}
	if _, in := ServicePort(c, listen); in {
		return "in"
	}
	return "out"
}

// Private: Adresse aus einem privaten oder lokalen Netz.
func Private(ip string) bool {
	ip = strings.TrimSpace(ip)
	return strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "127.") ||
		strings.HasPrefix(ip, "169.254.") || privateRange172(ip) || strings.HasPrefix(strings.ToLower(ip), "fe80:") ||
		strings.HasPrefix(strings.ToLower(ip), "fd") || ip == "::1"
}

func privateRange172(ip string) bool {
	if !strings.HasPrefix(ip, "172.") {
		return false
	}
	rest := strings.TrimPrefix(ip, "172.")
	n, err := strconv.Atoi(strings.SplitN(rest, ".", 2)[0])
	return err == nil && n >= 16 && n <= 31
}
