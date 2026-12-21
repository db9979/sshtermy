package syncx

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// WebDAV ohne ETag: das PUT trägt If-Unmodified-Since mit dem Stand des
// Prüf-Lesens; schreibt ein anderer Rechner dazwischen, lehnt der Server ab.
func TestWebDAVIfUnmodifiedSince(t *testing.T) {
	var mu sync.Mutex
	body := []byte("stand-1")
	mod := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	var gotIUS string
	sneak := false // anderer Rechner schreibt zwischen GET und PUT
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Last-Modified", mod.Format(http.TimeFormat))
			_, _ = w.Write(body)
			if sneak {
				body, mod = []byte("stand-anders"), mod.Add(time.Minute)
			}
		case http.MethodPut:
			gotIUS = r.Header.Get("If-Unmodified-Since")
			if t, err := http.ParseTime(gotIUS); err == nil && mod.After(t) {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			body, _ = io.ReadAll(r.Body)
			mod = mod.Add(time.Minute)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	dav := &WebDAV{URL: srv.URL}
	ctx := context.Background()
	if err := dav.Write(ctx, []byte("stand-2"), sum([]byte("stand-1"))); err != nil {
		t.Fatal(err)
	}
	if gotIUS == "" {
		t.Fatal("kein If-Unmodified-Since gesendet")
	}
	mu.Lock()
	sneak = true
	mu.Unlock()
	if err := dav.Write(ctx, []byte("stand-3"), sum([]byte("stand-2"))); !errors.Is(err, ErrConflict) {
		t.Fatalf("Konflikt erwartet: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if string(body) != "stand-anders" {
		t.Fatalf("fremder Stand überschrieben: %q", body)
	}
}
