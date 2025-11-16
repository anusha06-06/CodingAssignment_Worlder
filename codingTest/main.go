package main

import (
	"fmt"
	"time"

	"github.com/codingAssignment/realtime-sdk/chat"
)

// Simulate two chat clients: person1 and person2
func main() {
	// Create two separate clients to simulate 2 real users
	cfg := chat.Config{
		APIKey:          "demo",
		Endpoint:        "wss://mock",
		ReceiveInterval: 1 * time.Second,
	}

	person1 := chat.NewClient(cfg)
	person2 := chat.NewClient(cfg)

	// Subscribe person1
	person1.Subscribe("general", func(m chat.Message) {
		fmt.Printf("[Person1 receives] %s: %s\n", m.Sender, m.Body)
	})

	// Subscribe person2
	person2.Subscribe("general", func(m chat.Message) {
		fmt.Printf("[Person2 receives] %s: %s\n", m.Sender, m.Body)
	})

	// Simulated conversation messages
	conversation := []struct {
		sender   *chat.Client
		senderID string
		text     string
	}{
		{person1, "person1", "hi"},
		{person2, "person2", "hello! How are you doing?"},
		{person1, "person1", "I'm fine, how about you?"},
		{person1, "person1", "Can we catch up today at 5pm?"},
		{person2, "person2", "Sure, DM me the location."},
		{person1, "person1", "https://maps.app.goo.gl/5Ugxh6AfkSM36Xkd8"},
		{person1, "person1", "See you there! bye"},
		{person2, "person2", "See you ASAP!"},
	}

	// Send messages with delays to simulate realistic chat
	for _, msg := range conversation {
		fmt.Printf("\n>> %s sends: %s\n", msg.senderID, msg.text)
		msg.sender.SendMessage("general", msg.text)
		time.Sleep(800 * time.Millisecond)
	}

	// Allow time for all async receive events to print
	time.Sleep(3 * time.Second)

	fmt.Println("Closing chat...")
	person1.Close()
	person2.Close()
}
