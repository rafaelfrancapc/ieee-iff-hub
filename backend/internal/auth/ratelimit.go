package auth

import (
	"sync"
	"time"
)

// RateLimiter limits repeated login attempts per client IP within a sliding window.
type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	limit    int
	window   time.Duration
}

// NewRateLimiter creates a per-IP sliding-window rate limiter.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		attempts: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

// Allow checks if an IP is within the allowed request budget and records the attempt.
func (r *RateLimiter) Allow(ip string) bool {
	now := time.Now()
	cutoff := now.Add(-r.window)

	r.mu.Lock()
	defer r.mu.Unlock()

	prev := r.attempts[ip]
	valid := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	if len(valid) >= r.limit {
		r.attempts[ip] = valid
		return false
	}
	r.attempts[ip] = append(valid, now)
	return true
}
