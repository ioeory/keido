package model

import "encoding/json"

type Post struct {
	ID           int64           `json:"id"`
	Type         string          `json:"type"`
	Title        string          `json:"title"`
	Slug         string          `json:"slug"`
	Body         string          `json:"body"`
	Excerpt      string          `json:"excerpt"`
	CoverImage   string          `json:"cover_image"`
	AuthorID          int64           `json:"author_id"`
	AuthorUsername    string          `json:"author_username,omitempty"`
	AuthorDisplayName string          `json:"author_display_name,omitempty"`
	Status            string          `json:"status"`
	Visibility   string          `json:"visibility"`
	PasswordHash string          `json:"-"`
	Tags         json.RawMessage `json:"tags"`
	CreatedAt    string          `json:"created_at"`
	UpdatedAt    string          `json:"updated_at"`
	PublishedAt  *string         `json:"published_at"`
}

type PostListResponse struct {
	Posts      []Post `json:"posts"`
	Total      int64  `json:"total"`
	Page       int    `json:"page"`
	TotalPages int    `json:"total_pages"`
}

type PostInput struct {
	Type       string          `json:"type"`
	Title      string          `json:"title"`
	Slug       string          `json:"slug"`
	Body       string          `json:"body"`
	Excerpt    string          `json:"excerpt"`
	CoverImage string          `json:"cover_image"`
	Tags       json.RawMessage `json:"tags"`
	Status     string          `json:"status"`
	Visibility string          `json:"visibility"`
	Password   string          `json:"password"`
}

type Invite struct {
	ID        int64   `json:"id"`
	Code      string  `json:"code"`
	CreatedBy int64   `json:"created_by"`
	ExpiresAt string  `json:"expires_at"`
	UsedAt    *string `json:"used_at"`
	UsedBy    *int64  `json:"used_by"`
	CreatedAt string  `json:"created_at"`
}
