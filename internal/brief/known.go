package brief

import "strings"

// product: bekannter Dienst und wofür er meist da ist. Die Zwecke sind
// deutsche Schlüssel für i18n.T.
type product struct {
	Name    string
	Purpose string
	Infra   bool // Verwaltung/Grundausstattung, nicht Zweck der Maschine
	Manage  bool // Fernwartung/Überwachung: kommt in „Verwaltung“
}

// known: Dienst-, Prozess- oder Image-Name (klein, ohne Version) → Produkt.
var known = map[string]product{
	"sshd":                     {"ssh", "Administration", true, false},
	"ssh":                      {"ssh", "Administration", true, false},
	"nginx":                    {"nginx", "Webserver / Reverse-Proxy", false, false},
	"apache2":                  {"Apache", "Webserver", false, false},
	"httpd":                    {"Apache", "Webserver", false, false},
	"caddy":                    {"Caddy", "Webserver / Reverse-Proxy", false, false},
	"traefik":                  {"Traefik", "Reverse-Proxy", false, false},
	"haproxy":                  {"HAProxy", "Lastverteiler", false, false},
	"keepalived":               {"keepalived", "Ausfallsicherheit (VRRP)", false, false},
	"postgres":                 {"PostgreSQL", "Datenbank", false, false},
	"postgresql":               {"PostgreSQL", "Datenbank", false, false},
	"mysqld":                   {"MySQL", "Datenbank", false, false},
	"mysql":                    {"MySQL", "Datenbank", false, false},
	"mariadbd":                 {"MariaDB", "Datenbank", false, false},
	"mariadb":                  {"MariaDB", "Datenbank", false, false},
	"mongod":                   {"MongoDB", "Datenbank", false, false},
	"mongo":                    {"MongoDB", "Datenbank", false, false},
	"redis-server":             {"Redis", "Cache / Warteschlange", false, false},
	"redis":                    {"Redis", "Cache / Warteschlange", false, false},
	"memcached":                {"memcached", "Cache", false, false},
	"elasticsearch":            {"Elasticsearch", "Suchindex / Datenspeicher", false, false},
	"opensearch":               {"OpenSearch", "Suchindex / Datenspeicher", false, false},
	"kibana":                   {"Kibana", "Dashboards", false, false},
	"grafana":                  {"Grafana", "Dashboards", false, false},
	"grafana-server":           {"Grafana", "Dashboards", false, false},
	"prometheus":               {"Prometheus", "Messwerte sammeln", false, false},
	"influxd":                  {"InfluxDB", "Zeitreihen-Datenbank", false, false},
	"influxdb":                 {"InfluxDB", "Zeitreihen-Datenbank", false, false},
	"loki":                     {"Loki", "Logs sammeln", false, false},
	"graylog":                  {"Graylog", "Logs sammeln", false, false},
	"parsedmarc":               {"parsedmarc", "DMARC-Berichte auswerten", false, false},
	"smbd":                     {"Samba", "SMB-Freigabe", false, false},
	"nmbd":                     {"Samba", "SMB-Freigabe", false, false},
	"winbind":                  {"Samba", "AD-Mitgliedschaft", true, false},
	"sssd":                     {"SSSD", "AD/LDAP-Anmeldung", true, false},
	"nfs-server":               {"NFS", "NFS-Freigabe", false, false},
	"nfs-kernel-server":        {"NFS", "NFS-Freigabe", false, false},
	"named":                    {"BIND", "DNS-Server", false, false},
	"bind9":                    {"BIND", "DNS-Server", false, false},
	"unbound":                  {"Unbound", "DNS-Server", false, false},
	"dnsmasq":                  {"dnsmasq", "DNS/DHCP", false, false},
	"pihole-ftl":               {"Pi-hole", "DNS-Filter", false, false},
	"isc-dhcp-server":          {"ISC DHCP", "DHCP-Server", false, false},
	"kea-dhcp4":                {"Kea", "DHCP-Server", false, false},
	"postfix":                  {"Postfix", "Mailserver (SMTP)", false, false},
	"master":                   {"Postfix", "Mailserver (SMTP)", false, false},
	"exim4":                    {"Exim", "Mailserver (SMTP)", false, false},
	"dovecot":                  {"Dovecot", "Postfächer (IMAP)", false, false},
	"slapd":                    {"OpenLDAP", "Verzeichnisdienst", false, false},
	"freeradius":               {"FreeRADIUS", "Anmeldung für WLAN/VPN", false, false},
	"squid":                    {"Squid", "Web-Proxy", false, false},
	"apt-cacher-ng":            {"apt-cacher-ng", "Paket-Zwischenspeicher", false, false},
	"cups":                     {"CUPS", "Druckdienst", false, false},
	"cupsd":                    {"CUPS", "Druckdienst", false, false},
	"vsftpd":                   {"vsftpd", "FTP-Server", false, false},
	"proftpd":                  {"ProFTPD", "FTP-Server", false, false},
	"openvpn":                  {"OpenVPN", "VPN", false, false},
	"wg-quick":                 {"WireGuard", "VPN", false, false},
	"strongswan":               {"strongSwan", "VPN (IPsec)", false, false},
	"tomcat":                   {"Tomcat", "Java-Anwendungsserver", false, false},
	"php-fpm":                  {"PHP-FPM", "PHP-Anwendung", false, false},
	"gitlab":                   {"GitLab", "Code-Verwaltung", false, false},
	"gitea":                    {"Gitea", "Code-Verwaltung", false, false},
	"jenkins":                  {"Jenkins", "Build-Server", false, false},
	"minio":                    {"MinIO", "Objektspeicher (S3)", false, false},
	"nextcloud":                {"Nextcloud", "Dateiablage", false, false},
	"mosquitto":                {"Mosquitto", "MQTT-Broker", false, false},
	"node-red":                 {"Node-RED", "Automatisierung", false, false},
	"homeassistant":            {"Home Assistant", "Hausautomation", false, false},
	"unifi":                    {"UniFi", "Netzwerk-Controller", false, false},
	"pveproxy":                 {"Proxmox VE", "Virtualisierung", false, false},
	"libvirtd":                 {"libvirt", "Virtualisierung", false, false},
	"portainer":                {"Portainer", "Container-Verwaltung", false, false},
	"zabbix-server":            {"Zabbix", "Überwachung (Server)", false, false},
	"zabbix_server":            {"Zabbix", "Überwachung (Server)", false, false},
	"icinga2":                  {"Icinga", "Überwachung (Server)", false, false},
	"wazuh-manager":            {"Wazuh", "Sicherheitsüberwachung", false, false},
	"bacula-dir":               {"Bacula", "Datensicherung", false, false},
	"veeamservice":             {"Veeam", "Datensicherung", false, false},
	"proxmox-backup":           {"Proxmox Backup", "Datensicherung", false, false},
	"tailscaled":               {"Tailscale", "VPN (Tailscale)", true, true},
	"ollama":                   {"Ollama", "KI-Modelle", false, false},
	"llama-server":             {"llama.cpp", "KI-Modelle", false, false},
	"vllm":                     {"vLLM", "KI-Modelle", false, false},
	"open-webui":               {"Open WebUI", "KI-Oberfläche", false, false},
	"docker":                   {"Docker", "Container-Laufzeit", true, false},
	"dockerd":                  {"Docker", "Container-Laufzeit", true, false},
	"containerd":               {"containerd", "Container-Laufzeit", true, false},
	"podman":                   {"Podman", "Container-Laufzeit", true, false},
	"k3s":                      {"k3s", "Kubernetes", false, false},
	"kubelet":                  {"Kubernetes", "Kubernetes-Knoten", false, false},
	"snmpd":                    {"snmpd", "SNMP-Abfrage", true, false},
	"chronyd":                  {"chrony", "Zeitdienst", true, false},
	"chrony":                   {"chrony", "Zeitdienst", true, false},
	"ntpd":                     {"ntpd", "Zeitdienst", true, false},
	"ntp":                      {"ntpd", "Zeitdienst", true, false},
	"ninjarmm-agent":           {"NinjaOne", "Fernwartung", true, true},
	"ninjarmmagent":            {"NinjaOne", "Fernwartung", true, true},
	"zabbix-agent":             {"Zabbix-Agent", "Überwachung", true, true},
	"zabbix-agent2":            {"Zabbix-Agent", "Überwachung", true, true},
	"zabbix_agentd":            {"Zabbix-Agent", "Überwachung", true, true},
	"check-mk-agent":           {"Checkmk", "Überwachung", true, true},
	"cmk-agent-ctl":            {"Checkmk", "Überwachung", true, true},
	"node_exporter":            {"node_exporter", "Überwachung", true, true},
	"prometheus-node-exporter": {"node_exporter", "Überwachung", true, true},
	"telegraf":                 {"Telegraf", "Überwachung", true, true},
	"datadog-agent":            {"Datadog", "Überwachung", true, true},
	"wazuh-agent":              {"Wazuh", "Sicherheitsüberwachung", true, true},
	"ossec":                    {"Wazuh/OSSEC", "Sicherheitsüberwachung", true, true},
	"falcon-sensor":            {"CrowdStrike", "Virenschutz/EDR", true, true},
	"sentinelone":              {"SentinelOne", "Virenschutz/EDR", true, true},
	"mdatp":                    {"Defender for Endpoint", "Virenschutz/EDR", true, true},
	"teamviewerd":              {"TeamViewer", "Fernwartung", true, true},
	"teamviewer":               {"TeamViewer", "Fernwartung", true, true},
	"salt-minion":              {"Salt", "Konfigurationsverwaltung", true, true},
	"puppet":                   {"Puppet", "Konfigurationsverwaltung", true, true},
	"chef-client":              {"Chef", "Konfigurationsverwaltung", true, true},
	"landscape-client":         {"Landscape", "Fernwartung", true, true},
	"taniumclient":             {"Tanium", "Fernwartung", true, true},
	"ltsvcmon":                 {"ConnectWise Automate", "Fernwartung", true, true},
	"aemagent":                 {"Datto RMM", "Fernwartung", true, true},
	"veeamtransport":           {"Veeam", "Datensicherung", true, true},
	"qemu-guest-agent":         {"QEMU-Gastagent", "", true, false},
	"open-vm-tools":            {"VMware Tools", "", true, false},
	"vmtoolsd":                 {"VMware Tools", "", true, false},
	"ngt_guest_agent":          {"Nutanix Guest Tools", "", true, false},
	"nutanix-guest-agent":      {"Nutanix Guest Tools", "", true, false},
	// Windows-Dienste
	"w3svc":          {"IIS", "Webserver", false, false},
	"mssqlserver":    {"SQL Server", "Datenbank", false, false},
	"ntds":           {"Active Directory", "Domänencontroller", false, false},
	"dns":            {"DNS-Server", "DNS-Server", false, false},
	"dhcpserver":     {"DHCP-Server", "DHCP-Server", false, false},
	"msexchangeis":   {"Exchange", "Mailserver", false, false},
	"spooler":        {"Druckwarteschlange", "", true, false},
	"lanmanserver":   {"Dateifreigabe", "", true, false},
	"termservice":    {"Remotedesktop", "Remotedesktop", true, false},
	"wsusservice":    {"WSUS", "Update-Verteilung", false, false},
	"certsvc":        {"AD CS", "Zertifizierungsstelle", false, false},
	"vmms":           {"Hyper-V", "Virtualisierung", false, false},
	"winrm":          {"WinRM", "Administration", true, false},
	"sshd-windows":   {"OpenSSH", "Administration", true, false},
	"datevdienste":   {"DATEV", "DATEV-Anwendung", false, false},
	"veeambackupsvc": {"Veeam", "Datensicherung", false, false},
}

