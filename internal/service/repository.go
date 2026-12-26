package service

import (
	"time"

	"goxend/internal/domain"
)

// Repository is the storage contract services depend on (consumer-defined interface).
type Repository interface {
	SavePairing(domain.PairingSession)
	ConsumePairing(hash string, now time.Time) error
	SaveDevice(*domain.Device)
	GetDevice(id string) (*domain.Device, bool)
	ListDevices() []*domain.Device
	TouchDevice(id string, now time.Time)
	DeleteDevice(id string) bool
	CreateSession(hash, deviceID string, expiresAt time.Time)
	GetSession(hash string) (deviceID string, expiresAt time.Time, ok bool)
	DeleteSession(hash string)

	GetHostPINHash() string
	SetHostPINHash(hash string) bool
	CreateHostSession(hash string, expiresAt time.Time)
	GetHostSession(hash string) (expiresAt time.Time, ok bool)
	DeleteHostSession(hash string)

	SaveTransfer(*domain.Transfer)
	GetTransfer(id string) (*domain.Transfer, bool)
	ListTransfers() []*domain.Transfer
	// MutateTransfer runs fn under the store lock; fn must validate before mutating.
	MutateTransfer(id string, fn func(*domain.Transfer) error) (*domain.Transfer, error)
	// DeleteTerminalTransfers removes terminal transfers involving actor and returns copies.
	DeleteTerminalTransfers(actor string) []*domain.Transfer
}
