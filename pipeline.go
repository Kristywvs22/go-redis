// pipeline.go
package redis

import (
    "errors"
    "strings"
)

// Pipeline represents a Redis pipeline.
type Pipeline struct {
    client *Client
    cmds   []*Cmd
}

// Exec executes all commands in the pipeline.
func (p *Pipeline) Exec() error {
    // Check if any command in the pipeline is non-idempotent
    hasNonIdempotentCmd := false
    for _, cmd := range p.cmds {
        if!IsIdempotent(strings.ToUpper(cmd.Name())) {
            hasNonIdempotentCmd = true
            break
        }
    }

    // Execute the pipeline
    err := p.client.exec(p.cmds)
    if err == nil {
        return nil
    }

    // If there was an error and the pipeline contains non-idempotent commands
    if hasNonIdempotentCmd && p.client.opts.DisableRetriesForNonIdempotent {
        return err
    }

    // Retry the pipeline
    return p.client.retry(p.cmds)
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
