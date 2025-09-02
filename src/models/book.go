package models

import "github.com/google/uuid"

type Book struct {
	BaseModel
	Title       string    `json:"title"`
	AuthorID    uuid.UUID `gorm:"type:char(36);not null" json:"author_id"`
	Description string    `json:"description"`
	Author      Author    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"author"` // Belongs To
}
