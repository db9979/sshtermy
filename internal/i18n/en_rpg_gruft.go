package i18n

// Deimelis, Meilenstein 8: Grüfte und Bosse.
func init() {
	for de, e := range map[string]string{
		"%s erhebt sich!":          "%s rises!",
		"%s hat %s besiegt. Sieg!": "%s has defeated %s. Victory!",
		"%s ist besiegt":           "%s is defeated",
		"%s ist gefallen. %s gehört wieder den Lebenden.": "%s has fallen. %s belongs to the living again.",
		"%s ruft Hilfe herbei (%s).":                      "%s calls for help (%s).",
		"< eine Ebene zurück":                             "< one level back up",
		"< hinaus ins Freie":                              "< out into the open",
		"> Gewölbe betreten (%d Ebenen)":                  "> enter the vaults (%d levels)",
		"> weiter in die Tiefe":                           "> deeper down",
		"Dort wartet %s.":                                 "%s waits there.",
		"Du betrittst die Gewölbe von %s (%s Ebenen). Die Fackel reicht nicht weit.": "You enter the vaults of %s (%s levels). The torch does not reach far.",
		"Du verlässt %s und atmest frische Luft.":                                    "You leave %s and breathe fresh air.",
		"Ebene %d von %d":                        "Level %d of %d",
		"Ebene %s von %s.":                       "Level %s of %s.",
		"Eine alte Truhe: %s Salz und mehr.":     "An old chest: %s salt and more.",
		"Ganz unten wartet ein Herr mit Siegel.": "A lord with a seal waits at the very bottom.",
		"Ganz unten wartet ein Wächter.":         "A guardian waits at the very bottom.",
		"Ganz unten wartet der König.":           "The king waits at the very bottom.",
		"Wächter: %s, Stufe %d":                  "Guardian: %s, level %d",
		"%s (Wächter)":                           "%s (guardian)",
		"Der Wächter von %s ist gefallen: %s. Ein Siegel trug er nicht.": "The guardian of %s has fallen: %s. It carried no seal.",
		"Gewölbe: Ruinen und Türme haben Ebenen mit Truhen und ganz unten einen Herrn, der Hilfe ruft, wenn es eng wird. Gegner sieht man nur im Fackelschein. Der fernste Turm gehört dem Salzlosen König: wer ihn besiegt, gewinnt den Lauf.": "Vaults: ruins and towers have levels with chests and, at the very bottom, a lord who calls for help when pressed. Foes are only seen in torchlight. The farthest tower belongs to the Saltless King: whoever defeats him wins the run.",
		"Gruft · %s · Ebene %d/%d": "Crypt · %s · level %d/%d",
		"Gruft":                    "Crypt",
		"Hat %s besiegt. Die Gräber dieser Welt behalten ihr Salz.": "Defeated %s. The graves of this world keep their salt.",
		"Herr: %s, Stufe %d": "Lord: %s, level %d",
		"Hier gibt es keinen Weg hinab. Gewölbe haben nur Ruinen und Türme.": "There is no way down here. Only ruins and towers have vaults.",
		"Hier ist keine Treppe.": "There are no stairs here.",
		"Sieg! Der Lauf steht in den Hallen. Hybridklassen sind jetzt frei.": "Victory! The run stands in the halls. Hybrid classes are now unlocked.",
		"Ruhm für %s": "Glory to %s",
		"Sieg":        "Victory",
		"Stufe %d":    "Level %d",
		"an Ruine oder Turm: Gewölbe betreten, Treppen hinab und hinauf": "at a ruin or tower: enter the vaults, stairs down and up",
		"bezwang %d Herren der Grüfte":                                   "overcame %d lords of the crypts",
		"hinab":                                                          "down",
		"hinauf":                                                         "up",
	} {
		en[de] = e
	}
}
