package dto

import (
	"time"

	"github.com/google/uuid"
)

// Request saat create book
type BookStoreRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	AuthorID    uuid.UUID `json:"author_id" binding:"required"`
}

type BookUpdateRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	AuthorID    *uuid.UUID `json:"author_id"`
}

// Response saat return ke client
type BookResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	AuthorID    uuid.UUID `json:"author_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
