//go:build race

package game

// raceBuild: mit -race gebaut; die langen Spielsimulationen laufen dann
// nicht (sie sind einläufig, der Race-Detektor fände nichts, bräuchte aber
// Minuten).
const raceBuild = true
