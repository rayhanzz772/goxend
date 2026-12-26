package service

import (
	"context"
	"strings"
	"time"

	"gobridge/internal/domain"
)

const PairingTTL = 3 * time.Minute

type PairingService struct {
	repo       Repository
	sessionTTL time.Duration
	now        func() time.Time
}

func NewPairing(repo Repository, sessionTTL time.Duration) *PairingService {
	return &PairingService{repo: repo, sessionTTL: sessionTTL, now: time.Now}
}

func (s *PairingService) SessionTTL() time.Duration { return s.sessionTTL }

// CreatePairing starts a new pairing session (replacing any previous one).
// Returns the raw token — callers must not persist it; only its hash is stored.
func (s *PairingService) CreatePairing(ctx context.Context) (rawToken string, expiresAt time.Time, err error) {
	_ = ctx
	rawToken, err = randomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt = s.now().Add(PairingTTL)
	s.repo.SavePairing(domain.PairingSession{TokenHash: hashToken(rawToken), ExpiresAt: expiresAt})
	return rawToken, expiresAt, nil
}

type JoinInput struct {
	Token      string
	Name       string
	Platform   string
	DeviceType string
}

// Join consumes a pairing token atomically and registers a new device + session.
// Returns the device and the raw session token (shown once, stored as hash).
func (s *PairingService) Join(ctx context.Context, in JoinInput) (*domain.Device, string, error) {
	_ = ctx
	now := s.now()
	if err := s.repo.ConsumePairing(hashToken(in.Token), now); err != nil {
		return nil, "", err
	}
	id, err := randomID()
	if err != nil {
		return nil, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return nil, "", err
	}
	device := &domain.Device{
		ID:         id,
		Name:       normalizeName(in.Name, in.Platform),
		Platform:   normalizePlatform(in.Platform),
		DeviceType: normalizeDeviceType(in.DeviceType),
		CreatedAt:  now,
		LastSeenAt: now,
	}
	s.repo.SaveDevice(device)
	s.repo.CreateSession(hashToken(sessionToken), id, now.Add(s.sessionTTL))
	return device, sessionToken, nil
}

var validPlatforms = map[string]bool{
	"android": true, "ios": true, "windows": true, "macos": true, "linux": true, "web": true, "unknown": true,
}

var validDeviceTypes = map[string]bool{
	"phone": true, "tablet": true, "desktop": true, "unknown": true,
}

func normalizePlatform(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	if !validPlatforms[p] {
		return "unknown"
	}
	return p
}

func normalizeDeviceType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	if !validDeviceTypes[t] {
		return "unknown"
	}
	return t
}

func normalizeName(name, platform string) string {
	name = strings.TrimSpace(name)
	if r := []rune(name); len(r) > 64 {
		name = string(r[:64])
	}
	if name == "" {
		name = "Unnamed device"
		if p := normalizePlatform(platform); p == "android" || p == "ios" {
			name = "Phone"
		}
	}
	return name
}
