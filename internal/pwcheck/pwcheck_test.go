package pwcheck

import (
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	bad := []string{
		"kurz",
		"elf-zeichen",       // 11 < 12
		"passwordpassword",  // Wiederholung
		"aaaaaaaaaaaaaaaa",  // ein Zeichen
		"1234567890123",     // Folge (fast)
		"abcdefghijklmnop",  // Folge
		"zyxwvutsrqponm",    // rückwärts
		"PuppyLove123",      // Leak-Liste, Groß/klein egal
		"  qwertyuiop123  ", // Leak-Liste mit Leerzeichen außen
	}
	for _, pw := range bad {
		if Check([]byte(pw), MinMaster) == nil {
			t.Errorf("%q angenommen", pw)
		}
	}
	good := []string{"pferd batterie heftklammer", "Ostsee-Möwe-17-Laterne", Generate()}
	for _, pw := range good {
		if err := Check([]byte(pw), MinShared); err != nil {
			t.Errorf("%q abgelehnt: %v", pw, err)
		}
	}
	// Länge zählt Zeichen, nicht Bytes: 12 Umlaute sind 24 Bytes, aber zu kurz für 15.
	if Check([]byte(strings.Repeat("äöü", 4)), MinShared) == nil {
		t.Error("Bytes statt Zeichen gezählt")
	}
}

func TestCommonListLoaded(t *testing.T) {
	if !isCommon("puppylove123") || isCommon("pferd batterie heftklammer") {
		t.Fatal("Sperrliste falsch geladen")
	}
	if len(commonSet) < 5000 {
		t.Fatalf("Sperrliste zu klein: %d", len(commonSet))
	}
}

func TestGenerate(t *testing.T) {
	a, b := Generate(), Generate()
	if a == b || len(a) != 19 {
		t.Fatalf("%q %q", a, b)
	}
}
