package data

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheSharesFetches(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	c := newCache(time.Minute, func(context.Context) (int, error) {
		<-release
		return int(calls.Add(1)), nil
	})

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if v, err := c.get(t.Context()); v != 1 || err != nil {
				t.Errorf("get() = %d, %v; want 1, nil", v, err)
			}
		})
	}
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()

	if v, _ := c.get(t.Context()); v != 1 {
		t.Errorf("get() after fetch = %d, want the cached 1", v)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("fetch ran %d times, want 1", n)
	}
}

func TestCacheExpiresAndRecoversPanics(t *testing.T) {
	var calls atomic.Int32
	c := newCache(time.Minute, func(context.Context) (int, error) {
		if calls.Add(1) == 1 {
			panic("boom")
		}
		return 2, nil
	})

	if _, err := c.get(t.Context()); err == nil || err.Error() != "boom" {
		t.Fatalf("get() error = %v, want boom", err)
	}
	c.mu.Lock()
	c.expires = time.Time{} // skip the error TTL
	c.mu.Unlock()
	if v, err := c.get(t.Context()); v != 2 || err != nil {
		t.Errorf("get() after expiry = %d, %v; want 2, nil", v, err)
	}
}

func TestCacheCanceledWait(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	c := newCache(time.Minute, func(context.Context) (int, error) {
		<-release
		return 1, nil
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.get(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("get() error = %v, want context.Canceled", err)
	}
}
