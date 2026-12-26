package service

import (
	"context"
	"testing"
	"time"

	"goxend/internal/domain"
	"goxend/internal/repository"
)

func TestHostAuthSetupAuthAndRevoke(t *testing.T) {
	repo := repository.New()
	auth := NewHostAuth(repo, time.Hour)

	if auth.PINSet() {
		t.Fatal("PIN should not be set initially")
	}
	if _, err := auth.Authenticate("1234", "1.2.3.4"); err == nil {
		t.Fatal("authenticate before setup should fail")
	}
	if _, err := auth.Setup("12"); err == nil {
		t.Fatal("short PIN should fail")
	}
	token, err := auth.Setup("1234")
	if err != nil {
		t.Fatal(err)
	}
	if !auth.PINSet() {
		t.Fatal("PIN should be set after setup")
	}
	if _, err := auth.Setup("9999"); err == nil {
		t.Fatal("second setup should fail")
	}
	if err := auth.ValidateHostSession(context.Background(), token); err != nil {
		t.Fatalf("valid session rejected: %v", err)
	}
	if _, err := auth.Authenticate("0000", "1.2.3.4"); err == nil {
		t.Fatal("wrong PIN should fail")
	}
	token2, err := auth.Authenticate("1234", "1.2.3.4")
	if err != nil {
		t.Fatal(err)
	}
	auth.RevokeHostSession(token2)
	if err := auth.ValidateHostSession(context.Background(), token2); err == nil {
		t.Fatal("revoked session should fail")
	}
}

func TestHostAuthRateLimit(t *testing.T) {
	repo := repository.New()
	auth := NewHostAuth(repo, time.Hour)
	if _, err := auth.Setup("1234"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		if _, err := auth.Authenticate("0000", "9.9.9.9"); err == nil {
			t.Fatalf("attempt %d should fail as invalid PIN", i)
		}
	}
	if _, err := auth.Authenticate("1234", "9.9.9.9"); err == nil {
		t.Fatal("6th attempt should be rate limited")
	} else if err != domain.ErrHostRateLimited {
		t.Fatalf("want rate limited, got %v", err)
	}
	// A different remote is unaffected.
	if _, err := auth.Authenticate("1234", "8.8.8.8"); err != nil {
		t.Fatalf("other remote should authenticate: %v", err)
	}
}
