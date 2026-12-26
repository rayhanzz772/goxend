package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"gobridge/internal/domain"
	"gobridge/internal/repository"
	"gobridge/internal/storage"
)

func newTransferSvc(t *testing.T, repo Repository, maxSize int64, maxConcurrent int) *TransferService {
	t.Helper()
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewTransferService(repo, st, maxSize, maxConcurrent, nil)
}

func seedDevice(repo Repository, id string) {
	repo.SaveDevice(&domain.Device{ID: id, Name: id, Platform: "android", DeviceType: "phone", CreatedAt: time.Now(), LastSeenAt: time.Now()})
}

func TestCreateValidation(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	seedDevice(repo, "dev2")
	svc := newTransferSvc(t, repo, 100, 3)
	ctx := context.Background()
	host := domain.HostDeviceID

	cases := []struct {
		name string
		in   CreateInput
		err  error
	}{
		{"valid", CreateInput{RecipientID: "dev1", FileName: "a.txt", FileSize: 10}, nil},
		{"same device", CreateInput{RecipientID: host, FileName: "a.txt", FileSize: 10}, domain.ErrInvalidTransfer}, // sender=host below
		{"unknown recipient", CreateInput{RecipientID: "ghost", FileName: "a.txt", FileSize: 10}, domain.ErrInvalidTransfer},
		{"zero size", CreateInput{RecipientID: "dev1", FileName: "a.txt", FileSize: 0}, domain.ErrInvalidTransfer},
		{"empty name", CreateInput{RecipientID: "dev1", FileName: "  ", FileSize: 10}, domain.ErrInvalidTransfer},
		{"traversal name sanitized", CreateInput{RecipientID: "dev1", FileName: "../../evil.txt", FileSize: 10}, nil},
	}
	for _, tc := range cases {
		sender := host
		in := tc.in
		if tc.name == "same device" {
			// sender==recipient version
			_, err := svc.Create(ctx, "dev1", CreateInput{RecipientID: "dev1", FileName: "a.txt", FileSize: 10})
			if !errors.Is(err, domain.ErrInvalidTransfer) {
				t.Errorf("same device: err=%v", err)
			}
			continue
		}
		got, err := svc.Create(ctx, sender, in)
		if tc.err == nil && err != nil {
			t.Errorf("%s: unexpected err %v", tc.name, err)
		}
		if tc.err != nil && !errors.Is(err, tc.err) {
			t.Errorf("%s: err=%v want %v", tc.name, err, tc.err)
		}
		if tc.name == "traversal name sanitized" && got != nil && got.FileName != "evil.txt" {
			t.Errorf("sanitized name = %q, want evil.txt", got.FileName)
		}
	}
	// Oversize at create.
	if _, err := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "a", FileSize: 101}); !errors.Is(err, domain.ErrSizeTooLarge) {
		t.Errorf("oversize create err=%v", err)
	}
	// Device-to-device rejected.
	if _, err := svc.Create(ctx, "dev1", CreateInput{RecipientID: "dev2", FileName: "a", FileSize: 1}); !errors.Is(err, domain.ErrInvalidTransfer) {
		t.Errorf("device-to-device err=%v", err)
	}
}

func TestAcceptRejectAuthzAndIdempotency(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	svc := newTransferSvc(t, repo, 100, 3)
	ctx := context.Background()
	host := domain.HostDeviceID

	tr, err := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "a.txt", FileSize: 5})
	if err != nil {
		t.Fatal(err)
	}
	// Sender (host) cannot accept its own request; third party gets not-found.
	if _, err := svc.Accept(ctx, host, tr.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("sender accept err=%v want forbidden", err)
	}
	if _, err := svc.Accept(ctx, "stranger", tr.ID); !errors.Is(err, domain.ErrTransferNotFound) {
		t.Errorf("stranger accept err=%v want not found", err)
	}
	// Recipient accepts; duplicate accept is idempotent.
	if _, err := svc.Accept(ctx, "dev1", tr.ID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Accept(ctx, "dev1", tr.ID)
	if err != nil || got.Status != domain.StatusAccepted {
		t.Fatalf("duplicate accept: %+v err=%v", got, err)
	}
	// Reject after accept is invalid.
	if _, err := svc.Reject(ctx, "dev1", tr.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Errorf("reject-after-accept err=%v", err)
	}
	// Cancel works from accepted; terminal state immutable afterwards.
	if _, err := svc.Cancel(ctx, host, tr.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Accept(ctx, "dev1", tr.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Errorf("accept-after-cancel err=%v", err)
	}
	if _, err := svc.Cancel(ctx, host, tr.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Errorf("cancel-after-cancel err=%v", err)
	}
}

func TestUploadDownloadRoundTripAndChecksum(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	svc := newTransferSvc(t, repo, 100, 3)
	ctx := context.Background()
	host := domain.HostDeviceID
	content := []byte("hello transfer")

	tr, _ := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "hello.txt", FileSize: int64(len(content)), MIMEType: "text/plain"})
	// Upload before accept must fail.
	if _, err := svc.UploadContent(ctx, host, tr.ID, bytes.NewReader(content)); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("upload-before-accept err=%v", err)
	}
	if _, err := svc.Accept(ctx, "dev1", tr.ID); err != nil {
		t.Fatal(err)
	}
	// Recipient cannot upload.
	if _, err := svc.UploadContent(ctx, "dev1", tr.ID, bytes.NewReader(content)); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("recipient upload err=%v", err)
	}
	done, err := svc.UploadContent(ctx, host, tr.ID, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	if done.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("sha256 = %s want %s", done.SHA256, hex.EncodeToString(sum[:]))
	}
	if done.Status != domain.StatusCompleted {
		t.Fatalf("status=%s", done.Status)
	}
	// Duplicate upload after completion rejected.
	if _, err := svc.UploadContent(ctx, host, tr.ID, bytes.NewReader(content)); !errors.Is(err, domain.ErrInvalidState) {
		t.Errorf("duplicate upload err=%v", err)
	}
	// Sender cannot download; recipient can and bytes match.
	if _, _, err := svc.OpenDownload(ctx, host, tr.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("sender download err=%v", err)
	}
	_, f, err := svc.OpenDownload(ctx, "dev1", tr.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	got, _ := io.ReadAll(f)
	if !bytes.Equal(got, content) {
		t.Errorf("downloaded %q want %q", got, content)
	}
}

