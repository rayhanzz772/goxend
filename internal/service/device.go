package service

import (
	"context"
	"time"

	"gobridge/internal/domain"
)

type DeviceService struct {
	repo Repository
	now  func() time.Time
}

func NewDevice(repo Repository) *DeviceService {
	return &DeviceService{repo: repo, now: time.Now}
}

// ValidateSession resolves a raw session token to its device.
func (s *DeviceService) ValidateSession(ctx context.Context, rawToken string) (*domain.Device, error) {
	_ = ctx
	if rawToken == "" {
		return nil, domain.ErrSessionInvalid
	}
	hash := hashToken(rawToken)
	deviceID, expiresAt, ok := s.repo.GetSession(hash)
	if !ok {
		return nil, domain.ErrSessionInvalid
	}
	if s.now().After(expiresAt) {
		s.repo.DeleteSession(hash)
		return nil, domain.ErrSessionExpired
	}
	device, ok := s.repo.GetDevice(deviceID)
	if !ok {
		return nil, domain.ErrSessionInvalid
	}
	s.repo.TouchDevice(deviceID, s.now())
	return device, nil
}

func (s *DeviceService) List(ctx context.Context) []*domain.Device {
	_ = ctx
	return s.repo.ListDevices()
}

// Revoke deletes a device and all its sessions.
func (s *DeviceService) Revoke(ctx context.Context, id string) error {
	_ = ctx
	if !s.repo.DeleteDevice(id) {
		return domain.ErrDeviceNotFound
	}
	return nil
}
