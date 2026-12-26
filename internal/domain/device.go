package domain

import (
	"errors"
	"time"
)

var (
	ErrPairingInvalid = errors.New("pairing token invalid")
	ErrPairingExpired = errors.New("pairing token expired")
	ErrPairingUsed    = errors.New("pairing token already used")

	ErrDeviceNotFound = errors.New("device not found")

	ErrSessionInvalid = errors.New("session invalid")
	ErrSessionExpired = errors.New("session expired")
)

// Device is a paired browser/device. ID is an identifier, never a credential.
type Device struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Platform   string    `json:"platform"`
	DeviceType string    `json:"device_type"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

// PairingSession is the single active pairing session. Only the token hash is stored.
type PairingSession struct {
	TokenHash string
	ExpiresAt time.Time
	Used      bool
}