func TestUploadSizeMismatchAndTooLargeFailAndClean(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	svc := newTransferSvc(t, repo, 10, 3)
	ctx := context.Background()
	host := domain.HostDeviceID

	// Declared 5, sent 3 -> mismatch, failed state.
	tr, _ := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "a", FileSize: 5})
	_, _ = svc.Accept(ctx, "dev1", tr.ID)
	if _, err := svc.UploadContent(ctx, host, tr.ID, strings.NewReader("abc")); !errors.Is(err, domain.ErrSizeMismatch) {
		t.Fatalf("mismatch err=%v", err)
	}
	got, _ := svc.Get(ctx, host, tr.ID)
	if got.Status != domain.StatusFailed {
		t.Errorf("status=%s want failed", got.Status)
	}

	// Sent more than max while streaming -> too large.
	tr2, _ := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "b", FileSize: 10})
	_, _ = svc.Accept(ctx, "dev1", tr2.ID)
	if _, err := svc.UploadContent(ctx, host, tr2.ID, strings.NewReader(strings.Repeat("x", 50))); !errors.Is(err, domain.ErrSizeTooLarge) {
		t.Fatalf("too-large err=%v", err)
	}
	got2, _ := svc.Get(ctx, host, tr2.ID)
	if got2.Status != domain.StatusFailed {
		t.Errorf("status=%s want failed", got2.Status)
	}
}

// blockingReader blocks until release is closed, then yields its data.
type blockingReader struct {
	data    []byte
	release chan struct{}
	done    bool
}

func (r *blockingReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	<-r.release
	r.done = true
	return copy(p, r.data), nil
}

func TestConcurrencySlotLimitAndCancelDuringStream(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	svc := newTransferSvc(t, repo, 100, 1) // one slot
	ctx := context.Background()
	host := domain.HostDeviceID

	tr1, _ := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "a", FileSize: 4})
	_, _ = svc.Accept(ctx, "dev1", tr1.ID)
	tr2, _ := svc.Create(ctx, host, CreateInput{RecipientID: "dev1", FileName: "b", FileSize: 4})
	_, _ = svc.Accept(ctx, "dev1", tr2.ID)

	release := make(chan struct{})
	uploadDone := make(chan error, 1)
	go func() {
		_, err := svc.UploadContent(ctx, host, tr1.ID, &blockingReader{data: []byte("data"), release: release})
		uploadDone <- err
	}()
	// Wait until first upload is transferring (holds the only slot).
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cur, _ := svc.Get(ctx, host, tr1.ID); cur.Status == domain.StatusTransferring {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := svc.UploadContent(ctx, host, tr2.ID, strings.NewReader("data")); !errors.Is(err, domain.ErrTransferBusy) {
		t.Errorf("second upload err=%v want busy", err)
	}

	// Cancel during stream.
	if _, err := svc.Cancel(ctx, "dev1", tr1.ID); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-uploadDone; !errors.Is(err, context.Canceled) {
		t.Errorf("upload err=%v want context.Canceled", err)
	}
	got, _ := svc.Get(ctx, host, tr1.ID)
	if got.Status != domain.StatusCancelled {
		t.Errorf("status=%s want cancelled", got.Status)
	}
	// Slot released: tr2 upload now succeeds.
	if _, err := svc.UploadContent(ctx, host, tr2.ID, strings.NewReader("data")); err != nil {
		t.Errorf("upload after cancel: %v", err)
	}
}

func TestConcurrentAcceptsRaceSafe(t *testing.T) {
	repo := repository.New()
	seedDevice(repo, "dev1")
	svc := newTransferSvc(t, repo, 100, 3)
	ctx := context.Background()
	tr, _ := svc.Create(ctx, domain.HostDeviceID, CreateInput{RecipientID: "dev1", FileName: "a", FileSize: 1})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.Accept(ctx, "dev1", tr.ID)
		}()
	}
	wg.Wait()
	got, _ := svc.Get(ctx, "dev1", tr.ID)
	if got.Status != domain.StatusAccepted {
		t.Errorf("status=%s want accepted", got.Status)
	}
}
