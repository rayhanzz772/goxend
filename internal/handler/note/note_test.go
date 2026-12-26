package note

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"go-template/internal/model"
)

type fakeNoteService struct {
	note model.Note
	err  error
	got  model.NoteInput
}

func (f *fakeNoteService) Create(_ context.Context, in model.NoteInput) (model.Note, error) {
	f.got = in
	return f.note, f.err
}

func (f *fakeNoteService) List(context.Context) ([]model.Note, error) {
	return nil, nil
}

func (f *fakeNoteService) Get(context.Context, int64) (model.Note, error) {
	return f.note, f.err
}

func (f *fakeNoteService) Update(context.Context, int64, model.NoteInput) (model.Note, error) {
	return f.note, f.err
}

func (f *fakeNoteService) Delete(context.Context, int64) error {
	return f.err
}

func TestCreateNote(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now()
	svc := &fakeNoteService{note: model.Note{ID: 1, Title: "Judul", Content: "Isi", CreatedAt: now, UpdatedAt: now}}
	h := NewNote(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/notes", strings.NewReader(`{"title":"Judul","content":"Isi"}`))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Create(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusCreated)
	}
	if svc.got.Title != "Judul" || svc.got.Content != "Isi" {
		t.Fatalf("service input = %+v", svc.got)
	}
}

func TestGetNoteNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeNoteService{err: model.ErrNoteNotFound}
	h := NewNote(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "42"}}
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/notes/42", nil)

	h.Get(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
}
