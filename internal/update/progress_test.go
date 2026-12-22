package update

import (
	"context"
	"testing"
)

// Apply meldet über WithProgress, wie weit der Download ist; danach steht
// die Phase auf Installieren. (Der Testserver schickt keine Länge, GitHub
// schon.)
func TestApplyReportsProgress(t *testing.T) {
	fakeInstall(t, "1.0.1")
	bin := make([]byte, 300<<10)
	rel := fakeRelease(t, "1.0.2", bin, "", true)
	p := &Progress{}
	if got := p.Snapshot(); got.Phase != PhaseCheck || got.Done != 0 {
		t.Fatalf("Anfang: %+v", got)
	}
	if err := Apply(WithProgress(context.Background(), p), rel); err != nil {
		t.Fatal(err)
	}
	got := p.Snapshot()
	if got.Phase != PhaseInstall || got.Done != int64(len(bin)) || (got.Total != 0 && got.Total != int64(len(bin))) || got.Attempt != 1 {
		t.Fatalf("Ende: %+v", got)
	}
	var none *Progress
	if none.Snapshot() != (ProgressInfo{}) {
		t.Fatal("nil-Progress")
	}
}
