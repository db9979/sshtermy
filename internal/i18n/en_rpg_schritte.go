package i18n

// Deimelis: Rundgang „Erste Schritte“.
var enRPGSchritte = map[string]string{
	"Der erste Gegner": "The first enemy",
	"Geh ein paar Schritte weiter ins Freie. Etwas Kleines schleicht dort herum und ist leicht zu schlagen. Im Kampf steht hier oben, was gerade klug ist.": "Walk a few steps further into the open. Something small is prowling there and is easy to beat. During the fight, the wise move is shown at the top.",
	"Beute anlegen": "Put on your loot",
	"Du trägst neue Beute bei dir. i öffnet das Inventar. Was besser ist als das Angelegte, ist dort markiert, Enter legt es an.": "You are carrying new loot. i opens the inventory. Anything better than what you wear is marked there, Enter puts it on.",
	"Ein Talent wählen": "Choose a talent",
	"Ein Talentpunkt ist frei. t öffnet den Baum. Jedes Talent verändert, wie du kämpfst; nichts davon ist eine Falle.": "You have a talent point to spend. t opens the tree. Every talent changes how you fight; none of them is a trap.",
	"Ein Ort mit Leuten": "A place with people",
	"Der nächste Ort ist %s. Auf der Übersicht m kannst du ihn anklicken, dann läuft der Held von selbst hin. Betreten gibt dir Händler, Heiler und Gerüchte.": "The nearest place is %s. On the overview m you can click it and the hero walks there on their own. Inside you find traders, healers and rumours.",
	"Jemanden ansprechen": "Talk to someone",
	"Betritt einen Ort und geh auf eine Person zu, das spricht sie an. Viele haben einen Auftrag, und ≡ ist der Anschlag mit weiteren.": "Enter a place and walk up to a person to talk to them. Many have a quest, and ≡ is the notice board with more.",
	"Die erste Gruft": "The first crypt",
	"Unter Ruinen liegen Grüfte mit Truhen und den stärksten Gegnern. Die nächste ist %s. Dort führt > hinab.": "Below ruins lie crypts with chests and the strongest enemies. The nearest is %s. There, > leads down.",
	"Unter der Erde": "Below ground",
	"Gegner bewegen sich, wenn du dich bewegst. Truhen lohnen sich, Schreine auch. < führt wieder hinaus, sobald es eng wird.": "Enemies move when you move. Chests are worth it, and so are shrines. < leads back out as soon as things get tight.",
	"Rasten": "Rest",
	". rastet und gibt Leben und Kraft zurück. Damit kennst du alles Nötige. F1 zeigt alle Tasten, F10 parkt das Spiel, gespeichert wird von selbst.": ". rests and restores health and strength. Now you know all you need. F1 shows all keys, F10 parks the game, saving happens by itself.",
	"a nimmt alles auf, Enter nur das Gewählte. Esc geht weiter.":                                                                                     "a takes everything, Enter only the selected item. Esc moves on.",
	"Geh auf eine Person zu oder klick sie an. Im Gespräch wählst du mit ↑↓ und Enter. Esc verlässt den Ort.":                                         "Walk up to a person or click them. In a conversation, choose with ↑↓ and Enter. Esc leaves the place.",
	"Du stehst auf !!: dort schlägt es gleich ein. Geh jetzt einen Schritt zur Seite.":                                                                "You are standing on !!: a blow is about to land there. Step aside now.",
	"Dein Leben ist knapp. i öffnet das Inventar für einen Trank, über den linken Rand fliehst du.":                                                   "Your health is low. i opens the inventory for a potion, and you flee over the left edge.",
	"Er steht neben dir. Geh auf ihn zu oder klick ihn an, das ist dein Schlag.":                                                                      "It is right next to you. Walk into it or click it, that is your strike.",
	"Geh auf den Gegner zu, jeder Schritt ist ein Zug. f schießt oder zaubert aus der Ferne.":                                                         "Walk towards the enemy, every step is a turn. f shoots or casts from afar.",
	"Die ersten Schritte sind getan. Zum Dank liegen zwei Heiltränke und ein Beutel Salz in deinem Gepäck.":                                           "The first steps are done. As thanks, two healing potions and a pouch of salt are in your pack.",
}

func init() {
	for k, v := range enRPGSchritte {
		en[k] = v
	}
}
