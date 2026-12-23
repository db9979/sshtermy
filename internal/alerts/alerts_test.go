package alerts

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAlertmanager(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/alerts" || r.URL.Query().Get("silenced") != "false" {
			t.Errorf("Pfad %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer geheim" {
			t.Errorf("Token fehlt: %q", r.Header.Get("Authorization"))
		}
		io.WriteString(w, `[{"labels":{"alertname":"HostDown","instance":"web1.example.org:9100","severity":"critical"},
			"annotations":{"summary":"web1 antwortet nicht"},"startsAt":"2026-12-23T10:00:00Z","status":{"state":"active"}},
			{"labels":{"alertname":"Still","instance":"db:9100"},"status":{"state":"suppressed"}}]`)
	}))
	defer srv.Close()
	got, err := Fetch(context.Background(), Source{Kind: Alertmanager, URL: srv.URL + "/", Token: "geheim"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "HostDown" || got[0].Severity != Crit || got[0].Summary != "web1 antwortet nicht" {
		t.Fatalf("%+v", got)
	}
	if got[0].Hosts[0] != "web1.example.org:9100" || got[0].Since.IsZero() {
		t.Fatalf("%+v", got[0])
	}
}

func TestPrometheusOnlyFiring(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "ich" || p != "pw" {
			t.Errorf("Basic-Anmeldung fehlt")
		}
		io.WriteString(w, `{"status":"success","data":{"alerts":[
			{"labels":{"alertname":"DiskFull","instance":"10.0.0.5:9100","severity":"warning"},"annotations":{"description":"/var 95 %"},"state":"firing","activeAt":"2026-12-23T09:00:00Z"},
			{"labels":{"alertname":"Bald","instance":"10.0.0.5:9100"},"state":"pending"}]}}`)
	}))
	defer srv.Close()
	got, err := Fetch(context.Background(), Source{Kind: Prometheus, URL: srv.URL, Token: "ich:pw"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Severity != Warn || got[0].Summary != "/var 95 %" {
		t.Fatalf("%+v", got)
	}
}

func TestZabbix(t *testing.T) {
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zabbix/api_jsonrpc.php" {
			t.Errorf("Pfad %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("Token fehlt")
		}
		var req struct {
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		methods = append(methods, req.Method)
		switch req.Method {
		case "trigger.get":
			if req.Params["only_true"] != true {
				t.Errorf("only_true fehlt")
			}
			io.WriteString(w, `{"jsonrpc":"2.0","result":[{"triggerid":"42","description":"Load hoch auf sw-core","comments":"",
				"priority":"4","lastchange":"1766480000","hosts":[{"hostid":"7","host":"sw-core","name":"Core-Switch"}]}],"id":1}`)
		case "host.get":
			io.WriteString(w, `{"jsonrpc":"2.0","result":[{"hostid":"7","interfaces":[{"ip":"192.168.1.2","dns":""}]}],"id":1}`)
		}
	}))
	defer srv.Close()
	got, err := Fetch(context.Background(), Source{Kind: Zabbix, URL: srv.URL + "/zabbix", Token: "tok"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(methods, ",") != "trigger.get,host.get" {
		t.Fatalf("Aufrufe %v", methods)
	}
	a := got[0]
	if a.Severity != Crit || a.SevText != "High" || strings.Join(a.Hosts, ",") != "sw-core,Core-Switch,192.168.1.2" {
		t.Fatalf("%+v", a)
	}
	if !strings.Contains(a.Link, "/zabbix/zabbix.php?action=problem.view") {
		t.Fatalf("Link %s", a.Link)
	}
}

func TestZabbixError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"jsonrpc":"2.0","error":{"code":-32602,"message":"Invalid params.","data":"Not authorized."},"id":1}`)
	}))
	defer srv.Close()
	_, err := Fetch(context.Background(), Source{Kind: Zabbix, URL: srv.URL + "/api_jsonrpc.php"})
	if err == nil || !strings.Contains(err.Error(), "Not authorized") {
		t.Fatalf("%v", err)
	}
}

func TestDenied(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer srv.Close()
	if _, err := Fetch(context.Background(), Source{Kind: Alertmanager, URL: srv.URL}); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("%v", err)
	}
	if err := (Source{Kind: Prometheus, URL: "ftp://x"}).Check(); err == nil {
		t.Fatal("ftp angenommen")
	}
}

func TestNorm(t *testing.T) {
	for in, want := range map[string]string{
		"web1.Example.org:9100": "web1.example.org",
		"[fe80::1]:9100":        "fe80::1",
		"https://web1/metrics":  "web1",
		"10.0.0.5":              "10.0.0.5",
		"root@db.example.org.":  "db.example.org",
		" fe80::1 ":             "fe80::1",
	} {
		if got := Norm(in); got != want {
			t.Errorf("Norm(%q) = %q, will %q", in, got, want)
		}
	}
}

func TestMatch(t *testing.T) {
	list := []Alert{
		{Name: "a", Hosts: []string{"web1.example.org:9100"}, Severity: Warn},
		{Name: "b", Hosts: []string{"10.0.0.5:9100"}, Severity: Crit},
		{Name: "c", Hosts: []string{"app.other.net"}}, // kurzer Name „app“ zweimal → nicht raten
		{Name: "d", Hosts: []string{"fremd"}},
		{Name: "e", Hosts: []string{"db"}}, // kurz ↔ lang
	}
	targets := []Target{
		{ID: "w", Names: []string{"web1", "web1.example.org"}},
		{ID: "x", Names: []string{"backup", "10.0.0.5"}},
		{ID: "p1", Names: []string{"app.one.net"}},
		{ID: "p2", Names: []string{"app.two.net"}},
		{ID: "d", Names: []string{"db.example.org"}},
	}
	m := Match(list, targets)
	if len(m["w"]) != 1 || m["w"][0].Name != "a" {
		t.Errorf("w: %+v", m["w"])
	}
	if len(m["x"]) != 1 || m["x"][0].Name != "b" {
		t.Errorf("x: %+v", m["x"])
	}
	if len(m["d"]) != 1 || m["d"][0].Name != "e" {
		t.Errorf("d: %+v", m["d"])
	}
	if len(m[""]) != 2 {
		t.Errorf("ohne Host: %+v", m[""])
	}
	if Worst(nil) != -1 || Worst(list) != Crit {
		t.Error("Worst")
	}
}
