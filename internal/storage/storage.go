package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// Storage abstracts completed-file persistence. Implementations store files under
// server-generated IDs only; original filenames are metadata, never paths.
type Storage interface {
	NewTempWriter(id string) (io.WriteCloser, error)
	Commit(id string) error
	Open(id string) (*os.File, error)
	RemoveTemp(id string) error
	RemoveStored(id string) error
	CleanupAll() error
}

var validID = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

// FS is the local-filesystem Storage: tmp/<id>.part in flight, files/<id>.bin done.
type FS struct {
	tmpDir   string
	filesDir string
}

func NewFS(root string) (*FS, error) {
	s := &FS{tmpDir: filepath.Join(root, "tmp"), filesDir: filepath.Join(root, "files")}
	for _, d := range []string{s.tmpDir, s.filesDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, fmt.Errorf("create storage dir: %w", err)
		}
	}
	return s, nil
}

func (s *FS) tempPath(id string) (string, error) {
	if !validID.MatchString(id) {
		return "", fmt.Errorf("invalid storage id")
	}
	return filepath.Join(s.tmpDir, id+".part"), nil
}

func (s *FS) storedPath(id string) (string, error) {
	if !validID.MatchString(id) {
		return "", fmt.Errorf("invalid storage id")
	}
	return filepath.Join(s.filesDir, id+".bin"), nil
}

func (s *FS) NewTempWriter(id string) (io.WriteCloser, error) {
	p, err := s.tempPath(id)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("create temp file: %w", err)
	}
	return f, nil
}

func (s *FS) Commit(id string) error {
	tmp, err := s.tempPath(id)
	if err != nil {
		return err
	}
	dst, err := s.storedPath(id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("stored file already exists")
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("commit temp file: %w", err)
	}
	return nil
}

func (s *FS) Open(id string) (*os.File, error) {
	p, err := s.storedPath(id)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return f, nil
}

func (s *FS) RemoveTemp(id string) error {
	p, err := s.tempPath(id)
	if err != nil {
		return err
	}
	return removeIfExists(p)
}

func (s *FS) RemoveStored(id string) error {
	p, err := s.storedPath(id)
	if err != nil {
		return err
	}
	return removeIfExists(p)
}

// CleanupTemps removes in-flight partials left by a previous run.
func (s *FS) CleanupTemps() error {
	entries, err := os.ReadDir(s.tmpDir)
	if err != nil {
		return fmt.Errorf("read tmp dir: %w", err)
	}
	for _, e := range entries {
		if err := os.Remove(filepath.Join(s.tmpDir, e.Name())); err != nil {
			return fmt.Errorf("cleanup temp: %w", err)
		}
	}
	return nil
}

// CleanupOrphans removes stored files whose transfer ID is not in keep.
func (s *FS) CleanupOrphans(keep map[string]bool) error {
	entries, err := os.ReadDir(s.filesDir)
	if err != nil {
		return fmt.Errorf("read files dir: %w", err)
	}
	for _, e := range entries {
		id := e.Name()[:len(e.Name())-len(filepath.Ext(e.Name()))]
		if !keep[id] {
			if err := os.Remove(filepath.Join(s.filesDir, e.Name())); err != nil {
				return fmt.Errorf("cleanup orphan: %w", err)
			}
		}
	}
	return nil
}

// CleanupAll removes all temp and stored files.
func (s *FS) CleanupAll() error {
	for _, dir := range []string{s.tmpDir, s.filesDir} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("read storage dir: %w", err)
		}
		for _, e := range entries {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return fmt.Errorf("cleanup storage: %w", err)
			}
		}
	}
	return nil
}

func removeIfExists(p string) error {
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove file: %w", err)
	}
	return nil
}
