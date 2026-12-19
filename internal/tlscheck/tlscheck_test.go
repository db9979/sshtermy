package tlscheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestCheckSelfSigned(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	r, err := Check(context.Background(), nil, u.Hostname(), port, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if r.VerifyErr != "untrusted" || r.Version == "" || r.NotAfter.IsZero() || len(r.Names) == 0 {
		t.Fatalf("%+v", r)
	}
	if r.Level(time.Now()) != 1 {
		t.Fatalf("Level %d", r.Level(time.Now()))
	}
	if r.Level(r.NotAfter.Add(48*time.Hour)) != 2 || r.DaysLeft(r.NotAfter.Add(48*time.Hour)) >= 0 {
		t.Fatal("abgelaufen nicht erkannt")
	}
	if _, err := Check(context.Background(), nil, "127.0.0.1", 1, time.Second); err == nil {
		t.Fatal("Port 1 sollte zu sein")
	}
}
