package domain

import "errors"

var ErrTemplateNotFound = errors.New("template not found")
var ErrTemplateInUse = errors.New("template is referenced by messages")

const (
	ChannelEmail int16 = 1
	ChannelSMS   int16 = 2
)

type Template struct {
	TemplateID string
	SourceID   string
	Name       string
	Subject    string
	Content    string
	Channel    int16
	Status     int16
}

type TemplateUpdate struct {
	SourceID *string
	Name     *string
	Subject  *string
	Content  *string
	Channel  *int16
}
