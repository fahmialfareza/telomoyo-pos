package redisinfra

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestIsSessionCacheTimeout(t *testing.T) {
	t.Parallel()

	expired, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-expired.Done()

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"deadline exceeded", context.DeadlineExceeded, true},
		{"expired context error", expired.Err(), true},
		{"wrapped deadline", fmt.Errorf("get: %w", context.DeadlineExceeded), true},
		{"canceled", context.Canceled, false},
		{"redis nil", redis.Nil, false},
		{"other failure", errors.New("connection refused"), false},
	}
	for _, tc := range cases {
		if got := isSessionCacheTimeout(tc.err); got != tc.want {
			t.Errorf("%s: isSessionCacheTimeout(%v) = %v, want %v", tc.name, tc.err, got, tc.want)
		}
	}
}

// A Redis that accepts connections but never answers (as while it wakes from
// sleep) must surface as a session-cache timeout, not another error class.
func TestGetTimesOutAgainstUnresponsiveRedis(t *testing.T) {
	t.Parallel()

	listener := newSilentListener(t)
	cache, err := New("redis://"+listener.Addr().String(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), sessionCacheTimeout)
	defer cancel()
	getErr := cache.client.Get(ctx, cache.key([]byte("token"))).Err()
	if !isSessionCacheTimeout(getErr) {
		t.Fatalf("Get error = %v, want a context deadline", getErr)
	}
	if _, ok := cache.Get(context.Background(), []byte("token")); ok {
		t.Fatal("Get reported a hit against an unresponsive Redis")
	}
	if elapsed := time.Since(start); elapsed > 3*sessionCacheTimeout {
		t.Fatalf("Get took %v, want it capped near %v", elapsed, sessionCacheTimeout)
	}
}

func newSilentListener(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var conns []net.Conn
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conns = append(conns, conn) // hold open, never reply
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		<-done
		for _, conn := range conns {
			conn.Close()
		}
	})
	return listener
}
