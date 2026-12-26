package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"
	"unicode"

	"goxend/internal/domain"
	"goxend/internal/storage"
)

// Event is emitted to participants via the wired notifier (no Gin/hub types here).
type Event struct {
	Type             string
	Transfer         domain.Transfer
	BytesTransferred int64
	TotalBytes       int64
	Percentage       float64
}

type TransferService struct {
	repo        Repository
	storage     storage.Storage
	maxFileSize int64
	slots       chan struct{}
	notify      func(Event)
	now         func() time.Time

	mu      sync.Mutex
	uploads map[string]context.CancelFunc
}

func NewTransferService(repo Repository, st storage.Storage, maxFileSize int64, maxConcurrent int, notify func(Event)) *TransferService {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &TransferService{
		repo: repo, storage: st, maxFileSize: maxFileSize,
		slots: make(chan struct{}, maxConcurrent), notify: notify,
		now: time.Now, uploads: make(map[string]context.CancelFunc),
	}
}

func (s *TransferService) emit(typ string, t *domain.Transfer) {
	s.emitProgress(typ, t, 0)
}

func (s *TransferService) emitProgress(typ string, t *domain.Transfer, bytes int64) {
	if s.notify == nil {
		return
	}
	ev := Event{Type: typ, Transfer: *t, BytesTransferred: bytes, TotalBytes: t.FileSize}
	if t.FileSize > 0 {
		ev.Percentage = float64(bytes) / float64(t.FileSize) * 100
	}
	s.notify(ev)
}

type CreateInput struct {
	RecipientID string
	FileName    string
	FileSize    int64
	MIMEType    string
}

func (s *TransferService) Create(ctx context.Context, senderID string, in CreateInput) (*domain.Transfer, error) {
	_ = ctx
	if in.RecipientID == senderID {
		return nil, fmt.Errorf("%w: sender and recipient must differ", domain.ErrInvalidTransfer)
	}
	if senderID != domain.HostDeviceID && in.RecipientID != domain.HostDeviceID {
		return nil, fmt.Errorf("%w: transfers are between host and device", domain.ErrInvalidTransfer)
	}
	if in.RecipientID != domain.HostDeviceID {
		if _, ok := s.repo.GetDevice(in.RecipientID); !ok {
			return nil, fmt.Errorf("%w: recipient not found", domain.ErrInvalidTransfer)
		}
	}
	if in.FileSize <= 0 {
		return nil, fmt.Errorf("%w: file size must be > 0", domain.ErrInvalidTransfer)
	}
	if in.FileSize > s.maxFileSize {
		return nil, domain.ErrSizeTooLarge
	}
	name := sanitizeFileName(in.FileName)
	if name == "" {
		return nil, fmt.Errorf("%w: invalid file name", domain.ErrInvalidTransfer)
	}
	id, err := randomID()
	if err != nil {
		return nil, err
	}
	now := s.now()
	t := &domain.Transfer{
		ID: id, SenderID: senderID, RecipientID: in.RecipientID,
		FileName: name, FileSize: in.FileSize, MIMEType: normalizeMIME(in.MIMEType),
		Status: domain.StatusPending, CreatedAt: now, UpdatedAt: now,
	}
	s.repo.SaveTransfer(t)
	s.emit("transfer.created", t)
	s.emit("transfer.requested", t)
	return t, nil
}

func (s *TransferService) List(ctx context.Context, actor string) []*domain.Transfer {
	_ = ctx
	out := []*domain.Transfer{}
	for _, t := range s.repo.ListTransfers() {
		if t.SenderID == actor || t.RecipientID == actor {
			out = append(out, t)
		}
	}
	return out
}

func (s *TransferService) Get(ctx context.Context, actor, id string) (*domain.Transfer, error) {
	_ = ctx
	t, ok := s.repo.GetTransfer(id)
	if !ok || (t.SenderID != actor && t.RecipientID != actor) {
		return nil, domain.ErrTransferNotFound
	}
	return t, nil
}

