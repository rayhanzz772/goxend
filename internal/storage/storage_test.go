package storage

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestTempCommitOpenAndCleanup(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.NewTempWriter("abc123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "payload"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Commit("abc123"); err != nil {
		t.Fatal(err)
	}
	// Second commit of same id must fail (collision safety), content intact.
	if err := s.Commit("abc123"); err == nil {
		t.Error("second commit should fail")
	}
	f, err := s.Open("abc123")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	if string(got) != "payload" {
		t.Errorf("content = %q, want payload", got)
	}
	_ = f.Close() // Windows cannot delete open files
	// Temp gone after commit.
	if _, err := os.Stat(root + "/tmp/abc123.part"); !os.IsNotExist(err) {
		t.Error("temp file should be gone after commit")
	}
	// CleanupAll removes stored files.
	if err := s.CleanupAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open("abc123"); err == nil {
		t.Error("open after cleanup should fail")
	}
}

func TestTraversalAndPartialCleanup(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"../escape", "a/b", `a\b`, ""} {
		if _, err := s.NewTempWriter(bad); err == nil {
			t.Errorf("id %q should be rejected", bad)
		}
	}
	w, _ := s.NewTempWriter("partial1")
	_, _ = io.WriteString(w, strings.Repeat("x", 100))
	_ = w.Close()
	if err := s.RemoveTemp("partial1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open("partial1"); err == nil {
		t.Error("removed temp must not be openable as stored")
	}
	// Missing commit source errors.
	if err := s.Commit("nope"); err == nil {
		t.Error("commit of missing temp should fail")
	}
}
