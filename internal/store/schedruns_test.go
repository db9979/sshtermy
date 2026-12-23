package store

import (
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

func TestSchedRuns(t *testing.T) {
	t.Setenv("SSHTERMY_HOME", t.TempDir())
	st, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Init([]byte("correct horse"), false); err != nil {
		t.Fatal(err)
	}
	base := time.Now()
	for i := 0; i < schedRunsPer+3; i++ {
		if _, err := st.AddSchedRun(domain.SchedRun{SchedID: "a", OK: i, At: base.Add(time.Duration(i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.AddSchedRun(domain.SchedRun{SchedID: "b", Text: strings.Repeat("x", schedRunText+50), At: base}); err != nil {
		t.Fatal(err)
	}
	a := st.SchedRuns("a")
	if len(a) != schedRunsPer || a[0].OK != schedRunsPer+2 || a[len(a)-1].OK != 3 {
		t.Fatalf("Verlauf a: %d, erster %d, letzter %d", len(a), a[0].OK, a[len(a)-1].OK)
	}
	b := st.SchedRuns("b")
	if len(b) != 1 || len([]rune(b[0].Text)) > schedRunText+2 {
		t.Fatalf("Verlauf b: %+v", len(b))
	}
	if n := len(st.SchedRuns("")); n != schedRunsPer+1 {
		t.Fatalf("alle: %d", n)
	}
	if err := st.DeleteSchedRuns("a"); err != nil || len(st.SchedRuns("a")) != 0 || len(st.SchedRuns("b")) != 1 {
		t.Fatalf("Löschen: %v", err)
	}
}
