package i18n

// Deimelis: Schreine und Anführer.
func init() {
	for de, e := range map[string]string{
		"%s (Anführer)": "%s (leader)",
		"%s blinzelt und steht plötzlich neben dir.":                  "%s blinks and is suddenly standing next to you.",
		"%s trinkt dein Blut und heilt %s.":                           "%s drinks your blood and heals %s.",
		"+%d %% Erfahrung":                                            "+%d%% experience",
		"Dafür hast du nicht genug Salz.":                             "You do not have enough salt for that.",
		"Das würdest du nicht überleben.":                             "You would not survive that.",
		"Der Anführer ist gefallen (%s). Er hatte etwas Gutes dabei.": "The leader has fallen (%s), and was carrying something good.",
		"Der Schrein schweigt jetzt.":                                 "The shrine is silent now.",
		"Die Wunden schließen sich: %s heilt %s.":                     "The wounds close: %s heals %s.",
		"Die Würfel zeigen zwei Sechsen. In der Nische liegt etwas.":  "The dice show two sixes. Something lies in the niche.",
		"Dornen! %s verletzt dich mit %s.":                            "Thorns! %s hurts you for %s.",
		"Du spürst es in den Knochen: %s.":                            "You feel it in your bones: %s.",
		"Ein Anführer! %s: %s.":                                       "A leader! %s: %s.",
		"Enter Schrein ansehen":                                       "Enter Look at the shrine",
		"Enter beten · Esc weitergehen":                               "Enter pray · Esc walk on",
		"Esc weitergehen":                                             "Esc walk on",
		"Hält %d Kämpfe. Jeder Schrein wirkt nur einmal.":             "Lasts %d fights. Every shrine works only once.",
		"Im Fackelschein steht ein Altar: %s.":                        "An altar stands in the torchlight: %s.",
		"Jeder Schrein wirkt nur einmal.":                             "Every shrine works only once.",
		"Löst ab: %s (%s)":                                            "Replaces: %s (%s)",
		"Vorbei: %s.":                                                 "Over: %s.",
		"noch %d Kämpfe":                                              "%d fights left",
		"noch 1 Kampf":                                                "1 fight left",
		"−%d Lebenspunkte (du hast %d)":                               "−%d health (you have %d)",
		"−%d Salz (du hast %d)":                                       "−%d salt (you have %d)",
	} {
		en[de] = e
	}
}
