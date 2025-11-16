package chat

import "time"

// Config holds configuration for the SDK client.
type Config struct {
	APIKey          string
	Endpoint        string        // mocked: not actually used to connect
	ReceiveInterval time.Duration // interval at which mock server emits messages
	// ReconnectStrategy could be added here
}

// Validate the config and set defaults.
func (c *Config) validate() {
	if c.ReceiveInterval == 0 {
		c.ReceiveInterval = 1 * time.Second
	}
}
