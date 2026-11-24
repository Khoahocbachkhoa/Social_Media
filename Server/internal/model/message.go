package model

import "time"

// Content có thể nil khi tin nhắn chỉ có media.
// ParentMessageID dùng cho trả lời tin nhắn (về NULL nếu tin gốc bị xóa).
type Message struct {
	ID              int       `json:"id"`
	SenderID        int       `json:"sender_id"`
	ConversationID  int       `json:"conversation_id"`
	ParentMessageID *int      `json:"parent_message_id,omitempty"`
	Content         *string   `json:"content,omitempty"`
	SentAt          time.Time `json:"sent_at"`
}

// MediaType dùng các hằng MediaImage, MediaVideo, MediaAudio, MediaFile trong post.go.
type MessageMedia struct {
	ID           int    `json:"id"`
	MessageID    int    `json:"message_id"`
	MediaURL     string `json:"media_url"`
	MediaType    string `json:"media_type"`
	DisplayOrder int    `json:"display_order"`
}
