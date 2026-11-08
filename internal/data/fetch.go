package data

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/moebiusmania/atmmi-info-ui/internal/atm"
)

var getJSON = atm.GetJSON

// How long upstream results are reused. Caching bounds the upstream traffic to one request per
// source and TTL, whatever the number of visitors (the dashboard and the JSON API share it).
const (
	transitTTL = 30 * time.Second // ATM homepage, surface alerts, giromilano API
	weatherTTL = 5 * time.Minute  // Open-Meteo updates every 15 minutes
	airTTL     = 10 * time.Minute // ARPA readings are hourly at best
	errorTTL   = 15 * time.Second // failures are retried sooner, but not on every request
)

// cache memoizes a fetch for a TTL and shares one in-flight fetch between concurrent callers.
// Cached values are shared between requests: callers must not modify them.
type cache[T any] struct {
	ttl   time.Duration
	fetch func(context.Context) (T, error)

	mu      sync.Mutex
	value   T
	err     error
	expires time.Time
	flight  *flight[T]
}

type flight[T any] struct {
	done  chan struct{}
	value T
	err   error
}

func newCache[T any](ttl time.Duration, fetch func(context.Context) (T, error)) *cache[T] {
	return &cache[T]{ttl: ttl, fetch: fetch}
}

// get returns the cached value, fetching it when expired. A canceled ctx stops the wait, not
// the fetch, which other callers may be waiting for.
func (c *cache[T]) get(ctx context.Context) (T, error) {
	c.mu.Lock()
	if time.Now().Before(c.expires) {
		value, err := c.value, c.err
		c.mu.Unlock()
		return value, err
	}
	f := c.flight
	if f == nil {
		f = &flight[T]{done: make(chan struct{})}
		c.flight = f
		go c.run(f)
	}
	c.mu.Unlock()

	select {
	case <-f.done:
		return f.value, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

func (c *cache[T]) run(f *flight[T]) {
	defer close(f.done)
	defer func() {
		// The fetch runs outside the request goroutine: a panic would crash the server.
		if r := recover(); r != nil {
			f.err = fmt.Errorf("%v", r)
		}
		ttl := c.ttl
		if f.err != nil {
			ttl = errorTTL
		}
		c.mu.Lock()
		c.value, c.err, c.expires, c.flight = f.value, f.err, time.Now().Add(ttl), nil
		c.mu.Unlock()
	}()
	// The upstream client timeout bounds the fetch.
	f.value, f.err = c.fetch(context.Background())
}
