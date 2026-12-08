package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

var activeConnections atomic.Int64

var pending = newAccumulator()

const maxPendingVisitors = 50000

type dailyVisitor struct {
	Day  string
	Hash string
}

type batch struct {
	Total           int64
	Endpoints       map[string]int64
	Visitors        map[dailyVisitor]struct{}
	DroppedVisitors int64
}

func (b *batch) addVisitor(visitor dailyVisitor) {

	if visitor.Hash == "" {
		return
	}

	if _, exists := b.Visitors[visitor]; exists {
		return
	}

	if len(b.Visitors) >= maxPendingVisitors {

		b.DroppedVisitors++

		return
	}

	b.Visitors[visitor] = struct{}{}
}

func newBatch() batch {

	return batch{
		Endpoints: make(map[string]int64),
		Visitors:  make(map[dailyVisitor]struct{}),
	}
}

func (b batch) empty() bool {

	return b.Total == 0 &&
		len(b.Endpoints) == 0 &&
		len(b.Visitors) == 0
}

type accumulator struct {
	mu      sync.Mutex
	flushMu sync.Mutex

	pending batch
}

func newAccumulator() *accumulator {

	return &accumulator{
		pending: newBatch(),
	}
}

func (a *accumulator) record(
	endpoint string,
	hash string,
	now time.Time,
) {

	visitor := dailyVisitor{
		Day:  now.UTC().Format("2006-01-02"),
		Hash: hash,
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.pending.Total++

	a.pending.Endpoints[endpoint]++

	a.pending.addVisitor(visitor)
}

func (a *accumulator) drain() batch {

	a.mu.Lock()
	defer a.mu.Unlock()

	snapshot := a.pending

	a.pending = newBatch()

	return snapshot
}

func (a *accumulator) restore(snapshot batch) {

	a.mu.Lock()
	defer a.mu.Unlock()

	a.pending.Total += snapshot.Total

	for endpoint, count := range snapshot.Endpoints {

		a.pending.Endpoints[endpoint] += count
	}

	a.pending.DroppedVisitors += snapshot.DroppedVisitors

	for visitor := range snapshot.Visitors {

		a.pending.addVisitor(visitor)
	}
}

func RecordRequest(
	endpoint string,
	hash string,
	now time.Time,
) {

	pending.record(
		endpoint,
		hash,
		now,
	)
}

func IncActive() {
	activeConnections.Add(1)
}

func DecActive() {
	activeConnections.Add(-1)
}

func Active() int64 {
	return activeConnections.Load()
}

func Total() int64 {

	pending.mu.Lock()
	defer pending.mu.Unlock()

	return pending.pending.Total
}

func Endpoints() map[string]int64 {

	pending.mu.Lock()
	defer pending.mu.Unlock()

	result := make(
		map[string]int64,
		len(pending.pending.Endpoints),
	)

	for endpoint, count := range pending.pending.Endpoints {

		result[endpoint] = count
	}

	return result
}
