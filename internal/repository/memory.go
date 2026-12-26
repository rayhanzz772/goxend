package repository

import (
	"sort"
	"sync"
	"time"

	"goxend/internal/domain"
)

type sessionRecord struct {
	deviceID  string
	expiresAt time.Time
}

// Repository is the in-memory store, optionally write-through persisted to a
// local JSON state file (see persist.go). Pairing sessions stay ephemeral.
type Repository struct {
	mu           sync.RWMutex
	pairing      *domain.PairingSession
	devices      map[string]*domain.Device
	sessions     map[string]sessionRecord // token hash -> record
	hostPINHash  string
	hostSessions map[string]time.Time // token hash -> expiry
	transfers    map[string]*domain.Transfer
	persist      func(persistedState) error
	persistErr   func(error)
}

func New() *Repository {
	return &Repository{
		devices:      make(map[string]*domain.Device),
		sessions:     make(map[string]sessionRecord),
		hostSessions: make(map[string]time.Time),
		transfers:    make(map[string]*domain.Transfer),
	}
}

func (r *Repository) SavePairing(s domain.PairingSession) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := s
	r.pairing = &cp
}

// ConsumePairing atomically marks the active session used if the hash matches.
func (r *Repository) ConsumePairing(hash string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pairing == nil || r.pairing.TokenHash != hash {
		return domain.ErrPairingInvalid
	}
	if r.pairing.Used {
		return domain.ErrPairingUsed
	}
	if now.After(r.pairing.ExpiresAt) {
		return domain.ErrPairingExpired
	}
	r.pairing.Used = true
	return nil
}

func (r *Repository) SaveDevice(d *domain.Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *d
	r.devices[d.ID] = &cp
	r.saveLocked()
}

func (r *Repository) GetDevice(id string) (*domain.Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.devices[id]
	if !ok {
		return nil, false
	}
	cp := *d
	return &cp, true
}

func (r *Repository) ListDevices() []*domain.Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain.Device, 0, len(r.devices))
	for _, d := range r.devices {
		cp := *d
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (r *Repository) TouchDevice(id string, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d, ok := r.devices[id]; ok && now.Sub(d.LastSeenAt) >= time.Minute {
		d.LastSeenAt = now
		r.saveLocked()
	}
}

func (r *Repository) DeleteDevice(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.devices[id]; !ok {
		return false
	}
	delete(r.devices, id)
	for hash, s := range r.sessions {
		if s.deviceID == id {
			delete(r.sessions, hash)
		}
	}
	r.saveLocked()
	return true
}

func (r *Repository) CreateSession(hash, deviceID string, expiresAt time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[hash] = sessionRecord{deviceID: deviceID, expiresAt: expiresAt}
	r.saveLocked()
}

func (r *Repository) GetSession(hash string) (deviceID string, expiresAt time.Time, ok bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sessions[hash]
	return s.deviceID, s.expiresAt, ok
}

func (r *Repository) DeleteSession(hash string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sessions[hash]; ok {
		delete(r.sessions, hash)
		r.saveLocked()
	}
}

func (r *Repository) GetHostPINHash() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.hostPINHash
}

// SetHostPINHash stores the PIN hash only when none is set yet.
func (r *Repository) SetHostPINHash(hash string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hostPINHash != "" {
		return false
	}
	r.hostPINHash = hash
	r.saveLocked()
	return true
}

func (r *Repository) CreateHostSession(hash string, expiresAt time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hostSessions == nil {
		r.hostSessions = make(map[string]time.Time)
	}
	r.hostSessions[hash] = expiresAt
	r.saveLocked()
}

func (r *Repository) GetHostSession(hash string) (time.Time, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	exp, ok := r.hostSessions[hash]
	return exp, ok
}

func (r *Repository) DeleteHostSession(hash string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.hostSessions[hash]; ok {
		delete(r.hostSessions, hash)
		r.saveLocked()
	}
}

func (r *Repository) SaveTransfer(t *domain.Transfer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *t
	r.transfers[t.ID] = &cp
	r.saveLocked()
}

func (r *Repository) GetTransfer(id string) (*domain.Transfer, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.transfers[id]
	if !ok {
		return nil, false
	}
	cp := *t
	return &cp, true
}

func (r *Repository) ListTransfers() []*domain.Transfer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain.Transfer, 0, len(r.transfers))
	for _, t := range r.transfers {
		cp := *t
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// MutateTransfer applies fn atomically under the store lock.
func (r *Repository) MutateTransfer(id string, fn func(*domain.Transfer) error) (*domain.Transfer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.transfers[id]
	if !ok {
		return nil, domain.ErrTransferNotFound
	}
	if err := fn(t); err != nil {
		return nil, err
	}
	t.UpdatedAt = time.Now()
	r.saveLocked()
	cp := *t
	return &cp, nil
}

// DeleteTerminalTransfers removes terminal transfers involving actor and
// returns copies of the deleted records (for stored-file cleanup).
func (r *Repository) DeleteTerminalTransfers(actor string) []*domain.Transfer {
	r.mu.Lock()
	defer r.mu.Unlock()
	var deleted []*domain.Transfer
	for id, t := range r.transfers {
		if t.Status.Terminal() && (t.SenderID == actor || t.RecipientID == actor) {
			cp := *t
			deleted = append(deleted, &cp)
			delete(r.transfers, id)
		}
	}
	if len(deleted) > 0 {
		r.saveLocked()
	}
	return deleted
}
