package chat

// HandlerFunc is a convenient function type for message handlers.
type HandlerFunc func(msg Message)

// MessageHandler interface allows more complex handlers if needed.
type MessageHandler interface {
	HandleMessage(msg Message)
}

// wrapper to adapt HandlerFunc to MessageHandler
type handlerAdapter struct {
	fn HandlerFunc
}

func (h handlerAdapter) HandleMessage(msg Message) { h.fn(msg) }
