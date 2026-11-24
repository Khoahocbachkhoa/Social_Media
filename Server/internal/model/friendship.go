package model

import "time"

const (
	FriendshipPending  = "PENDING"
	FriendshipAccepted = "ACCEPTED"
)

// PK: <RequesterID, AddresseeID>
type Friendship struct {
	RequesterID int       `json:"requester_id"`
	AddresseeID int       `json:"addressee_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
