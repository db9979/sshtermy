package liveinv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// Testvektor „get-vanilla“ aus der AWS-SigV4-Testsuite.
func TestSignV4Vanilla(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://example.amazonaws.com/", nil)
	now, _ := time.Parse("20060102T150405Z", "20150830T123600Z")
	signV4(req, nil, awsCreds{ID: "AKIDEXAMPLE", Secret: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY"}, "us-east-1", "service", now)
	want := "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20150830/us-east-1/service/aws4_request, SignedHeaders=host;x-amz-date, Signature=5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31"
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("Signatur\n got %s\nwant %s", got, want)
	}
}

func jsonH(t *testing.T, v any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
}

// Proxmox: Knoten, VM mit Gast-Agent, Container mit interfaces, VM ohne
// Agent mit fester IP in ipconfig0, Vorlage und ausgeschaltete VM fehlen.
func TestProxmox(t *testing.T) {
	mux := http.NewServeMux()
	var auth string
	mux.HandleFunc("/api2/json/cluster/status", func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		jsonH(t, map[string]any{"data": []map[string]any{
			{"type": "cluster", "name": "lab"},
			{"type": "node", "name": "pve1", "ip": "10.0.0.2", "online": 1},
			{"type": "node", "name": "pve2", "ip": "10.0.0.3", "online": 0},
		}})(w, r)
	})
	mux.HandleFunc("/api2/json/cluster/resources", jsonH(t, map[string]any{"data": []map[string]any{
		{"vmid": 101, "name": "web", "node": "pve1", "status": "running", "type": "qemu", "tags": "prod;web"},
		{"vmid": 102, "name": "dns", "node": "pve1", "status": "running", "type": "lxc"},
		{"vmid": 103, "name": "static", "node": "pve1", "status": "running", "type": "qemu"},
		{"vmid": 104, "name": "aus", "node": "pve1", "status": "stopped", "type": "qemu"},
		{"vmid": 9000, "name": "vorlage", "node": "pve1", "status": "stopped", "type": "qemu", "template": 1},
		{"vmid": 105, "name": "win", "node": "pve1", "status": "running", "type": "qemu"},
		{"vmid": 106, "name": "blind", "node": "pve1", "status": "running", "type": "qemu"},
	}}))
	mux.HandleFunc("/api2/json/nodes/pve1/qemu/101/agent/network-get-interfaces", jsonH(t, map[string]any{"data": map[string]any{"result": []map[string]any{
		{"name": "lo", "ip-addresses": []map[string]any{{"ip-address": "127.0.0.1", "ip-address-type": "ipv4"}}},
		{"name": "docker0", "ip-addresses": []map[string]any{{"ip-address": "172.17.0.1", "ip-address-type": "ipv4"}}},
		{"name": "eth0", "ip-addresses": []map[string]any{{"ip-address": "fe80::1", "ip-address-type": "ipv6"}, {"ip-address": "10.0.1.5", "ip-address-type": "ipv4"}}},
	}}}))
	mux.HandleFunc("/api2/json/nodes/pve1/lxc/102/interfaces", jsonH(t, map[string]any{"data": []map[string]any{
		{"name": "lo", "inet": "127.0.0.1/8"}, {"name": "eth0", "inet": "10.0.1.6/24"},
	}}))
	mux.HandleFunc("/api2/json/nodes/pve1/qemu/103/config", jsonH(t, map[string]any{"data": map[string]any{"ipconfig0": "ip=10.0.1.7/24,gw=10.0.1.1", "ostype": "l26"}}))
	mux.HandleFunc("/api2/json/nodes/pve1/qemu/105/config", jsonH(t, map[string]any{"data": map[string]any{"ostype": "win11"}}))
	mux.HandleFunc("/api2/json/nodes/pve1/qemu/105/agent/network-get-interfaces", jsonH(t, map[string]any{"data": map[string]any{"result": []map[string]any{
		{"name": "Ethernet", "ip-addresses": []map[string]any{{"ip-address": "10.0.1.8", "ip-address-type": "ipv4"}}},
	}}}))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"data":null}`, http.StatusInternalServerError) // kein Agent
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	src := Source{Kind: Proxmox, URL: srv.URL, TokenID: "audit@pve!termy", Secret: "s3cr3t"}

	// selbst signiert: erst Fehler mit Fingerabdruck, dann mit Pin
	_, err := Fetch(context.Background(), src, src.Secret)
	var ce *CertError
	if !errors.As(err, &ce) || ce.Fingerprint != Fingerprint(srv.Certificate()) {
		t.Fatalf("erwartet CertError mit Fingerabdruck, bekam %v", err)
	}
	src.Pin = ce.Fingerprint
	r, err := Fetch(context.Background(), src, src.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "PVEAPIToken=audit@pve!termy=s3cr3t" {
		t.Errorf("Kopfzeile %q", auth)
	}
	got := map[string]string{}
	for _, it := range r.Items {
		got[it.Name] = it.Host
	}
	want := map[string]string{"pve1": "10.0.0.2", "web": "10.0.1.5", "dns": "10.0.1.6", "static": "10.0.1.7", "win": "10.0.1.8"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Adressen\n got %v\nwant %v", got, want)
	}
	if len(r.NoAddr) != 1 || r.NoAddr[0].Name != "blind" {
		t.Errorf("ohne Adresse: %+v", r.NoAddr)
	}
	for _, it := range r.Items {
		if it.Name == "win" && !it.Windows {
			t.Error("win11 nicht als Windows erkannt")
		}
		if it.Name == "web" && (it.Sub != "pve1" || strings.Join(it.Tags, ",") != "prod,web") {
			t.Errorf("web: %+v", it)
		}
	}
	c := src.Conn(r.Items[0])
	if c.Username != "root" || c.Group != "Proxmox VE" {
		t.Errorf("Knoten-Verbindung: %+v", c)
	}

	// anderes Zertifikat: Pin passt nicht mehr
	src.Pin = strings.Repeat("0", 64)
	if _, err := Fetch(context.Background(), src, src.Secret); err == nil || !strings.Contains(err.Error(), "Fingerabdruck") {
		t.Errorf("falscher Pin: %v", err)
	}
}

// NetBox: zwei Seiten, „next“ zeigt auf einen fremden Namen (Proxy) und
// wird auf die eingetragene Adresse umgebogen; v2-Token als Bearer;
// Filter mit „=“ geht an die API.
func TestNetBox(t *testing.T) {
	var srv *httptest.Server
	var auths, queries []string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/dcim/devices/", func(w http.ResponseWriter, r *http.Request) {
		auths = append(auths, r.Header.Get("Authorization"))
		queries = append(queries, r.URL.RawQuery)
		if r.URL.Query().Get("offset") == "" {
			next := "http://netbox.intern/api/dcim/devices/?limit=250&offset=250&site=fra1"
			jsonH(t, map[string]any{"next": next, "results": []map[string]any{
				{"id": 1, "name": "core-sw1", "primary_ip": map[string]any{"address": "10.9.0.1/24"}, "site": map[string]any{"name": "FRA1"},
					"role": map[string]any{"name": "Core Switch"}, "platform": map[string]any{"name": "ArubaOS-CX", "slug": "aoscx"}, "status": map[string]any{"value": "active"},
					"tags": []map[string]any{{"name": "Prod", "slug": "prod"}}},
				{"id": 2, "name": "ohne-ip", "site": map[string]any{"name": "FRA1"}, "status": map[string]any{"value": "active"}},
			}})(w, r)
			return
		}
		jsonH(t, map[string]any{"next": nil, "results": []map[string]any{
			{"id": 3, "name": "alt", "primary_ip4": map[string]any{"address": "10.9.0.3/24"}, "status": map[string]any{"value": "decommissioning"}},
			{"id": 4, "name": "db1", "primary_ip4": map[string]any{"address": "10.9.0.4/24"}, "status": map[string]any{"value": "active"}, "platform": map[string]any{"name": "Windows Server 2025", "slug": "windows"}},
		}})(w, r)
	})
	mux.HandleFunc("/api/virtualization/virtual-machines/", jsonH(t, map[string]any{"next": nil, "results": []map[string]any{
		{"id": 7, "name": "app1", "primary_ip": map[string]any{"address": "10.9.1.7/24"}, "cluster": map[string]any{"name": "pve-lab"}, "status": map[string]any{"value": "active"}},
	}}))
	srv = httptest.NewServer(mux)
	defer srv.Close()
	src := Source{Kind: NetBox, URL: srv.URL, Secret: "nbt_abc.def", Filter: "site=fra1"}
	r, err := Fetch(context.Background(), src, src.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if len(auths) != 2 || auths[0] != "Bearer nbt_abc.def" || !strings.Contains(queries[0], "site=fra1") || !strings.Contains(queries[1], "offset=250") {
		t.Errorf("Anfragen: %v %v", auths, queries)
	}
	var names []string
	for _, it := range r.Items {
		names = append(names, it.Name+"="+it.Host)
	}
	if strings.Join(names, " ") != "core-sw1=10.9.0.1 db1=10.9.0.4 app1=10.9.1.7" {
		t.Errorf("Funde: %v", names)
	}
	if !r.Items[0].Network || r.Items[0].Sub != "FRA1" || !r.Items[1].Windows || r.Items[2].Sub != "pve-lab" {
		t.Errorf("Felder: %+v", r.Items)
	}
	if len(r.NoAddr) != 1 {
		t.Errorf("ohne Adresse: %+v", r.NoAddr)
	}
	c := src.Conn(r.Items[0])
	if c.Device != domain.DeviceNetwork || c.Group != "NetBox / FRA1" {
		t.Errorf("Switch-Verbindung: %+v", c)
	}
	w := src.Conn(r.Items[1])
	if w.Protocol != domain.ProtoWinRM || w.Port != 5985 {
		t.Errorf("Windows-Verbindung: %+v", w)
	}
	// alter Token
	src.Secret = "0123abcd"
	auths = nil
	if _, err := Fetch(context.Background(), src, src.Secret); err != nil || auths[0] != "Token 0123abcd" {
		t.Errorf("v1-Token: %v %v", err, auths)
	}
}

func TestHetzner(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/servers", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer hz" {
			http.Error(w, "nope", http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("page") == "1" {
			jsonH(t, map[string]any{"servers": []map[string]any{
				{"id": 11, "name": "web-1", "status": "running", "public_net": map[string]any{"ipv4": map[string]any{"ip": "203.0.113.5"}, "ipv6": map[string]any{"ip": "2001:db8:1::/64"}},
					"private_net": []map[string]any{{"ip": "10.0.0.5"}}, "labels": map[string]any{"env": "prod", "web": ""}, "datacenter": map[string]any{"location": map[string]any{"name": "nbg1"}},
					"image": map[string]any{"os_flavor": "ubuntu"}},
			}, "meta": map[string]any{"pagination": map[string]any{"next_page": 2}}})(w, r)
			return
		}
		jsonH(t, map[string]any{"servers": []map[string]any{
			{"id": 12, "name": "v6only", "status": "running", "public_net": map[string]any{"ipv4": nil, "ipv6": map[string]any{"ip": "2001:db8:2::/64"}}},
			{"id": 13, "name": "aus", "status": "off", "public_net": map[string]any{"ipv4": map[string]any{"ip": "203.0.113.6"}}},
		}, "meta": map[string]any{"pagination": map[string]any{"next_page": nil}}})(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	src := Source{Kind: Hetzner, URL: srv.URL, Secret: "hz"}
	r, err := Fetch(context.Background(), src, src.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 || r.Items[0].Host != "203.0.113.5" || r.Items[1].Host != "2001:db8:2::1" {
		t.Fatalf("Funde: %+v", r.Items)
	}
	if strings.Join(r.Items[0].Tags, ",") != "env=prod,web" || r.Items[0].Sub != "nbg1" {
		t.Errorf("web-1: %+v", r.Items[0])
	}
	src.Private = true
	r, _ = Fetch(context.Background(), src, src.Secret)
	if r.Items[0].Host != "10.0.0.5" {
		t.Errorf("privat: %s", r.Items[0].Host)
	}
	src.Secret = "falsch"
	if _, err := Fetch(context.Background(), src, src.Secret); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("401: %v", err)
	}
}

const ec2XML = `<?xml version="1.0" encoding="UTF-8"?>
<DescribeInstancesResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/">
 <reservationSet><item><instancesSet>
  <item><instanceId>i-01</instanceId><instanceState><code>16</code><name>running</name></instanceState>
   <privateIpAddress>172.31.0.5</privateIpAddress><ipAddress>198.51.100.5</ipAddress><instanceType>t3.micro</instanceType>
   <platformDetails>Linux/UNIX</platformDetails>
   <tagSet><item><key>Name</key><value>bastion</value></item><item><key>team</key><value>ops</value></item><item><key>aws:cloudformation:stack-name</key><value>x</value></item></tagSet></item>
  <item><instanceId>i-02</instanceId><instanceState><name>running</name></instanceState>
   <privateIpAddress>172.31.0.6</privateIpAddress><platform>windows</platform><platformDetails>Windows</platformDetails></item>
 </instancesSet></item></reservationSet>
