package comment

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

type fakeCommentService struct {
	comment model.Comment
	err     error
	got     model.CommentInput
}

func (f *fakeCommentService) Create(_ context.Context, in model.CommentInput) (model.Comment, error) {
	f.got = in
	return f.comment, f.err
}

func (f *fakeCommentService) List(context.Context, int64) ([]model.Comment, error) {
	return nil, nil
}

func (f *fakeCommentService) Get(context.Context, int64) (model.Comment, error) {
	return f.comment, f.err
}

func (f *fakeCommentService) Update(context.Context, int64, model.CommentInput) (model.Comment, error) {
	return f.comment, f.err
}

func (f *fakeCommentService) Delete(context.Context, int64) error {
	return f.err
}

func TestCreateComment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now()
	svc := &fakeCommentService{comment: model.Comment{ID: 1, NoteID: 1, Content: "Isi", CreatedAt: now, UpdatedAt: now}}
	h := NewComment(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/comments", strings.NewReader(`{"note_id":1,"content":"Isi"}`))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Create(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusCreated)
	}
}

func TestGetCommentNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeCommentService{err: model.ErrCommentNotFound}
	h := NewComment(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/comments/1", nil)

	h.Get(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
}
