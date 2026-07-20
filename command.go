package redis

import (
	"strings"
)

// isIdempotentCmd checks if a command is idempotent.
func isIdempotentCmd(cmd Cmder) bool {
	name := strings.ToLower(cmd.Name())
	switch name {
	case "incr", "decr", "incrby", "decrby", "incrbyfloat",
		"lpush", "rpush", "sadd", "zincrby", "xadd", "append",
		"lpushx", "rpushx", "linsert", "lset", "lrem", "lpop", "rpop",
		"spop", "srem", "smove", "zadd", "zrem", "zpopmin", "zpopmax":
		return false
	case "set":
		// Check for GET modifier in SET command
		args := cmd.Args()
		for i := 3; i < len(args); i++ {
			if arg, ok := args[i].(string); ok && strings.ToLower(arg) == "get" {
				return false
			}
		}
		return true
	default:
		switch name {
		case "get", "del", "exists", "hexists", "hget", "hmget", "ping",
			"hset", "hsetnx", "hdel", "setnx", "setex", "psetex",
			"select", "auth", "quit", "echo", "info", "ttl", "pttl",
			"type", "keys", "scan", "hkeys", "hvals", "hgetall", "hscan",
			"sismember", "smembers", "scard", "sdiff", "sinter", "sunion",
			"sscan", "zscore", "zcard", "zrange", "zrevrange", "zrangebyscore",
			"zrevrangebyscore", "zscan":
			return true
		}
		return false
	}
}

// hasNonIdempotentCmd checks if a slice of commands contains any non-idempotent command.
func hasNonIdempotentCmd(cmds []Cmder) bool {
	for _, cmd := range cmds {
		if !isIdempotentCmd(cmd) {
			return true
		}
	}
	return false
}
