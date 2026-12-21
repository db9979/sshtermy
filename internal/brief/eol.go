package brief

import (
	"strings"
	"time"
)

// Support: Herstellersupport eines Betriebssystems.
type Support struct {
	Known  bool
	End    time.Time // Ende der normalen Sicherheitsupdates
	ExtEnd time.Time // Ende der Verlängerung (Ubuntu Pro/ESM, Debian LTS)
	Ext    string    // Name der Verlängerung
}

// Ende-Daten (Quelle: endoflife.date und Herstellerseiten, Stand 12/2026).
// Neue Versionen hier nachtragen; unbekannte Versionen zeigen nichts an.
var eolTable = map[string]map[string][3]string{
	"ubuntu": {
		"16.04": {"2021-04-02", "2026-04-02", "Ubuntu Pro"},
		"18.04": {"2023-05-31", "2028-04-26", "Ubuntu Pro"},
		"20.04": {"2025-05-31", "2030-04-23", "Ubuntu Pro"},
		"22.04": {"2027-06-01", "2032-04-21", "Ubuntu Pro"},
		"24.04": {"2029-05-31", "2034-04-25", "Ubuntu Pro"},
		"24.10": {"2025-07-10", "", ""},
		"25.04": {"2026-01-15", "", ""},
		"25.10": {"2026-07-09", "", ""},
		"26.04": {"2031-05-29", "2036-04-23", "Ubuntu Pro"},
		"26.10": {"2027-07-15", "", ""},
	},
	"debian": {
		"9":  {"2020-07-06", "2022-06-30", "Debian LTS"},
		"10": {"2022-09-10", "2024-06-30", "Debian LTS"},
		"11": {"2024-08-14", "2026-08-31", "Debian LTS"},
		"12": {"2026-06-10", "2028-06-30", "Debian LTS"},
		"13": {"2028-08-09", "2030-06-30", "Debian LTS"},
	},
	"rhel": {
		"7":  {"2024-06-30", "2028-06-30", "ELS"},
		"8":  {"2029-05-31", "2032-05-31", "ELS"},
		"9":  {"2032-05-31", "2035-05-31", "ELS"},
		"10": {"2035-05-31", "", ""},
	},
	"centos": {
		"7": {"2024-06-30", "", ""},
		"8": {"2021-12-31", "", ""},
		"9": {"2027-05-31", "", ""}, // CentOS Stream 9
	},
	"sles": {
		"12": {"2024-10-31", "2027-10-31", "LTSS"},
		"15": {"2031-07-31", "2034-07-31", "LTSS"},
	},
	"alpine": {
		"3.17": {"2024-11-22", "", ""},
		"3.18": {"2025-05-09", "", ""},
		"3.19": {"2025-11-01", "", ""},
		"3.20": {"2026-04-01", "", ""},
		"3.21": {"2026-11-01", "", ""},
		"3.22": {"2027-05-01", "", ""},
		"3.23": {"2027-11-01", "", ""},
		"3.24": {"2028-06-01", "", ""},
	},
	"windows": {
		"2008":    {"2020-01-14", "", ""},
		"2008 R2": {"2020-01-14", "", ""},
		"2012":    {"2023-10-10", "2026-10-13", "ESU"},
		"2012 R2": {"2023-10-10", "2026-10-13", "ESU"},
		"2016":    {"2027-01-12", "", ""},
		"2019":    {"2029-01-09", "", ""},
		"2022":    {"2031-10-14", "", ""},
		"2025":    {"2034-11-14", "", ""},
	},
}

// rhelLike: gleiche Daten wie RHEL.
var rhelLike = map[string]bool{"rhel": true, "rocky": true, "almalinux": true, "ol": true}

// SupportFor: Supportdaten zu os-release ID und VERSION_ID.
func SupportFor(id, ver string) Support {
	id = strings.ToLower(id)
	if rhelLike[id] {
		id = "rhel"
	}
	if id == "sles" || id == "sled" || id == "opensuse-leap" {
		id = "sles"
	}
	t, ok := eolTable[id]
	if !ok {
		return Support{}
	}
	keys := []string{ver}
	switch id {
	case "debian", "rhel", "centos", "sles":
		keys = append(keys, strings.Split(ver, ".")[0])
	case "alpine":
		if p := strings.Split(ver, "."); len(p) >= 2 {
			keys = append(keys, p[0]+"."+p[1])
		}
	}
	for _, k := range keys {
		if d, ok := t[k]; ok {
			s := Support{Known: true, Ext: d[2]}
			s.End, _ = time.Parse("2006-01-02", d[0])
			if d[1] != "" {
				s.ExtEnd, _ = time.Parse("2006-01-02", d[1])
			}
			return s
		}
	}
	return Support{}
}