// optDirs: Verzeichnis → Verwaltungsprodukt.
var optDirs = map[string]string{
	"/opt/NinjaRMMAgent":   "NinjaOne",
	"/opt/datto":           "Datto RMM",
	"/opt/ltechagent":      "ConnectWise Automate",
	"/opt/connectwise":     "ConnectWise",
	"/opt/teamviewer":      "TeamViewer",
	"/opt/sentinelone":     "SentinelOne",
	"/opt/CrowdStrike":     "CrowdStrike",
	"/var/ossec":           "Wazuh/OSSEC",
	"/opt/veeam":           "Veeam",
	"/opt/zabbix":          "Zabbix-Agent",
	"/opt/checkmk":         "Checkmk",
	"/etc/check_mk":        "Checkmk",
	"/opt/Tanium":          "Tanium",
	"/opt/microsoft/mdatp": "Defender for Endpoint",
}

// lookup: Produkt zu einem Dienst-, Prozess- oder Imagenamen.
func lookup(name string) (product, bool) {
	n := strings.ToLower(name)
	n = strings.TrimSuffix(n, ".service")
	if i := strings.IndexByte(n, '@'); i > 0 { // wg-quick@wg0, openvpn@x
		n = n[:i]
	}
	if p, ok := known[n]; ok {
		return p, true
	}
	return product{}, false
}

