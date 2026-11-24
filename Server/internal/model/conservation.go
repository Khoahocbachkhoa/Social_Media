package model

import "time"

const (
	ConversationDirect = "DIRECT"
	ConversationGroup  = "GROUP"
)

// Name chỉ có nếu là group
type Conversation struct {
	ID        int       `json:"id"`
	Type      string    `json:"type"`
	Name      *string   `json:"name,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// PK: (conversation_id, user_id).
type ConversationMember struct {
	ConversationID int       `json:"conversation_id"`
	UserID         int       `json:"user_id"`
	JoinedAt       time.Time `json:"joined_at"`
}
