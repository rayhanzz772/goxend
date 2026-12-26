package service

import (
	"context"

	"go-template/internal/model"
)

type NoteRepository interface {
	Create(context.Context, model.NoteInput) (model.Note, error)
	List(context.Context) ([]model.Note, error)
	Get(context.Context, int64) (model.Note, error)
	Update(context.Context, int64, model.NoteInput) (model.Note, error)
	Delete(context.Context, int64) error
}

type Note struct {
	repo NoteRepository
}

func NewNote(repo NoteRepository) *Note {
	return &Note{repo: repo}
}

func (s *Note) Create(ctx context.Context, in model.NoteInput) (model.Note, error) {
	return s.repo.Create(ctx, in)
}

func (s *Note) List(ctx context.Context) ([]model.Note, error) {
	return s.repo.List(ctx)
}

func (s *Note) Get(ctx context.Context, id int64) (model.Note, error) {
	return s.repo.Get(ctx, id)
}

func (s *Note) Update(ctx context.Context, id int64, in model.NoteInput) (model.Note, error) {
	return s.repo.Update(ctx, id, in)
}

func (s *Note) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
