// client.go
package redis

import (
    "time"
)

// Options represents the configuration options for the Redis client.
type Options struct {
    // Other existing options
    DisableRetriesForNonIdempotent bool
}

// NewClient creates a new Redis client with the given options.
func NewClient(opts *Options) *Client {
    if opts == nil {
        opts = &Options{}
    }
    return &Client{
        opts: opts,
    }
}

// Client represents a Redis client.
type Client struct {
    opts *Options
}

// exec is a helper function to execute the commands.
func (c *Client) exec(cmds []*Cmd) error {
    // Implementation of the actual command execution
    //...
}

// retry is a helper function to retry the commands.
func (c *Client) retry(cmds []*Cmd) error {
    // Implementation of the retry logic
    //...
}