func (s *TransferService) Accept(ctx context.Context, actor, id string) (*domain.Transfer, error) {
	_ = ctx
	if _, err := s.participant(actor, id); err != nil {
		return nil, err
	}
	changed := false
	t, err := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
		if tr.RecipientID != actor {
			return domain.ErrForbidden
		}
		switch tr.Status {
		case domain.StatusAccepted: // idempotent duplicate
			return nil
		case domain.StatusPending:
			tr.Status = domain.StatusAccepted
			changed = true
			return nil
		}
		return domain.ErrInvalidState
	})
	if err != nil {
		return nil, err
	}
	if changed {
		s.emit("transfer.accepted", t)
	}
	return t, nil
}

func (s *TransferService) Reject(ctx context.Context, actor, id string) (*domain.Transfer, error) {
	_ = ctx
	if _, err := s.participant(actor, id); err != nil {
		return nil, err
	}
	changed := false
	t, err := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
		if tr.RecipientID != actor {
			return domain.ErrForbidden
		}
		switch tr.Status {
		case domain.StatusRejected: // idempotent duplicate
			return nil
		case domain.StatusPending:
			tr.Status = domain.StatusRejected
			changed = true
			return nil
		}
		return domain.ErrInvalidState
	})
	if err != nil {
		return nil, err
	}
	if changed {
		s.emit("transfer.rejected", t)
	}
	return t, nil
}

// ClearHistory permanently deletes the actor's terminal transfers and their
// stored files. Active transfers are kept. Returns the number deleted.
func (s *TransferService) ClearHistory(actor string) int {
	deleted := s.repo.DeleteTerminalTransfers(actor)
	for _, t := range deleted {
		if t.Status == domain.StatusCompleted {
			_ = s.storage.RemoveStored(t.ID)
		}
	}
	return len(deleted)
}

func (s *TransferService) Cancel(ctx context.Context, actor, id string) (*domain.Transfer, error) {
	_ = ctx
	if _, err := s.participant(actor, id); err != nil {
		return nil, err
	}
	now := s.now()
	changed := false
	t, err := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
		if tr.Status.Terminal() {
			return domain.ErrInvalidState
		}
		tr.Status = domain.StatusCancelled
		tr.CompletedAt = &now
		changed = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Stop an in-flight upload; its goroutine owns .part cleanup.
	s.mu.Lock()
	cancel, active := s.uploads[id]
	s.mu.Unlock()
	if active {
		cancel()
	}
	if changed {
		s.emit("transfer.cancelled", t)
	}
	return t, nil
}

