package redis

import (
	"context"
	"net"
	"github.com/go-redis/redis/v9/internal/pool"
)

type afterWriteError struct {
	error
}

func (e afterWriteError) Unwrap() error {
	return e.error
}

type ctxKey string
const pipelineCmdsKey ctxKey = "pipelineCmds"

func (c *baseClient) processPipeline(ctx context.Context, cmds []Cmder) error {
	ctx = context.WithValue(ctx, pipelineCmdsKey, cmds)
	return c.withConn(ctx, func(ctx context.Context, cn *pool.Conn) error {
		return c.pipelineProcessCmds(ctx, cn, cmds)
	})
}

func (c *baseClient) pipelineProcessCmds(ctx context.Context, cn *pool.Conn, cmds []Cmder) error {
	if err := c.writeCmd(cn, cmds...); err != nil {
		return err
	}
	if err := c.pipelineReadCmds(cn, cmds); err != nil {
		return afterWriteError{error: err}
	}
	return nil
}

func (c *baseClient) _withConn(ctx context.Context, fn func(context.Context, *pool.Conn) error) error {
	// ... existing withConn setup ...
	for attempt := 0; attempt <= c.opt.MaxRetries; attempt++ {
		// ...
		err := fn(ctx, cn)
		if err != nil {
			originalErr := err
			var afterWrite bool
			if awe, ok := err.(afterWriteError); ok {
				afterWrite = true
				originalErr = awe.error
			}

			if afterWrite && !c.opt.RetryWithNonIdempotent {
				if cmds, ok := ctx.Value(pipelineCmdsKey).([]Cmder); ok && hasNonIdempotentCmd(cmds) {
					return originalErr
				}
			}

			if c.shouldRetry(originalErr, attempt) {
				continue
			}
			return originalErr
		}
		return nil
	}
	return nil
}
