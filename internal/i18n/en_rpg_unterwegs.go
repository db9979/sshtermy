package i18n

// Deimelis: Ereignisse unterwegs.
var enRPGUnterwegs = map[string]string{
	"%+d %% Kraft":                    "%+d %% power",
	"%+d %% Leben":                    "%+d %% health",
	"+%d Erfahrung":                   "+%d experience",
	", du hast nur %d":                ", you only have %d",
	"Davon hörst du vielleicht noch.": "You may hear of this again.",
	"Einige Tage später: ":            "Some days later: ",
	"Probe auf %s, Chance %d %%":      "%s check, %d %% chance",
	"gelingt sicher":                  "always works",
	"gelungen":                        "succeeded",
	"kostet %d Salz":                  "costs %d salt",
	"misslungen":                      "failed",
	"unterwegs":                       "on the road",
	"↑↓ wählen · Enter entscheiden · Esc weitergehen": "↑↓ choose · Enter decide · Esc walk on",
}

func init() {
	for k, v := range enRPGUnterwegs {
		en[k] = v
	}
}
