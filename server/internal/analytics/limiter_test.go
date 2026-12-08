package analytics

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var limiterTestTime = time.Unix(
	1700000000,
	0,
)

func TestGlobalLimiter(t *testing.T) {

	limiter := NewLimiter()

	now := limiterTestTime

	for i := 0; i < int(globalBurst); i++ {

		if !limiter.AllowRequest(now) {

			t.Fatalf(
				"request %d rejected prematurely",
				i,
			)
		}
	}

	if limiter.AllowRequest(now) {
		t.Fatal("global burst capacity exceeded")
	}

	if !limiter.AllowRequest(
		now.Add(time.Second / 20),
	) {
		t.Fatal("global bucket did not refill")
	}
}

func TestVisitorLimiter(t *testing.T) {

	limiter := NewLimiter()

	now := limiterTestTime

	for i := 0; i < int(visitorBurst); i++ {

		if !limiter.AllowVisitor("visitor-a", now) {

			t.Fatalf(
				"visitor request %d rejected prematurely",
				i,
			)
		}
	}

	if limiter.AllowVisitor("visitor-a", now) {
		t.Fatal("visitor burst capacity exceeded")
	}

	// Other visitors have independent buckets.
	if !limiter.AllowVisitor("visitor-b", now) {
		t.Fatal("unrelated visitor was rejected")
	}

	// One second is insufficient for a new token.
	if limiter.AllowVisitor(
		"visitor-a",
		now.Add(time.Second),
	) {
		t.Fatal("visitor bucket refilled too early")
	}

	// Two seconds should replenish one token.
	if !limiter.AllowVisitor(
		"visitor-a",
		now.Add(2*time.Second),
	) {
		t.Fatal("visitor bucket did not refill")
	}
}

func TestLimiterBoundedStorage(t *testing.T) {

	limiter := NewLimiter()

	now := limiterTestTime

	for i := 0; i < maxVisitorBuckets; i++ {

		id := fmt.Sprint(i)

		if !limiter.AllowVisitor(id, now) {

			t.Fatalf(
				"visitor %d rejected prematurely",
				i,
			)
		}
	}

	if limiter.AllowVisitor("extra", now) {
		t.Fatal("visitor storage limit exceeded")
	}

	// Existing visitors should still be accepted.
	if !limiter.AllowVisitor("0", now) {
		t.Fatal("existing visitor was rejected")
	}

	// Expired entries should be removed.
	if !limiter.AllowVisitor(
		"extra",
		now.Add(visitorBucketTTL),
	) {
		t.Fatal("expired visitor buckets were not removed")
	}

	if len(limiter.visitors) != 1 {

		t.Fatalf(
			"expected one remaining visitor bucket, got %d",
			len(limiter.visitors),
		)
	}
}

func TestLimiterConcurrency(t *testing.T) {

	limiter := NewLimiter()

	for i := 0; i < maxConcurrent; i++ {

		if !limiter.Acquire() {

			t.Fatalf(
				"slot %d rejected prematurely",
				i,
			)
		}
	}

	if limiter.Acquire() {
		t.Fatal("concurrency capacity exceeded")
	}

	limiter.Release()

	if !limiter.Acquire() {
		t.Fatal("released slot was not available")
	}

	for i := 0; i < maxConcurrent; i++ {
		limiter.Release()
	}
}

func TestLimiterConcurrentRequests(t *testing.T) {

	limiter := NewLimiter()

	var wg sync.WaitGroup
	var allowed atomic.Int64

	for i := 0; i < 200; i++ {

		wg.Add(1)

		go func() {

			defer wg.Done()

			if limiter.AllowRequest(limiterTestTime) {
				allowed.Add(1)
			}
		}()
	}

	wg.Wait()

	if allowed.Load() != int64(globalBurst) {

		t.Fatalf(
			"expected %d allowed requests, got %d",
			int64(globalBurst),
			allowed.Load(),
		)
	}
}
