package i18n

// Desktop öffnen (RDP/VNC) und In VS Code öffnen.
func init() {
	for de, e := range map[string]string{
		" VS Code fragt selbst nach dem Passwort bzw. nimmt den SSH-Agenten (eingebettete Schlüssel bleiben in sshTermy).": " VS Code asks for the password itself or uses the SSH agent (embedded keys stay in sshTermy).",
		" · direkt":   " · direct",
		" · über SSH": " · via SSH",
		"%s für %s geöffnet, verschlüsselt über SSH (%s). Der Tunnel schließt sich, wenn das Fenster zu ist.": "%s for %s opened, encrypted via SSH (%s). The tunnel closes once the window is closed.",
		"%s für %s geöffnet.": "%s for %s opened.",
		"%s für %s: %v":       "%s for %s: %v",
		"%s hat keinen Desktop (Feld „Desktop“ in der Verbindung)": "%s has no desktop (field \"Desktop\" in the connection)",
		"%s öffnet sich in VS Code (ssh %s).":                      "%s is opening in VS Code (ssh %s).",
		"%s: verbinde %s für den Desktop …":                        "%s: connecting %s for the desktop …",
		"Desktop":                                                  "Desktop",
		"Desktop ":                                                 "Desktop ",
		"Desktop öffnen (RDP/VNC)":                                 "Open desktop (RDP/VNC)",
		"Desktop öffnen (RDP/VNC) · leer = Windows per RDP, sonst VNC, verschlüsselt durch SSH · z. B. „vnc:5901“, „rdp:3390 direkt“ oder „aus“": "Open desktop (RDP/VNC) · empty = Windows via RDP, otherwise VNC, encrypted through SSH · e.g. \"vnc:5901\", \"rdp:3390 direct\" or \"off\"",
		"Desktop-Tunnel: %v":              "Desktop tunnel: %v",
		"Desktop: Port „%s“ ist ungültig": "Desktop: port \"%s\" is invalid",
		"Desktop: „%s“ verstehe ich nicht (Beispiele: rdp, vnc:5901, rdp:3390 direkt, aus)":         "Desktop: \"%s\" not understood (examples: rdp, vnc:5901, rdp:3390 direct, off)",
		"Für Remotedesktop braucht der Mac die kostenlose „Windows App“ von Microsoft (App Store).": "For Remote Desktop the Mac needs Microsoft's free \"Windows App\" (App Store).",
		"In VS Code öffnen": "Open in VS Code",
		"In VS Code öffnen geht nur mit SSH-Verbindungen": "Open in VS Code only works with SSH connections",
		"Jump-Host von %s nicht gefunden":                 "Jump host of %s not found",
		"Jump-Host-Schleife":                              "Jump host loop",
		"Kein Remotedesktop-Programm gefunden. Bitte z. B. Remmina oder FreeRDP installieren.":         "No Remote Desktop program found. Please install e.g. Remmina or FreeRDP.",
		"Kein VNC-Programm gefunden. Bitte z. B. Remmina oder TigerVNC (vncviewer) installieren.":      "No VNC program found. Please install e.g. Remmina or TigerVNC (vncviewer).",
		"Kein VNC-Programm gefunden. Bitte z. B. TigerVNC, RealVNC Viewer oder TightVNC installieren.": "No VNC program found. Please install e.g. TigerVNC, RealVNC Viewer or TightVNC.",
		"Netzwerkgeräte lassen sich nicht in VS Code öffnen":                                           "Network devices can't be opened in VS Code",
		"Ordner in VS Code öffnen":                "Open folder in VS Code",
		"VS Code geöffnet.":                       "VS Code opened.",
		"VS Code nicht gefunden (Befehl „code“).": "VS Code not found (command \"code\").",
		"VS Code nicht gefunden. Bitte VS Code mit der Erweiterung „Remote - SSH“ installieren.": "VS Code not found. Please install VS Code with the \"Remote - SSH\" extension.",
		"VS Code verbindet sich selbst (Erweiterung „Remote - SSH“) und liest dafür ~/.ssh/config.\n\nsshTermy legt die Verbindung deshalb in ~/.ssh/sshtermy_config an (ohne Passwörter) und trägt oben in ~/.ssh/config einmal die Zeile „Include sshtermy_config“ ein. Deine übrigen Einträge bleiben unverändert.\n\nWeiter?": "VS Code connects by itself (\"Remote - SSH\" extension) and reads ~/.ssh/config for that.\n\nSo sshTermy writes the connection to ~/.ssh/sshtermy_config (no passwords) and adds the line \"Include sshtermy_config\" once at the top of ~/.ssh/config. Your other entries stay unchanged.\n\nContinue?",
		"VS Code: ": "VS Code: ",
		"Verbindungen über einen Vermittler kann VS Code nicht öffnen (VS Code verbindet selbst mit OpenSSH)": "VS Code can't open connections via a relay (VS Code connects by itself with OpenSSH)",
		"automatisch": "automatic",
		"Desktop öffnen (RDP/VNC, durch SSH getunnelt)":        "open desktop (RDP/VNC, tunneled through SSH)",
		"in VS Code öffnen (Remote-SSH, Ordner des Terminals)": "open in VS Code (Remote-SSH, folder of the terminal)",
	} {
		en[de] = e
	}
}
