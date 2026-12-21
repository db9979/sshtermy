package team

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// Zwei Veröffentlichende: wer nicht mehr den eigenen Stand vorfindet, bekommt
// ErrConflict statt still zu überschreiben.
func TestWriteLocIfFileConflict(t *testing.T) {
	loc := filepath.Join(t.TempDir(), "team.sshteam")
	ctx := context.Background()
	mine, err := WriteLocIf(ctx, loc, []byte("A1"), "")
	if err != nil {
		t.Fatal(err)
	}
	if mine, err = WriteLocIf(ctx, loc, []byte("A2"), mine); err != nil {
		t.Fatalf("eigener Stand: %v", err)
	}
	if err := WriteLoc(ctx, loc, []byte("B1")); err != nil { // Kollege
		t.Fatal(err)
	}
	if _, err := WriteLocIf(ctx, loc, []byte("A3"), mine); !errors.Is(err, ErrConflict) {
		t.Fatalf("Konflikt erwartet: %v", err)
	}
	if b, _ := os.ReadFile(loc); string(b) != "B1" {
		t.Fatalf("Datei des Kollegen überschrieben: %q", b)
	}
	if fi, _ := os.Stat(loc); fi.Mode().Perm()&0o044 == 0 && os.PathSeparator == '/' {
		t.Fatalf("Team-Paket nicht für andere lesbar: %v", fi.Mode())
	}
	if _, err := WriteLocIf(ctx, loc, []byte("A3"), ""); err != nil { // „Jetzt veröffentlichen“
		t.Fatal(err)
	}
}

// WebDAV: ETag des geprüften Stands geht als If-Match mit; 412 = Konflikt.
func TestWriteLocIfHTTPConflict(t *testing.T) {
	var mu sync.Mutex
	body, ver := []byte("A1"), 1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		etag := `"` + strconv.Itoa(ver) + `"`
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("ETag", etag)
			_, _ = w.Write(body)
		case http.MethodPut:
			if m := r.Header.Get("If-Match"); m != "" && m != etag {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			body, _ = io.ReadAll(r.Body)
			ver++
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	if _, err := WriteLocIf(ctx, srv.URL, []byte("A2"), Sum([]byte("A1"))); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteLocIf(ctx, srv.URL, []byte("A3"), Sum([]byte("A1"))); !errors.Is(err, ErrConflict) {
		t.Fatalf("Konflikt erwartet: %v", err)
	}
}
