package chat

import (
	"testing"
	"time"
)

func TestSendMessage(t *testing.T) {
	c := NewClient(Config{})
	defer c.Close()

	if err := c.SendMessage("general", "hello-test"); err != nil {
		t.Fatalf("send failed: %v", err)
	}
}

func TestSubscribeUnsubscribe(t *testing.T) {
	cfg := Config{ReceiveInterval: 300 * time.Millisecond}
	c := NewClient(cfg)
	defer c.Close()

	called := make(chan struct{}, 1)
	c.Subscribe("general", func(m Message) {
		select {
		case called <- struct{}{}:
		default:
		}
	})

	// allow a bot message to arrive
	select {
	case <-called:
	// ok
	case <-time.After(1 * time.Second):
		t.Fatal("expected message from mock server")
	}

	c.Unsubscribe("general")
	// drain any in-flight
	time.Sleep(400 * time.Millisecond)

	// no further messages should be delivered (best-effort)
	select {
	case <-called:
		t.Fatal("received message after unsubscribe")
	default:
		// ok
	}
}
