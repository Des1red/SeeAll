package analytics

import (
	"sync"
	"time"
)

const (
	globalRate  = 20.0
	globalBurst = 60.0

	visitorRate  = 0.5
	visitorBurst = 12.0

	maxVisitorBuckets = 10000

	visitorBucketTTL = 10 * time.Minute
	sweepInterval    = time.Minute

	maxConcurrent = 8
)

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func (b *tokenBucket) take(
	now time.Time,
	rate float64,
	capacity float64,
) bool {

	if b.last.IsZero() {

		b.tokens = capacity
		b.last = now

	} else if now.After(b.last) {

		elapsed := now.Sub(b.last).Seconds()

		b.tokens = min(
			capacity,
			b.tokens+elapsed*rate,
		)

		b.last = now
	}

	if b.tokens < 1 {
		return false
	}

	b.tokens--

	return true
}

type visitorBucket struct {
	bucket   tokenBucket
	lastSeen time.Time
}

type Limiter struct {
	mu sync.Mutex

	global tokenBucket

	visitors map[string]*visitorBucket

	lastSweep time.Time

	slots chan struct{}
}

func NewLimiter() *Limiter {

	return &Limiter{
		visitors: make(
			map[string]*visitorBucket,
		),

		slots: make(
			chan struct{},
			maxConcurrent,
		),
	}
}

func (l *Limiter) AllowRequest(
	now time.Time,
) bool {

	l.mu.Lock()
	defer l.mu.Unlock()

	return l.global.take(
		now,
		globalRate,
		globalBurst,
	)
}

func (l *Limiter) AllowVisitor(
	id string,
	now time.Time,
) bool {

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lastSweep.IsZero() ||
		now.Sub(l.lastSweep) >= sweepInterval {

		for key, entry := range l.visitors {

			if now.Sub(entry.lastSeen) >= visitorBucketTTL {
				delete(l.visitors, key)
			}
		}

		l.lastSweep = now
	}

	entry, ok := l.visitors[id]

	if !ok {

		if len(l.visitors) >= maxVisitorBuckets {
			return false
		}

		entry = &visitorBucket{}

		l.visitors[id] = entry
	}

	if now.After(entry.lastSeen) {
		entry.lastSeen = now
	}

	return entry.bucket.take(
		now,
		visitorRate,
		visitorBurst,
	)
}

func (l *Limiter) Acquire() bool {

	select {

	case l.slots <- struct{}{}:
		return true

	default:
		return false
	}
}

func (l *Limiter) Release() {
	<-l.slots
}
