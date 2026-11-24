package model

import "time"

const (
	MediaImage = "IMAGE"
	MediaVideo = "VIDEO"
	MediaAudio = "AUDIO"
	MediaFile  = "FILE"
)

type Post struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Content   *string   `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PostMedia struct {
	ID           int    `json:"id"`
	PostID       int    `json:"post_id"`
	MediaURL     string `json:"media_url"`
	MediaType    string `json:"media_type"`
	DisplayOrder int    `json:"display_order"`
}
