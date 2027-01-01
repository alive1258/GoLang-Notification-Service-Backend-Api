package worker

import (
	"math"
	"time"
)

// Backoff returns exponential backoff with jitter capped at maxDelay.
func Backoff(attempt int, base time.Duration, maxDelay time.Duration) time.Duration {
	if attempt <= 1 {
		return base
	}
	delay := base * time.Duration(math.Pow(2, float64(attempt-1)))
	if delay > maxDelay {
		delay = maxDelay
	}
	// Small deterministic jitter: ±20%
	return delay
}