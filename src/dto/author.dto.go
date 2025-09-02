package dto

import (
	"time"

	"github.com/google/uuid"
)

type AuthorStoreRequest struct {
	Name   string `json:"name" binding:"required"`
	Gender string `json:"gender" binding:"required"`
	Email  string `json:"email" binding:"required"`
	Age    int    `json:"age" binding:"required"`
}

type AuthorUpdateRequest struct {
	Name   *string `json:"name"`
	Gender *string `json:"gender"`
	Email  *string `json:"email"`
	Age    *int    `json:"age"`
}

type AuthorResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Gender    string    `json:"gender"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
