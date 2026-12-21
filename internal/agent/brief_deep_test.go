package agent

import (
	"context"
	"strings"
	"testing"
)

func TestBriefDeepNextFilters(t *testing.T) {
	a, seen := fakeSeen(t, `{"befehle":["cat /etc/nginx/sites-enabled/shop","rm -rf /tmp/x","sudo cat /etc/shadow","cat /root/.ssh/id_rsa","ss -tnp"]}`)
	st, err := a.BriefDeepNext(context.Background(), "os=Ubuntu\nDB_PASSWORD=geheim123\n", nil, Context{Host: "web01"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if st.Done || len(st.Commands) != 2 || st.Commands[0] != "cat /etc/nginx/sites-enabled/shop" || st.Commands[1] != "ss -tnp" {
		t.Fatalf("Befehle: %+v", st)
	}
	if len(st.Dropped) != 3 {
		t.Fatalf("verworfen: %q", st.Dropped)
	}
	for _, s := range *seen {
		if strings.Contains(s, "geheim123") {
			t.Fatal("Geheimnis an die KI")
		}
	}
	b, _ := fakeSeen(t, `{"fertig":true,"datenfluss":"Shop schreibt nach db01.","abhaengigkeiten":[{"rolle":"PostgreSQL","ziel":"db01:5432"}],"auffaelligkeiten":["Backup nur lokal"]}`)
	st, err = b.BriefDeepNext(context.Background(), "x", []DeepRun{{Cmd: "ss -tnp", Out: "ESTAB"}}, Context{}, true)
	if err != nil || !st.Done || st.Flow == "" || len(st.Deps) != 1 || st.Deps[0][1] != "db01:5432" || len(st.Notes) != 1 {
		t.Fatalf("Ergebnis: %+v %v", st, err)
	}
}
