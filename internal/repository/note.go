package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-template/internal/model"
)

type Note struct {
	db *pgxpool.Pool
}

func NewNote(db *pgxpool.Pool) *Note {
	return &Note{db: db}
}

type noteScanner interface {
	Scan(dest ...any) error
}

func (r *Note) Create(ctx context.Context, in model.NoteInput) (model.Note, error) {
	const query = `
		INSERT INTO notes (title, content)
		VALUES ($1, $2)
		RETURNING id, title, content, created_at, updated_at`
	return scanNote(r.db.QueryRow(ctx, query, in.Title, in.Content))
}

func (r *Note) List(ctx context.Context) ([]model.Note, error) {
	const query = `SELECT id, title, content, created_at, updated_at FROM notes ORDER BY id`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]model.Note, 0)
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}

func (r *Note) Get(ctx context.Context, id int64) (model.Note, error) {
	const query = `SELECT id, title, content, created_at, updated_at FROM notes WHERE id = $1`
	note, err := scanNote(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Note{}, model.ErrNoteNotFound
	}
	return note, err
}

func (r *Note) Update(ctx context.Context, id int64, in model.NoteInput) (model.Note, error) {
	const query = `
		UPDATE notes
		SET title = $1, content = $2, updated_at = now()
		WHERE id = $3
		RETURNING id, title, content, created_at, updated_at`
	note, err := scanNote(r.db.QueryRow(ctx, query, in.Title, in.Content, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Note{}, model.ErrNoteNotFound
	}
	return note, err
}

func (r *Note) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM notes WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNoteNotFound
	}
	return nil
}

func scanNote(row noteScanner) (model.Note, error) {
	var note model.Note
	err := row.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	return note, err
}