</DescribeInstancesResponse>`

func TestAWS(t *testing.T) {
	var form, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		form, auth = string(b), r.Header.Get("Authorization")
		if r.Header.Get("X-Amz-Security-Token") != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `<Response><Errors><Error><Code>AuthFailure</Code><Message>AWS was not able to validate the provided access credentials</Message></Error></Errors></Response>`)
			return
		}
		_, _ = io.WriteString(w, ec2XML)
	}))
	defer srv.Close()
	dir := t.TempDir()
	cred := filepath.Join(dir, "credentials")
	_ = os.WriteFile(cred, []byte("[default]\naws_access_key_id = AKIA1\naws_secret_access_key = s1\n\n[ops]\naws_access_key_id=AKIA2\naws_secret_access_key=s2\naws_session_token=tok\n"), 0o600)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", cred)
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")
	src := Source{Kind: AWS, URL: srv.URL, Regions: "eu-central-1", Profile: "ops"}
	r, err := Fetch(context.Background(), src, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(form, "Action=DescribeInstances") || !strings.Contains(form, "Filter.1.Value.1=running") ||
		!strings.Contains(auth, "Credential=AKIA2/") || !strings.Contains(auth, "/eu-central-1/ec2/aws4_request") {
		t.Errorf("Anfrage: %s / %s", form, auth)
	}
	if len(r.Items) != 2 || r.Items[0].Name != "bastion" || r.Items[0].Host != "198.51.100.5" || strings.Join(r.Items[0].Tags, ",") != "team=ops" {
		t.Fatalf("Funde: %+v", r.Items)
	}
	if !r.Items[1].Windows || r.Items[1].Host != "172.31.0.6" {
		t.Errorf("Windows: %+v", r.Items[1])
	}
	if u := src.Conn(r.Items[0]).Username; u != "ec2-user" {
		t.Errorf("Benutzer %q", u)
	}
	src.Profile = ""
	if _, err := Fetch(context.Background(), src, ""); err == nil || !strings.Contains(err.Error(), "AuthFailure") {
		t.Errorf("Fehlertext: %v", err)
	}
}

func TestFilter(t *testing.T) {
	items := []Item{{Name: "web1", Tags: []string{"prod"}}, {Name: "web2", Tags: []string{"test"}}, {Name: "db1", Tags: []string{"prod"}}}
	got := filter(items, "prod -db")
	if len(got) != 1 || got[0].Name != "web1" {
		t.Errorf("%+v", got)
	}
	if len(filter(items, "site=x")) != 3 {
		t.Error("API-Filter darf nicht lokal filtern")
	}
}

// Abgleich: neu, Adresse geändert, selbst umbenannt bleibt, weg,
// vorhandene Verbindung wird verknüpft statt doppelt angelegt,
// abgewählter Server bleibt abgewählt.
func TestPlan(t *testing.T) {
	src := &Source{Kind: Proxmox, Name: "Lab", Links: map[string]Link{
		"qemu/1": {ConnID: "c1", Name: "web", Host: "10.0.0.1"},
		"qemu/2": {ConnID: "c2", Name: "db", Host: "10.0.0.2"},
		"qemu/3": {ConnID: "c3", Name: "old", Host: "10.0.0.3"},
		"qemu/5": {Name: "nope", Host: "10.0.0.5"},
	}}
	existing := []domain.Connection{
		{ID: "c1", Alias: "web", Host: "10.0.0.1"},
		{ID: "c2", Alias: "datenbank", Host: "10.0.0.2"}, // selbst umbenannt
		{ID: "c3", Alias: "old", Host: "10.0.0.3"},
		{ID: "c9", Alias: "mail", Host: "10.0.0.9"}, // von Hand angelegt
	}
	r := Result{Items: []Item{
		{Key: "qemu/1", Name: "web", Host: "10.0.0.11"},
		{Key: "qemu/2", Name: "db-neu", Host: "10.0.0.2"},
		{Key: "qemu/4", Name: "neu", Host: "10.0.0.4"},
		{Key: "qemu/5", Name: "nope", Host: "10.0.0.5"},
		{Key: "qemu/9", Name: "mail", Host: "10.0.0.9"},
	}}
	ch := Plan(src, r, existing)
	var got []string
	for _, c := range ch {
		s := fmt.Sprintf("%d:%s", c.Op, c.Item.Name)
		if c.Ignored {
			s += "!"
		}
		if c.Adopt {
			s += "+"
		}
		got = append(got, s)
	}
	want := "0:neu 0:nope! 1:web 2:old 3:db-neu 3:mail+"
	if strings.Join(got, " ") != want {
		t.Fatalf("Plan\n got %s\nwant %s", strings.Join(got, " "), want)
	}
	for _, c := range ch {
		if c.Item.Name == "web" && (c.Conn.Host != "10.0.0.11" || c.Conn.ID != "c1") {
			t.Errorf("web: %+v", c.Conn)
		}
		if c.Item.Name == "db-neu" && c.Conn.Alias != "datenbank" {
			t.Errorf("eigener Name überschrieben: %+v", c.Conn)
		}
	}
	if a, u, g := Counts(ch); a != 2 || u != 1 || g != 1 {
		t.Errorf("Counts %d %d %d", a, u, g)
	}
}

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		s  Source
		ok bool
	}{
		{Source{Kind: Proxmox, URL: "pve:8006", TokenID: "a@pve!x", Secret: "y"}, true},
		{Source{Kind: Proxmox, URL: "pve", Secret: "y"}, false},
		{Source{Kind: NetBox, URL: "https://nb", Secret: "t"}, true},
		{Source{Kind: Hetzner}, false},
		{Source{Kind: AWS, Regions: "eu-central-1"}, true},
		{Source{Kind: AWS, Regions: "eu-central-1", TokenID: "AKIA"}, false},
	} {
		if err := tc.s.Check(); (err == nil) != tc.ok {
			t.Errorf("%+v: %v", tc.s, err)
		}
	}
	if got := baseURL("pve.lan", 8006); got != "https://pve.lan:8006" {
		t.Errorf("baseURL %s", got)
	}
	if got := v6Host("2001:db8::/64"); got != "2001:db8::1" {
		t.Errorf("v6Host %s", got)
	}
}
