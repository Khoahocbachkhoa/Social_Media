package model

import "time"

const (
	NotificationReacted        = "REACTED"
	NotificationCommented      = "COMMENTED"
	NotificationFriendRequest  = "FRIEND_REQUEST"
	NotificationFriendAccepted = "FRIEND_ACCEPTED"
	NotificationMessaged       = "MESSAGED"
)

type Notification struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	SenderID   int       `json:"sender_id"`
	ReceiverID int       `json:"receiver_id"`
	PostID     *int      `json:"post_id,omitempty"`
	CommentID  *int      `json:"comment_id,omitempty"`
	MessageID  *int      `json:"message_id,omitempty"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}
