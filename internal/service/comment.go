package service

import (
	"context"

	"go-template/internal/model"
)

type CommentRepository interface {
	Create(context.Context, model.CommentInput) (model.Comment, error)
	List(context.Context, int64) ([]model.Comment, error)
	Get(context.Context, int64) (model.Comment, error)
	Update(context.Context, int64, model.CommentInput) (model.Comment, error)
	Delete(context.Context, int64) error
}

type Comment struct {
	repo CommentRepository
}

func NewComment(repo CommentRepository) *Comment {
	return &Comment{repo: repo}
}

func (s *Comment) Create(ctx context.Context, in model.CommentInput) (model.Comment, error) {
	return s.repo.Create(ctx, in)
}

func (s *Comment) List(ctx context.Context, noteID int64) ([]model.Comment, error) {
	return s.repo.List(ctx, noteID)
}

func (s *Comment) Get(ctx context.Context, id int64) (model.Comment, error) {
	return s.repo.Get(ctx, id)
}

func (s *Comment) Update(ctx context.Context, id int64, in model.CommentInput) (model.Comment, error) {
	return s.repo.Update(ctx, id, in)
}

func (s *Comment) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
