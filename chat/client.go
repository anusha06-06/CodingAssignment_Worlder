package chat

import (
	"sync"
	"time"
)

// Client manages a realtime chat connection with a mock server backend.
type Client struct {
	cfg         Config
	mock        *MockServer
	sendCh      chan Message
	recvCh      chan Message
	subscribers map[string][]MessageHandler
	closed      bool
	mu          sync.RWMutex
	wg          sync.WaitGroup
}

// SendMessage sends a message to the given channel.
func (c *Client) SendMessage(channel, body string) error {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()
		return ErrClientClosed
	}
	c.mu.RUnlock()

	m := NewMessage(channel, "me", body)

	// Non-blocking send with timeout
	select {
	case c.sendCh <- m:
		return nil
	case <-time.After(500 * time.Millisecond):
		return ErrNotConnected
	}
}

// NewClient creates and starts a new chat client.
func NewClient(cfg Config) *Client {
	cfg.validate()
	sendCh := make(chan Message, 10)
	recvCh := make(chan Message, 10)
	mock := NewMockServer(cfg)
	mock.Start(sendCh, recvCh)

	c := &Client{
		cfg:         cfg,
		mock:        mock,
		sendCh:      sendCh,
		recvCh:      recvCh,
		subscribers: make(map[string][]MessageHandler),
	}

	// start receiver loop
	c.wg.Add(1)
	go c.recvLoop()

	return c
}

// Subscribe registers a handler for a channel.
func (c *Client) Subscribe(channel string, h HandlerFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	var mh MessageHandler = handlerAdapter{fn: h}
	c.subscribers[channel] = append(c.subscribers[channel], mh)
}

// Unsubscribe removes all handlers for a channel.
func (c *Client) Unsubscribe(channel string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.subscribers, channel)
}

// Close gracefully shuts down the client and mock server.
func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	close(c.sendCh)
	c.mu.Unlock()

	// stop backend
	c.mock.Stop()

	// close recv channel after mock is done
	close(c.recvCh)

	c.wg.Wait()
	return nil
}

// recvLoop listens on recvCh and dispatches messages to subscribers.
func (c *Client) recvLoop() {
	defer c.wg.Done()
	for m := range c.recvCh {
		c.mu.RLock()
		handlers := c.subscribers[m.Channel]
		c.mu.RUnlock()

		for _, h := range handlers {
			h := h
			go func(msg Message) {
				h.HandleMessage(msg)
			}(m)
		}
	}
}
