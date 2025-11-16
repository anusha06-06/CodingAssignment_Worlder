package chat

import "errors"

var (
	ErrClientClosed = errors.New("client is closed")
	ErrNotConnected = errors.New("client not connected")
)
