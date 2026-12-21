package brief

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Änderungen werden ohne Sprache gespeichert: nach dem Sprachwechsel steht
// der Text in der neuen Sprache. Alte Steckbriefe (nur Sätze) bleiben lesbar.
func TestChangesFollowLanguage(t *testing.T) {
	defer i18n.Set(i18n.DE)
	prev, cur := dmarc(t), dmarc(t)
	cur.Running = append(cur.Running, "nginx")
	cur.CPUs = prev.CPUs + 2
	stored := cur.Store()
	stored.Delta = Diff(prev, cur)
	raw, _ := json.Marshal(stored)
	var back Brief
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	de := strings.Join(back.ChangeLines(), "\n")
	if !strings.Contains(de, "+ Dienst nginx") {
		t.Fatalf("deutsch: %s", de)
	}
	i18n.Set(i18n.EN)
	en := strings.Join(back.ChangeLines(), "\n")
	if strings.Contains(en, "Dienst") || !strings.Contains(en, "nginx") {
		t.Fatalf("englisch: %s", en)
	}
	old := Brief{Changes: []string{"+ Dienst alt"}}
	if !old.HasChanges() || old.ChangeLines()[0] != "+ Dienst alt" {
		t.Fatal("altes Format nicht lesbar")
	}
}

// Store() verwirft Procs, die daraus erkannten Agenten bleiben aber für
// „Verwaltung“ erhalten.
func TestStoreKeepsProcAgents(t *testing.T) {
	b := &Brief{Kind: KindLinux, Procs: []string{"zabbix_agentd", "bash"}}
	Finish(b, nil, nil, time.Now())
	want := strings.Join(b.Manage, ",")
	if !strings.Contains(want, "Zabbix") {
		t.Fatalf("frisch: %v", b.Manage)
	}
	s := b.Store()
	raw, _ := json.Marshal(s)
	var back Brief
	_ = json.Unmarshal(raw, &back)
	if back.Procs != nil {
		t.Fatal("Procs gespeichert")
	}
	Finish(&back, nil, nil, time.Now())
	if strings.Join(back.Manage, ",") != want {
		t.Fatalf("gespeichert: %v, frisch: %v", back.Manage, want)
	}
}
