package chat

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MockServer simulates a realtime backend.
// It reads sent messages from sendCh and pushes received messages to recvCh.
type MockServer struct {
	cfg Config
	// channels are provided by client
	sendCh chan Message
	recvCh chan Message
	ctx    context.Context
	cancel func()
	wg     sync.WaitGroup
}

// NewMockServer creates a mock server instance.
func NewMockServer(cfg Config) *MockServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &MockServer{cfg: cfg, ctx: ctx, cancel: cancel}
}

// Start runs the mock server loops. It MUST be given client's channels.
func (s *MockServer) Start(sendCh, recvCh chan Message) {
	s.sendCh = sendCh
	s.recvCh = recvCh
	// spawn goroutine to echo sent messages (simulate server ack)
	s.wg.Add(1)
	go s.echoLoop()
	// spawn goroutine to generate random incoming messages
	s.wg.Add(1)
	go s.genLoop()
}

// Stop stops the mock server and waits for goroutines to finish.
func (s *MockServer) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
}

func (s *MockServer) echoLoop() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case m, ok := <-s.sendCh:
			if !ok {
				return
			}
			// simulate processing time
			select {
			case <-s.ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
			ack := NewMessage(m.Channel, "server", fmt.Sprintf("ACK: %s", m.Body))
			// send ack to client
			select {
			case <-s.ctx.Done():
				return
			case s.recvCh <- ack:
			}
		}
	}
}

func (s *MockServer) genLoop() {
	defer s.wg.Done()
}
