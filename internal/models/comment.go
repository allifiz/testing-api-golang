package models

import (
	"time"
)

type Comment struct {
	ID        uint      `json:"id"`
	Content   string    `json:"content"`
	UserID    uint      `json:"user_id"`              // Foreign key to User
	ArticleID uint      `json:"article_id"`           // Foreign key to Article
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	User      User      `json:"user,omitempty"`       // Embedded user data (optional)
	// Removed Article embedding according to API design specification
}