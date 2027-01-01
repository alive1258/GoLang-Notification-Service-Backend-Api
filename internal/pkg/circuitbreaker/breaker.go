package circuitbreaker

import (
	"sync"
	"time"
)

type state int

const (
	closed state = iota
	open
	halfOpen
)

type Breaker struct {
	mu           sync.Mutex
	state        state
	failures     int
	failureLimit int
	resetTimeout time.Duration
	openedAt     time.Time
}

func New(failureLimit int, resetTimeout time.Duration) *Breaker {
	return &Breaker{failureLimit: failureLimit, resetTimeout: resetTimeout}
}

func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == closed || b.state == halfOpen {
		return true
	}
	if time.Since(b.openedAt) >= b.resetTimeout {
		b.state = halfOpen
		return true
	}
	return false
}

func (b *Breaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.state = closed
}

func (b *Breaker) Failure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.failureLimit {
		b.state = open
		b.openedAt = time.Now()
	}
}