package ratelimit

import (
	"sync"
	"time"
)

// Clock provides an interface for getting the current time.
// This allows for dependency injection and easier testing.
type Clock interface {
	Now() time.Time
}

// realClock implements Clock using the actual system time.
type realClock struct{}

func (realClock) Now() time.Time {
	return time.Now()
}

type Limiter struct {
	mu      sync.RWMutex
	entries map[string][]time.Time
	clock   Clock
}

func New() *Limiter {
	return NewWithClock(realClock{})
}

// NewWithClock creates a new Limiter with a custom clock implementation.
// This is primarily useful for testing.
func NewWithClock(clock Clock) *Limiter {
	l := &Limiter{
		entries: make(map[string][]time.Time),
		clock:   clock,
	}

	go l.cleanup()

	return l
}

func (l *Limiter) Allow(username string, limit int) bool {
	if limit <= 0 {
		return true
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock.Now()
	oneMinuteAgo := now.Add(-1 * time.Minute)

	timestamps := l.entries[username]

	validTimestamps := []time.Time{}
	for _, ts := range timestamps {
		if ts.After(oneMinuteAgo) {
			validTimestamps = append(validTimestamps, ts)
		}
	}

	if len(validTimestamps) >= limit {
		l.entries[username] = validTimestamps
		return false
	}

	validTimestamps = append(validTimestamps, now)
	l.entries[username] = validTimestamps

	return true
}

func (l *Limiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()

		now := l.clock.Now()
		oneMinuteAgo := now.Add(-1 * time.Minute)

		for username, timestamps := range l.entries {
			validTimestamps := []time.Time{}
			for _, ts := range timestamps {
				if ts.After(oneMinuteAgo) {
					validTimestamps = append(validTimestamps, ts)
				}
			}

			if len(validTimestamps) == 0 {
				delete(l.entries, username)
			} else {
				l.entries[username] = validTimestamps
			}
		}

		l.mu.Unlock()
	}
}

func (l *Limiter) GetQueryCount(username string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	timestamps := l.entries[username]
	oneMinuteAgo := l.clock.Now().Add(-1 * time.Minute)

	count := 0
	for _, ts := range timestamps {
		if ts.After(oneMinuteAgo) {
			count++
		}
	}

	return count
}