// UploadContent streams r to a temp file, hashing incrementally, then commits atomically.
func (s *TransferService) UploadContent(ctx context.Context, actor, id string, r io.Reader) (*domain.Transfer, error) {
	t0, err := s.participant(actor, id)
	if err != nil {
		return nil, err
	}
	if t0.SenderID != actor {
		return nil, domain.ErrForbidden
	}

	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return nil, domain.ErrTransferBusy
	}

	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	if _, exists := s.uploads[id]; exists {
		s.mu.Unlock()
		cancel()
		return nil, domain.ErrInvalidState
	}
	s.uploads[id] = cancel
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.uploads, id)
		s.mu.Unlock()
		cancel()
	}()

	now := s.now()
	t, err := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
		if tr.Status != domain.StatusAccepted {
			return domain.ErrInvalidState
		}
		tr.Status = domain.StatusTransferring
		tr.StartedAt = &now
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.emit("transfer.started", t)

	fail := func(reason string, cause error) (*domain.Transfer, error) {
		now := s.now()
		ft, ferr := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
			if tr.Status == domain.StatusTransferring {
				tr.Status = domain.StatusFailed
				tr.FailureReason = reason
				tr.CompletedAt = &now
			}
			return nil
		})
		if ferr == nil && ft.Status == domain.StatusFailed {
			s.emit("transfer.failed", ft)
		}
		return ft, cause
	}

	writer, err := s.storage.NewTempWriter(id)
	if err != nil {
		return fail("storage unavailable", err)
	}
	hash := sha256.New()
	cr := &countingReader{r: io.LimitReader(r, s.maxFileSize+1), ctx: ctx, svc: s, t: t}
	_, copyErr := io.CopyBuffer(io.MultiWriter(writer, hash), cr, make([]byte, 32*1024))
	closeErr := writer.Close()
	if copyErr != nil {
		_ = s.storage.RemoveTemp(id)
		if ctx.Err() != nil { // cancelled via Cancel()
			return nil, ctx.Err()
		}
		return fail("upload failed", copyErr)
	}
	if closeErr != nil {
		_ = s.storage.RemoveTemp(id)
		return fail("upload failed", closeErr)
	}
	if cr.total > s.maxFileSize {
		_ = s.storage.RemoveTemp(id)
		return fail("file exceeds maximum size", domain.ErrSizeTooLarge)
	}
	if cr.total != t.FileSize {
		_ = s.storage.RemoveTemp(id)
		return fail("size mismatch", domain.ErrSizeMismatch)
	}
	if err := s.storage.Commit(id); err != nil {
		_ = s.storage.RemoveTemp(id)
		return fail("upload failed", err)
	}

	now = s.now()
	checksum := hex.EncodeToString(hash.Sum(nil))
	done, err := s.repo.MutateTransfer(id, func(tr *domain.Transfer) error {
		if tr.Status != domain.StatusTransferring {
			return domain.ErrInvalidState
		}
		tr.Status = domain.StatusCompleted
		tr.SHA256 = checksum
		tr.CompletedAt = &now
		return nil
	})
	if err != nil { // cancelled raced with commit
		_ = s.storage.RemoveStored(id)
		return nil, err
	}
	s.emitProgress("transfer.completed", done, done.FileSize)
	return done, nil
}

// OpenDownload returns the stored file for the recipient of a completed transfer.
func (s *TransferService) OpenDownload(ctx context.Context, actor, id string) (*domain.Transfer, *os.File, error) {
	_ = ctx
	t, err := s.participant(actor, id)
	if err != nil {
		return nil, nil, err
	}
	if t.RecipientID != actor {
		return nil, nil, domain.ErrForbidden
	}
	if t.Status != domain.StatusCompleted {
		return nil, nil, domain.ErrInvalidState
	}
	f, err := s.storage.Open(id)
	if err != nil {
		return nil, nil, domain.ErrFileNotFound
	}
	return t, f, nil
}

func (s *TransferService) participant(actor, id string) (*domain.Transfer, error) {
	t, ok := s.repo.GetTransfer(id)
	if !ok || (t.SenderID != actor && t.RecipientID != actor) {
		return nil, domain.ErrTransferNotFound
	}
	return t, nil
}

type countingReader struct {
	r        io.Reader
	ctx      context.Context
	svc      *TransferService
	t        *domain.Transfer
	total    int64
	lastEmit time.Time
}

func (c *countingReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := c.r.Read(p)
	c.total += int64(n)
	if n > 0 && time.Since(c.lastEmit) >= 200*time.Millisecond {
		c.lastEmit = time.Now()
		snapshot := *c.t
		c.svc.emitProgress("transfer.progress", &snapshot, c.total)
	}
	return n, err
}

func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if name == "." || name == "/" || name == "" {
		return ""
	}
	if runes := []rune(name); len(runes) > 255 {
		name = string(runes[:255])
	}
	return name
}

func normalizeMIME(m string) string {
	m = strings.ToLower(strings.TrimSpace(m))
	if m == "" || len(m) > 128 || !strings.Contains(m, "/") || strings.ContainsAny(m, " \t\r\n") {
		return "application/octet-stream"
	}
	return m
}
