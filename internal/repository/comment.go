package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-template/internal/model"
)

type Comment struct {
	db *pgxpool.Pool
}

func NewComment(db *pgxpool.Pool) *Comment {
	return &Comment{db: db}
}

type commentScanner interface {
	Scan(dest ...any) error
}

func (r *Comment) Create(ctx context.Context, in model.CommentInput) (model.Comment, error) {
	const query = `
		INSERT INTO comments (note_id, content)
		VALUES ($1, $2)
		RETURNING id, note_id, content, created_at, updated_at`
	return scanComment(r.db.QueryRow(ctx, query, in.NoteID, in.Content))
}

func (r *Comment) List(ctx context.Context, noteID int64) ([]model.Comment, error) {
	const query = `SELECT id, note_id, content, created_at, updated_at FROM comments WHERE note_id = $1 ORDER BY id`
	rows, err := r.db.Query(ctx, query, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]model.Comment, 0)
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func (r *Comment) Get(ctx context.Context, id int64) (model.Comment, error) {
	const query = `SELECT id, note_id, content, created_at, updated_at FROM comments WHERE id = $1`
	comment, err := scanComment(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Comment{}, model.ErrCommentNotFound
	}
	return comment, err
}

func (r *Comment) Update(ctx context.Context, id int64, in model.CommentInput) (model.Comment, error) {
	const query = `
		UPDATE comments
		SET note_id = $2, content = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, note_id, content, created_at, updated_at`
	comment, err := scanComment(r.db.QueryRow(ctx, query, id, in.NoteID, in.Content))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Comment{}, model.ErrCommentNotFound
	}
	return comment, err
}

func (r *Comment) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM comments WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrCommentNotFound
	}
	return nil
}

func scanComment(row commentScanner) (model.Comment, error) {
	var comment model.Comment
	err := row.Scan(&comment.ID, &comment.NoteID, &comment.Content, &comment.CreatedAt, &comment.UpdatedAt)
	return comment, err
}
