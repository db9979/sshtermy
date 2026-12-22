package scene

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
)

// TestBannerOnce: ein Auftritt zeigt seinen Namen einmal, weicht dem nächsten
// Zug und kommt für denselben Kampf nicht wieder.
func TestBannerOnce(t *testing.T) {
	gfx.Enable()
	gfx.SetMotion(2)
	t.Cleanup(gfx.Disable)
	s := NewStage()
	s.lib.inner = true
	w := Window{CW: 8, CH: 4, Cols: 7, Rows: 3}
	shows := func(d time.Duration) bool {
		v := gfx.View{W: w.Cols * 72, H: w.Rows * 72, CellW: 9, CellH: 18, Motion: 2}
		for _, x := range s.Compose(v, t0.Add(d)).Texts {
			if x.S == "Moorhexe" {
				return true
			}
		}
		return false
	}
	model := func(seq uint64) *Model {
		m := arenaModel()
		m.Seq = seq
		m.Banner = Banner{Key: "k:auftritt", Title: "Moorhexe", Sub: "…", Hold: 2 * time.Second}
		return m
	}
	s.Set(model(0), t0)
	if !shows(time.Second) {
		t.Fatal("Auftritt fehlt")
	}
	s.Set(model(1), t0.Add(1100*time.Millisecond))
	if shows(1100*time.Millisecond + bannerOut + 50*time.Millisecond) {
		t.Fatal("weicht dem Zug nicht")
	}
	s.Set(model(2), t0.Add(3*time.Second))
	if shows(3300 * time.Millisecond) {
		t.Fatal("kommt ein zweites Mal")
	}
}
