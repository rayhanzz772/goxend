package service

import (
	"testing"
	"time"

	"goxend/internal/domain"
	"goxend/internal/repository"
	"goxend/internal/storage"
)

func TestClearHistoryRemovesTerminalAndFiles(t *testing.T) {
	repo := repository.New()
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc := NewTransferService(repo, st, 1<<20, 3, nil)

	mk := func(id, sender, recipient string, status domain.TransferStatus) {
		repo.SaveTransfer(&domain.Transfer{
			ID: id, SenderID: sender, RecipientID: recipient,
			FileName: id + ".txt", FileSize: 1, Status: status,
			CreatedAt: time.Now(), UpdatedAt: time.Now(),
		})
	}
	mk("done-host", "host", "dev1", domain.StatusCompleted)
	mk("failed-host", "host", "dev1", domain.StatusFailed)
	mk("active-host", "host", "dev1", domain.StatusTransferring)
	mk("done-other", "host", "dev2", domain.StatusCompleted)

	// Stored file for the completed host transfer.
	if w, err := st.NewTempWriter("done-host"); err != nil {
		t.Fatal(err)
	} else {
		_, _ = w.Write([]byte("x"))
		_ = w.Close()
	}
	if err := st.Commit("done-host"); err != nil {
		t.Fatal(err)
	}

	if n := svc.ClearHistory("host"); n != 3 {
		t.Fatalf("deleted = %d, want 3 (done, failed, other completed involving host)", n)
	}
	if _, ok := repo.GetTransfer("active-host"); !ok {
		t.Fatal("active transfer must be kept")
	}
	if _, err := st.Open("done-host"); err == nil {
		t.Fatal("stored file should be deleted")
	}

	// Device-scoped clear only removes that device's terminal transfers.
	mk("done-dev1", "dev1", "host", domain.StatusCompleted)
	if n := svc.ClearHistory("dev2"); n != 0 {
		t.Fatalf("dev2 clear deleted = %d, want 0", n)
	}
	if n := svc.ClearHistory("dev1"); n != 1 {
		t.Fatalf("dev1 clear deleted = %d, want 1", n)
	}
}
