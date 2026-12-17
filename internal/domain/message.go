package domain

import "errors"

var ErrMessageNotFound = errors.New("message not found")

const (
	MessageStatusPending    = "pending"
	MessageStatusProcessing = "processing"
	MessageStatusSent       = "sent"
	MessageStatusFailed     = "failed"
)

type ClaimedMessage struct {
	ID        string
	Recipient string
	Channel   int16
	Subject   string
	Content   string
	Data      map[string]any
	Attempt   int64
}
