package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/scrypt"

	"goxend/internal/domain"
)

// HostAuth owns the host PIN (scrypt-hashed at rest) and host sessions.
// The PIN gates host-only endpoints; device pairing is unaffected.
type HostAuth struct {
	repo Repository
	ttl  time.Duration
	now  func() time.Time

	mu       sync.Mutex
	attempts map[string]*pinAttempts
}

type pinAttempts struct {
	count int
	reset time.Time
}

func NewHostAuth(repo Repository, ttl time.Duration) *HostAuth {
	return &HostAuth{repo: repo, ttl: ttl, now: time.Now, attempts: make(map[string]*pinAttempts)}
}

// PINSet reports whether a host PIN has been configured.
func (h *HostAuth) PINSet() bool { return h.repo.GetHostPINHash() != "" }

// TTL returns the host session lifetime.
func (h *HostAuth) TTL() time.Duration { return h.ttl }

// Setup stores the first PIN and returns a fresh host session token.
func (h *HostAuth) Setup(pin string) (string, error) {
	if err := validatePIN(pin); err != nil {
		return "", err
	}
	hash, err := hashPIN(pin)
	if err != nil {
		return "", err
	}
	if !h.repo.SetHostPINHash(hash) {
		return "", domain.ErrHostPINAlreadySet
	}
	return h.newSession()
}

// Authenticate verifies the PIN (rate-limited per remote) and returns a session token.
func (h *HostAuth) Authenticate(pin, remote string) (string, error) {
	stored := h.repo.GetHostPINHash()
	if stored == "" {
		return "", domain.ErrHostPINNotSet
	}
	if err := h.checkRate(remote); err != nil {
		return "", err
	}
	if !verifyPIN(pin, stored) {
		h.recordFailure(remote)
		return "", domain.ErrHostPINInvalid
	}
	h.resetAttempts(remote)
	return h.newSession()
}

// ValidateHostSession reports whether token is a live host session.
func (h *HostAuth) ValidateHostSession(_ context.Context, token string) error {
	if token == "" {
		return domain.ErrHostPINInvalid
	}
	exp, ok := h.repo.GetHostSession(hashToken(token))
	if !ok || !h.now().Before(exp) {
		return domain.ErrHostPINInvalid
	}
	return nil
}

// RevokeHostSession deletes a host session token.
func (h *HostAuth) RevokeHostSession(token string) {
	if token != "" {
		h.repo.DeleteHostSession(hashToken(token))
	}
}

func (h *HostAuth) newSession() (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	h.repo.CreateHostSession(hashToken(token), h.now().Add(h.ttl))
	return token, nil
}

func validatePIN(pin string) error {
	if len(pin) < 4 || len(pin) > 8 {
		return domain.ErrPINFormat
	}
	for _, ch := range pin {
		if ch < '0' || ch > '9' {
			return domain.ErrPINFormat
		}
	}
	return nil
}

const (
	scryptN = 32768
	scryptR = 8
	scryptP = 1
	saltLen = 16
	keyLen  = 32
)

func hashPIN(pin string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	dk, err := scrypt.Key([]byte(pin), salt, scryptN, scryptR, scryptP, keyLen)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("scrypt:%d:%s:%s", scryptN,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(dk)), nil
}

func verifyPIN(pin, stored string) bool {
	parts := strings.Split(stored, ":")
	if len(parts) != 4 || parts[0] != "scrypt" {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	dk, err := scrypt.Key([]byte(pin), salt, scryptN, scryptR, scryptP, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(dk, want) == 1
}

func (h *HostAuth) checkRate(remote string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.attempts[remote]
	if a == nil {
		return nil
	}
	if h.now().After(a.reset) {
		delete(h.attempts, remote)
		return nil
	}
	if a.count >= 5 {
		return domain.ErrHostRateLimited
	}
	return nil
}

func (h *HostAuth) recordFailure(remote string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.attempts[remote]
	if a == nil || h.now().After(a.reset) {
		a = &pinAttempts{reset: h.now().Add(time.Minute)}
		h.attempts[remote] = a
	}
	a.count++
}

func (h *HostAuth) resetAttempts(remote string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.attempts, remote)
}
