package world

import (
	"context"
	"testing"
)

// TestNoiseRange: Rauschen bleibt in 0 … 65535, auch bei negativen Stellen.
func TestNoiseRange(t *testing.T) {
	for i := int64(-500); i < 500; i += 7 {
		for _, f := range []func() int64{
			func() int64 { return vnoise(1, i*one/13, -i*one/7) },
			func() int64 { return fbm(99, i*one/38, i*one/5) },
		} {
			if v := f(); v < 0 || v > 65535 {
				t.Fatalf("Wert %d bei %d", v, i)
			}
		}
	}
}

// TestNoiseFixed: Festkomma ist auf jedem Rechner gleich (festgeschrieben).
func TestNoiseFixed(t *testing.T) {
	var sum int64
	for i := range int64(200) {
		sum += fbm(42, i*one/38, (200-i)*one/38)
	}
	if sum != 5931142 {
		t.Fatalf("Rauschen hat sich geändert: %d", sum)
	}
}

func TestGenerateCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Generate(ctx, 1, Huge); err == nil {
		t.Fatal("abgebrochene Erzeugung lieferte eine Welt")
	}
}

func TestRestoreRejectsUnknownGen(t *testing.T) {
	if _, err := Restore(1, Gen+1, Medium, nil, Point{}); err == nil {
		t.Fatal("unbekannte Fassung angenommen")
	}
}
