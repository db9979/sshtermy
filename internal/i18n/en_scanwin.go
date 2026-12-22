package i18n

// Netzwerk-Scan findet auch Windows-Server (WinRM, Remotedesktop).
func init() {
	for de, e := range map[string]string{
		"SSH, Standard 22": "SSH, default 22",
		"auch WinRM (5985/5986) und Remotedesktop (3389) prüfen": "also check WinRM (5985/5986) and Remote Desktop (3389)",
		"Windows-Benutzer": "Windows user",
		"für PowerShell-Verbindungen, z. B. Administrator oder FIRMA\\name (leer = Benutzer oben)": "for PowerShell connections, e.g. Administrator or CORP\\name (empty = user above)",
		"neues Gerät":                                              "new device",
		"neue Geräte":                                              "new devices",
		", %d nur mit Remotedesktop":                               ", %d with Remote Desktop only",
		", davon %d als PowerShell (WinRM)":                        ", %d of them as PowerShell (WinRM)",
		" · nur Remotedesktop, nicht verbindbar":                   " · Remote Desktop only, can't connect",
		" · als PowerShell":                                        " · as PowerShell",
		"  Keine neuen Geräte: alle Funde sind schon gespeichert.": "  No new devices: everything found is already saved.",
		"  Keine Geräte gefunden. Subnetz oder Port prüfen (r).":   "  No devices found. Check the subnet or port (r).",
		"Windows: WinRM wird als PowerShell-Verbindung angelegt (Passwort beim Verbinden).\nRechner mit nur Remotedesktop (RDP) werden angezeigt, aber nicht angelegt.": "Windows: WinRM is created as a PowerShell connection (password when connecting).\nMachines with only Remote Desktop (RDP) are listed but not created.",
	} {
		en[de] = e
	}
}
