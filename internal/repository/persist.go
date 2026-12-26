package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"goxend/internal/domain"
)

const stateVersion = 1

type sessionJSON struct {
	DeviceID  string    `json:"device_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type persistedState struct {
	Version      int                    `json:"version"`
	Devices      []*domain.Device       `json:"devices"`
	Sessions     map[string]sessionJSON `json:"sessions"`
	HostPINHash  string                 `json:"host_pin_hash,omitempty"`
	HostSessions map[string]time.Time   `json:"host_sessions,omitempty"`
	Transfers    []*domain.Transfer     `json:"transfers"`
}

// SetPersister installs the write-through callback invoked (under lock) after
// every mutation. Pairing sessions are never persisted.
func (r *Repository) SetPersister(write func(persistedState) error, onErr func(error)) {
	r.persist = write
	r.persistErr = onErr
}

// Flush writes the current snapshot now, returning any error.
func (r *Repository) Flush() error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.persist == nil {
		return nil
	}
	return r.persist(r.snapshotLocked())
}

func (r *Repository) snapshotLocked() persistedState {
	st := persistedState{
		Version:   stateVersion,
		Devices:   []*domain.Device{},
		Sessions:  map[string]sessionJSON{},
		Transfers: []*domain.Transfer{},
	}
	for _, d := range r.devices {
		cp := *d
		st.Devices = append(st.Devices, &cp)
	}
	for h, s := range r.sessions {
		st.Sessions[h] = sessionJSON{DeviceID: s.deviceID, ExpiresAt: s.expiresAt}
	}
	st.HostPINHash = r.hostPINHash
	if len(r.hostSessions) > 0 {
		st.HostSessions = make(map[string]time.Time, len(r.hostSessions))
		for h, exp := range r.hostSessions {
			st.HostSessions[h] = exp
		}
	}
	for _, t := range r.transfers {
		cp := *t
		st.Transfers = append(st.Transfers, &cp)
	}
	return st
}

// saveLocked must be called with mu held (write).
func (r *Repository) saveLocked() {
	if r.persist == nil {
		return
	}
	if err := r.persist(r.snapshotLocked()); err != nil && r.persistErr != nil {
		r.persistErr(err)
	}
}

// FilePersister writes state atomically: temp file, fsync, rename.
func FilePersister(path string) func(persistedState) error {
	return func(st persistedState) error {
		data, err := json.MarshalIndent(st, "", "  ")
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		tmp, err := os.CreateTemp(dir, ".state-*.tmp")
		if err != nil {
			return err
		}
		tmpName := tmp.Name()
		defer os.Remove(tmpName) // no-op after rename
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Sync(); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Rename(tmpName, path); err != nil {
			return fmt.Errorf("replace state file: %w", err)
		}
		return nil
	}
}

// LoadFile restores persisted state. Missing file = empty start. Corrupt or
// unsupported file is quarantined to state.corrupt-<ts>.json and reported via
// recovered=true; the caller logs and continues with a clean store.
// Non-terminal transfers become failed ("interrupted by restart"); expired
// sessions and sessions for unknown devices are dropped.
func (r *Repository) LoadFile(path string, now time.Time) (recovered bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read state file: %w", err)
	}
	var st persistedState
	if jerr := json.Unmarshal(data, &st); jerr != nil || st.Version != stateVersion {
		quarantine := fmt.Sprintf("%s.corrupt-%s.json", path, now.Format("20060102-150405"))
		if rerr := os.Rename(path, quarantine); rerr != nil {
			return false, fmt.Errorf("quarantine corrupt state: %w (decode: %v)", rerr, jerr)
		}
		return true, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range st.Devices {
		if d != nil && d.ID != "" {
			cp := *d
			r.devices[cp.ID] = &cp
		}
	}
	for h, s := range st.Sessions {
		if _, ok := r.devices[s.DeviceID]; ok && now.Before(s.ExpiresAt) {
			r.sessions[h] = sessionRecord{deviceID: s.DeviceID, expiresAt: s.ExpiresAt}
		}
	}
	r.hostPINHash = st.HostPINHash
	for h, exp := range st.HostSessions {
		if now.Before(exp) {
			if r.hostSessions == nil {
				r.hostSessions = make(map[string]time.Time)
			}
			r.hostSessions[h] = exp
		}
	}
	for _, t := range st.Transfers {
		if t == nil || t.ID == "" {
			continue
		}
		cp := *t
		if !cp.Status.Terminal() {
			cp.Status = domain.StatusFailed
			cp.FailureReason = "interrupted by restart"
			cp.CompletedAt = &now
			cp.UpdatedAt = now
		}
		r.transfers[cp.ID] = &cp
	}
	return false, nil
}
