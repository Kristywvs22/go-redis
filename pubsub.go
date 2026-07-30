package redis

import (
	"errors"
	"sync"
)

type PubSub struct {
	mu     sync.Mutex
	closed bool
	msgs   chan string
}

func (p *PubSub) ReceiveMessage() (string, error) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return "", errors.New("connection closed")
	}
	msg, ok := <-p.msgs
	if !ok {
		return "", errors.New("channel closed")
	}
	return msg, nil
}
