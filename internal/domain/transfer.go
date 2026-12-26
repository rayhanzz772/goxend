package domain

import (
	"errors"
	"time"
)

// HostDeviceID is the pseudo-device identity for the Windows host (LAN-trusted, Phase 2 model).
const HostDeviceID = "host"

var (
	ErrTransferNotFound = errors.New("transfer not found")
	ErrFileNotFound     = errors.New("file not found")
	ErrForbidden        = errors.New("forbidden")
	ErrInvalidState     = errors.New("invalid transfer state")
	ErrInvalidTransfer  = errors.New("invalid transfer")
	ErrTransferBusy     = errors.New("too many concurrent transfers")
	ErrSizeTooLarge     = errors.New("file exceeds maximum size")
	ErrSizeMismatch     = errors.New("received size does not match declared size")
)

type TransferStatus string

const (
	StatusPending      TransferStatus = "pending"
	StatusAccepted     TransferStatus = "accepted"
	StatusTransferring TransferStatus = "transferring"
	StatusCompleted    TransferStatus = "completed"
	StatusRejected     TransferStatus = "rejected"
	StatusCancelled    TransferStatus = "cancelled"
	StatusFailed       TransferStatus = "failed"
)

func (s TransferStatus) Terminal() bool {
	switch s {
	case StatusCompleted, StatusRejected, StatusCancelled, StatusFailed:
		return true
	}
	return false
}

// Transfer is both the domain record and its API representation.
type Transfer struct {
	ID            string         `json:"id"`
	SenderID      string         `json:"sender_id"`
	RecipientID   string         `json:"recipient_id"`
	FileName      string         `json:"file_name"`
	FileSize      int64          `json:"file_size"`
	MIMEType      string         `json:"mime_type"`
	SHA256        string         `json:"sha256,omitempty"`
	Status        TransferStatus `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	StartedAt     *time.Time     `json:"started_at,omitempty"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	FailureReason string         `json:"failure_reason,omitempty"`
}
