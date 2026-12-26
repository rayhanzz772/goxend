package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"gobridge/internal/domain"
	"gobridge/internal/repository"
)

func newPairingSvc(repo Repository, now time.Time) *PairingService {
	svc := NewPairing(repo, time.Hour)
	svc.now = func() time.Time { return now }
	return svc
}

func TestPairingLifecycle(t *testing.T) {
	now := time.Now()
	repo := repository.New()
	svc := newPairingSvc(repo, now)
	ctx := context.Background()

	token, expires, err := svc.CreatePairing(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 32 {
		t.Errorf("token too short: %q", token)
	}
	if !expires.Equal(now.Add(PairingTTL)) {
		t.Errorf("expires = %v, want +3m", expires)
	}

	// Invalid token.
	if _, _, err := svc.Join(ctx, JoinInput{Token: "bogus"}); !errors.Is(err, domain.ErrPairingInvalid) {
		t.Errorf("invalid token err = %v", err)
	}

	// Successful join with messy input gets normalized.
	device, session, err := svc.Join(ctx, JoinInput{Token: token, Name: "  Pixel 8  ", Platform: "ANDROID", DeviceType: "Phone"})
	if err != nil {
		t.Fatal(err)
	}
	if device.Name != "Pixel 8" || device.Platform != "android" || device.DeviceType != "phone" {
		t.Errorf("not normalized: %+v", device)
	}
	if session == "" || session == token {
		t.Error("session token must be separate from pairing token")
	}

	// Single-use.
	if _, _, err := svc.Join(ctx, JoinInput{Token: token}); !errors.Is(err, domain.ErrPairingUsed) {
		t.Errorf("reuse err = %v, want ErrPairingUsed", err)
	}

	// Session validates, then revoke kills it.
	devSvc := NewDevice(repo)
	devSvc.now = func() time.Time { return now }
	if _, err := devSvc.ValidateSession(ctx, session); err != nil {
		t.Fatalf("validate session: %v", err)
	}
	if err := devSvc.Revoke(ctx, device.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := devSvc.ValidateSession(ctx, session); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Errorf("post-revoke validate err = %v", err)
	}
}

func TestPairingExpired(t *testing.T) {
	now := time.Now()
	svc := newPairingSvc(repository.New(), now)
	token, _, _ := svc.CreatePairing(context.Background())
	svc.now = func() time.Time { return now.Add(4 * time.Minute) }
	if _, _, err := svc.Join(context.Background(), JoinInput{Token: token}); !errors.Is(err, domain.ErrPairingExpired) {
		t.Errorf("expired err = %v, want ErrPairingExpired", err)
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Now()
	repo := repository.New()
	svc := newPairingSvc(repo, now)
	token, _, _ := svc.CreatePairing(context.Background())
	_, session, err := svc.Join(context.Background(), JoinInput{Token: token, Name: "x"})
	if err != nil {
		t.Fatal(err)
	}
	devSvc := NewDevice(repo)
	devSvc.now = func() time.Time { return now.Add(2 * time.Hour) } // TTL is 1h here
	if _, err := devSvc.ValidateSession(context.Background(), session); !errors.Is(err, domain.ErrSessionExpired) {
		t.Errorf("expired session err = %v", err)
	}
}

func TestConcurrentJoinOnlyOneSucceeds(t *testing.T) {
	svc := newPairingSvc(repository.New(), time.Now())
	token, _, _ := svc.CreatePairing(context.Background())

	const n = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := svc.Join(context.Background(), JoinInput{Token: token, Name: "racer"}); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if successes != 1 {
		t.Errorf("successes = %d, want exactly 1", successes)
	}
}
