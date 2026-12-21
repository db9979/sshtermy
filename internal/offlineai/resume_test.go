package offlineai

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Ein vorhandenes .part wird per Range fortgesetzt; die Prüfsumme gilt der
// ganzen Datei.
func TestDownloadResumesPart(t *testing.T) {
	body := []byte(strings.Repeat("modell-", 5000))
	var gotRange string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRange = r.Header.Get("Range")
		http.ServeContent(w, r, "m", time.Time{}, bytes.NewReader(body))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(dest+".part", body[:1234], 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if err := download(context.Background(), srv.URL, dest, hex.EncodeToString(sum[:]), "x", int64(len(body)), nil); err != nil {
		t.Fatal(err)
	}
	if gotRange != "bytes=1234-" {
		t.Fatalf("Range = %q", gotRange)
	}
	got, _ := os.ReadFile(dest)
	if !bytes.Equal(got, body) {
		t.Fatal("Datei falsch zusammengesetzt")
	}
}

// Kann der Server kein Range (200), wird von vorn geladen.
func TestDownloadRestartWithoutRange(t *testing.T) {
	body := []byte("ganze datei ohne range")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "m")
	_ = os.WriteFile(dest+".part", []byte("xxxxx"), 0o644)
	sum := sha256.Sum256(body)
	if err := download(context.Background(), srv.URL, dest, hex.EncodeToString(sum[:]), "x", 0, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dest); !bytes.Equal(got, body) {
		t.Fatalf("got %q", got)
	}
}

// Kommt nichts mehr an, bricht der Download nach stallTimeout ab; das .part
// bleibt für den nächsten Versuch.
func TestDownloadStall(t *testing.T) {
	old := stallTimeout
	stallTimeout = 150 * time.Millisecond
	defer func() { stallTimeout = old }()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("anfang"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	dest := filepath.Join(t.TempDir(), "m")
	start := time.Now()
	err := download(context.Background(), srv.URL, dest, strings.Repeat("0", 64), "x", 0, nil)
	if err == nil || !strings.Contains(err.Error(), "nicht voran") && !strings.Contains(err.Error(), "no progress") {
		t.Fatalf("err = %v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("Stillstand zu spät erkannt")
	}
	if b, _ := os.ReadFile(dest + ".part"); string(b) != "anfang" {
		t.Fatalf(".part = %q", b)
	}
}

// Die Abfrage beim Warten auf llama-server hängt nicht ewig.
func TestHealthGetTimeout(t *testing.T) {
	old := healthClient.Timeout
	healthClient.Timeout = 100 * time.Millisecond
	defer func() { healthClient.Timeout = old }()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	start := time.Now()
	if _, err := healthGet(context.Background(), srv.URL); err == nil {
		t.Fatal("hängende Abfrage ohne Fehler")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("Zeitgrenze greift nicht")
	}
}
