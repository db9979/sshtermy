package content

// Parley: Gespräche mit fast allem (reden.json, Generator reden-gen.py).
type Parley struct {
	Foes   map[string]Text   `json:"foes"` // Gegner → was er sagt
	Yes    map[string]Text   `json:"yes"`  // Fraktion → zieht ab ("" = übrige)
	No     map[string]Text   `json:"no"`   // Fraktion → bleibt ("herr" = Endgegner)
	Things map[string][]Text `json:"things"`
}
