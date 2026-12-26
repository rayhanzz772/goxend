package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanupTempsAndOrphans(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"keep1", "drop1"} {
		w, err := s.NewTempWriter(id)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte("x"))
		w.Close()
		if err := s.Commit(id); err != nil {
			t.Fatal(err)
		}
	}
	w, _ := s.NewTempWriter("partial")
	w.Write([]byte("x"))
	w.Close()

	if err := s.CleanupTemps(); err != nil {
		t.Fatal(err)
	}
	if err := s.CleanupOrphans(map[string]bool{"keep1": true}); err != nil {
		t.Fatal(err)
	}
	if f, err := s.Open("keep1"); err != nil {
		t.Fatalf("kept file missing: %v", err)
	} else {
		f.Close()
	}
	if _, err := s.Open("drop1"); err == nil {
		t.Fatal("orphan file kept")
	}
	if _, err := os.Stat(filepath.Join(s.tmpDir, "partial.part")); !os.IsNotExist(err) {
		t.Fatal("temp partial kept")
	}
}
