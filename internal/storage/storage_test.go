package storage

import (
	"bytes"
	"controlmark/internal/monitoring"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHistoryAndRetention(t *testing.T) {
	s, e := Open(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v := 32.5
	for _, ts := range []int64{100, 200, 300} {
		if e = s.Save(monitoring.Snapshot{Timestamp: ts, CPUPercent: &v}); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Prune(time.Unix(200, 0)); e != nil {
		t.Fatal(e)
	}
	r, e := s.History(0, 10)
	if e != nil || len(r) != 2 || r[0].Timestamp != 300 || r[1].Timestamp != 200 || *r[0].CPU != v || r[0].Memory != nil {
		t.Fatalf("history=%+v err=%v", r, e)
	}
	if _, e = s.History(0, 10001); e == nil {
		t.Fatal("missing limit validation")
	}
}
func TestExport(t *testing.T) {
	v := 25.0
	r := []Sample{{Timestamp: 1, CPU: &v}}
	for _, format := range []string{"csv", "json"} {
		var b bytes.Buffer
		if e := Export(&b, format, r); e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(b.String(), "25") {
			t.Fatal(b.String())
		}
	}
	if Export(&bytes.Buffer{}, "html", r) == nil {
		t.Fatal("invalid format accepted")
	}
}
func TestPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	s, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Save(monitoring.Snapshot{Timestamp: 123}); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rows, e := s.History(0, 10)
	if e != nil || len(rows) != 1 || rows[0].Timestamp != 123 {
		t.Fatalf("rows=%v err=%v", rows, e)
	}
}
