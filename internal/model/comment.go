package model

import "time"

type Comment struct {
	ID        int64     `json:"id"`
	NoteID    int64     `json:"note_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentInput struct {
	NoteID  int64  `json:"note_id" binding:"required"`
	Content string `json:"content" binding:"required"`
}