// imageProduct: „docker.elastic.co/elasticsearch/elasticsearch:7.17.5“ → Produkt, Version.
func imageProduct(image string) (product, string, bool) {
	img := strings.ToLower(image)
	ver := ""
	if i := strings.LastIndexByte(img, ':'); i > strings.LastIndexByte(img, '/') {
		img, ver = img[:i], img[i+1:]
	}
	if i := strings.IndexByte(img, '@'); i >= 0 {
		img = img[:i]
	}
	parts := strings.Split(img, "/")
	base := parts[len(parts)-1]
	cands := []string{base, strings.TrimSuffix(base, "-oss"), strings.Split(base, "-")[0]}
	if len(parts) >= 2 { // portainer/agent → portainer
		cands = append(cands, parts[len(parts)-2])
	}
	for _, cand := range cands {
		if p, ok := known[cand]; ok {
			return p, ver, true
		}
	}
	return product{}, ver, false
}

// portNames: bekannte Zielports für Abhängigkeiten.
var portNames = map[int]string{
	21: "FTP", 22: "SSH", 25: "SMTP", 53: "DNS", 80: "HTTP", 88: "Kerberos", 110: "POP3", 123: "NTP",
	135: "RPC", 139: "SMB", 143: "IMAP", 389: "LDAP", 443: "HTTPS", 445: "SMB", 465: "SMTPS", 514: "Syslog",
	587: "SMTP", 636: "LDAPS", 993: "IMAPS", 995: "POP3S", 1433: "SQL Server", 1521: "Oracle", 2049: "NFS",
	3128: "Proxy", 3268: "AD-Katalog", 3306: "MySQL", 3389: "RDP", 5432: "PostgreSQL", 5672: "AMQP",
	5985: "WinRM", 5986: "WinRM", 6379: "Redis", 8080: "HTTP", 8443: "HTTPS", 9092: "Kafka",
	9200: "Elasticsearch", 11211: "memcached", 27017: "MongoDB",
}

// dbPorts: sollten nicht auf allen Schnittstellen lauschen.
var dbPorts = map[int]bool{1433: true, 3306: true, 5432: true, 6379: true, 9200: true, 9300: true, 11211: true, 27017: true, 5984: true, 8086: true}
