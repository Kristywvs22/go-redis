package main

import (
	"fmt"
	"strings"
)

// Cmder represents a Redis command.
type Cmder interface {
	Name() string
}

// isIdempotent checks if a command is idempotent.
func isIdempotent(cmd Cmder) bool {
	name := strings.ToUpper(cmd.Name())
	switch name {
	case "GET", "EXISTS", "PING", "TTL", "TYPE", "STRLEN", "HEXISTS", "HGET", "HGETALL", "HKEYS", "HLEN", "HMGET", "HVALS", "LINDEX", "LLEN", "LRANGE", "SCARD", "SISMEMBER", "SMEMBERS", "SRANDMEMBER", "ZCARD", "ZCOUNT", "ZRANGE", "ZRANK", "ZSCORE":
		return true
	default:
		return false
	}
}

// isPipelineSafeToRetry checks if all commands in a pipeline are idempotent.
func isPipelineSafeToRetry(cmds []Cmder) bool {
	for _, cmd := range cmds {
		if !isIdempotent(cmd) {
			return false
		}
	}
	return true
}

// ProcessPipeline simulates the pipeline execution logic.
func ProcessPipeline(cmds []Cmder, maxRetries int) error {
	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := execute(cmds)
		if err != nil {
			if !isPipelineSafeToRetry(cmds) {
				return fmt.Errorf("non-idempotent pipeline failed, aborting retry: %w", err)
			}
			continue
		}
		return nil
	}
	return fmt.Errorf("max retries reached")
}

func execute(cmds []Cmder) error {
	return fmt.Errorf("network error")
}

func main() {
	fmt.Println("Pipeline retry logic initialized.")
}