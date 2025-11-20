package ratelimit

import (
	"sync"
	"testing"
	"time"
)

// fakeClock is a mock clock implementation for testing.
type fakeClock struct {
	mu      sync.RWMutex
	current time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{current: start}
}

func (f *fakeClock) Now() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.current
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.current = f.current.Add(d)
}

func TestLimiter_Allow(t *testing.T) {
	limiter := New()

	tests := []struct {
		name     string
		username string
		limit    int
		queries  int
		want     bool
	}{
		{
			name:     "allow within limit",
			username: "user1",
			limit:    10,
			queries:  5,
			want:     true,
		},
		{
			name:     "deny when exceeding limit",
			username: "user2",
			limit:    3,
			queries:  4,
			want:     false,
		},
		{
			name:     "allow unlimited when limit is 0",
			username: "user3",
			limit:    0,
			queries:  100,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lastResult bool
			for i := 0; i < tt.queries; i++ {
				lastResult = limiter.Allow(tt.username, tt.limit)
			}
			if lastResult != tt.want {
				t.Errorf("Allow() = %v, want %v", lastResult, tt.want)
			}
		})
	}
}

func TestLimiter_SlidingWindow(t *testing.T) {
	clock := newFakeClock(time.Now())
	limiter := NewWithClock(clock)
	username := "testuser"
	limit := 5

	// Make 5 queries (should all succeed)
	for i := 0; i < 5; i++ {
		if !limiter.Allow(username, limit) {
			t.Errorf("Query %d should be allowed", i+1)
		}
	}

	// 6th query should be denied
	if limiter.Allow(username, limit) {
		t.Error("6th query should be denied")
	}

	// Advance time by 61 seconds to ensure window has moved
	clock.Advance(61 * time.Second)

	// After window slides, should be allowed again
	if !limiter.Allow(username, limit) {
		t.Error("Query after window slide should be allowed")
	}
}

func TestLimiter_GetQueryCount(t *testing.T) {
	limiter := New()
	username := "testuser"
	limit := 10

	// Make 3 queries
	for i := 0; i < 3; i++ {
		limiter.Allow(username, limit)
	}

	count := limiter.GetQueryCount(username)
	if count != 3 {
		t.Errorf("GetQueryCount() = %d, want 3", count)
	}
}

func TestLimiter_PerUserIsolation(t *testing.T) {
	limiter := New()
	limit := 3

	// User1 makes 3 queries
	for i := 0; i < 3; i++ {
		if !limiter.Allow("user1", limit) {
			t.Errorf("User1 query %d should be allowed", i+1)
		}
	}

	// User1's 4th query should be denied
	if limiter.Allow("user1", limit) {
		t.Error("User1's 4th query should be denied")
	}

	// User2 should still be able to make queries (different user)
	for i := 0; i < 3; i++ {
		if !limiter.Allow("user2", limit) {
			t.Errorf("User2 query %d should be allowed", i+1)
		}
	}
}
