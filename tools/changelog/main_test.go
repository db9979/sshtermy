package main

import (
	"strings"
	"testing"
)

func TestNewsSection(t *testing.T) {
	body := "<!-- claude -->\n## Zusammenfassung\n- intern umgebaut\n\n## Was ist neu\n<!-- Hinweis -->\n- Changelog in der App\n* Neustart nach Update\n\n## Test\n- go test\n"
	items, found := newsSection(body)
	if !found || len(items) != 2 || items[0] != "Changelog in der App" || items[1] != "Neustart nach Update" {
		t.Fatalf("%v %v", found, items)
	}
	items, found = newsSection("## Was ist neu\n- intern\n")
	if !found || len(items) != 0 {
		t.Fatalf("intern: %v %v", found, items)
	}
	if _, found = newsSection("## Summary\n- x\n"); found {
		t.Fatal("ohne Abschnitt")
	}
}

func TestNoRelease(t *testing.T) {
	for f, want := range map[string]bool{
		"docs/bilder/a.png": true, "site/index.html": true, "Formula/sshtermy.rb": true,
		"README.md": true, "internal/ui/app.go": false, "packaging/deb.sh": false,
	} {
		if noRelease(f) != want {
			t.Errorf("%s: %v", f, !want)
		}
	}
}

// TestSecretItems: Deimelis ist ein Easter Egg und taucht im Changelog nie auf.
func TestSecretItems(t *testing.T) {
	gh := &github{}
	if got := itemsFor(commit{subject: "Deimelis: neue Beute (#252)"}, gh); len(got) != 0 {
		t.Errorf("verraten: %v", got)
	}
	if got := itemsFor(commit{subject: "Merge pull request #1 from x", body: "Deimelis M3"}, gh); len(got) != 0 {
		t.Errorf("verraten: %v", got)
	}
	if got := itemsFor(commit{subject: "Fenster ruhiger (#2)"}, gh); len(got) != 1 {
		t.Errorf("fehlt: %v", got)
	}
}

// TestReleaseNotesWindows: Jedes Release erklärt Windows-Nutzern Unblock-File
// für alle drei .exe und den Abgleich mit checksums.txt.
func TestReleaseNotesWindows(t *testing.T) {
	n := releaseNotes(nil)
	for _, want := range []string{"## Was ist neu\n\n- " + nothingNew, "Unblock-File", "Get-FileHash", "checksums.txt",
		"sshtermy_windows_amd64.exe", "sshtermy_windows_arm64.exe", "sshtermy_windows_386.exe", "Zulassen", "Unblock"} {
		if !strings.Contains(n, want) {
			t.Errorf("fehlt: %q", want)
		}
	}
}
