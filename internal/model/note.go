package model

import (
	"errors"
	"time"
)

var (
	ErrNoteNotFound    = errors.New("note not found")
	ErrCommentNotFound = errors.New("comment not found")
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NoteInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}
