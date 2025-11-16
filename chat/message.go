package chat

import "time"

// Message represents a chat or stream event.
type Message struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	Sender    string    `json:"sender"`
	Body      string    `json:"body"`
	Timestamp time.Time `json:"timestamp"`
}

// NewMessage is a simple factory for messages.
func NewMessage(channel, sender, body string) Message {
	return Message{
		ID:        generateID(),
		Channel:   channel,
		Sender:    sender,
		Body:      body,
		Timestamp: time.Now(),
	}
}
