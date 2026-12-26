package repository

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gobridge/internal/domain"
)

func TestPersistRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	r := New()
	r.SetPersister(FilePersister(path), func(err error) { t.Error(err) })
	r.SaveDevice(&domain.Device{ID: "d1", Name: "Phone", CreatedAt: now, LastSeenAt: now})
	r.CreateSession("hash1", "d1", now.Add(time.Hour))
	r.CreateSession("expired", "d1", now.Add(-time.Hour))
	r.CreateSession("ghost", "missing", now.Add(time.Hour))
	r.SaveTransfer(&domain.Transfer{ID: "t1", SenderID: "host", RecipientID: "d1", FileName: "a.txt", FileSize: 3, Status: domain.StatusPending, CreatedAt: now})
	r.SaveTransfer(&domain.Transfer{ID: "t2", SenderID: "host", RecipientID: "d1", FileName: "b.txt", FileSize: 3, Status: domain.StatusCompleted, CreatedAt: now})

	r2 := New()
	rec, err := r2.LoadFile(path, now)
	if err != nil || rec {
		t.Fatalf("load: rec=%v err=%v", rec, err)
	}
	if _, ok := r2.GetDevice("d1"); !ok {
		t.Fatal("device not restored")
	}
	if _, _, ok := r2.GetSession("hash1"); !ok {
		t.Fatal("valid session not restored")
	}
	if _, _, ok := r2.GetSession("expired"); ok {
		t.Fatal("expired session restored")
	}
	if _, _, ok := r2.GetSession("ghost"); ok {
		t.Fatal("session for unknown device restored")
	}
	tr, ok := r2.GetTransfer("t1")
	if !ok || tr.Status != domain.StatusFailed || tr.FailureReason != "interrupted by restart" || tr.CompletedAt == nil {
		t.Fatalf("interrupted transfer not failed: %+v", tr)
	}
	tr, ok = r2.GetTransfer("t2")
	if !ok || tr.Status != domain.StatusCompleted {
		t.Fatalf("completed transfer changed: %+v", tr)
	}
}

func TestLoadMissingAndCorrupt(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if _, err := New().LoadFile(filepath.Join(dir, "nope.json"), now); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New()
	rec, err := r.LoadFile(path, now)
	if err != nil || !rec {
		t.Fatalf("corrupt: rec=%v err=%v", rec, err)
	}
	if len(r.ListDevices()) != 0 {
		t.Fatal("corrupt load should start clean")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("corrupt file not quarantined")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 quarantined file, got %v", entries)
	}
}
