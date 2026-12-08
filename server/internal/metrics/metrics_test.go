package metrics

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestRecordRequest(t *testing.T) {

	a := newAccumulator()

	now := time.Date(
		2026, 12, 8,
		12, 0, 0, 0,
		time.UTC,
	)

	a.record("/news/tech", "visitor-a", now)
	a.record("/news/tech", "visitor-a", now)
	a.record("/news/daily", "visitor-b", now)

	snapshot := a.drain()

	if snapshot.Total != 3 {
		t.Fatalf(
			"expected 3 requests, got %d",
			snapshot.Total,
		)
	}

	if snapshot.Endpoints["/news/tech"] != 2 {
		t.Fatal("incorrect tech endpoint count")
	}

	if snapshot.Endpoints["/news/daily"] != 1 {
		t.Fatal("incorrect daily endpoint count")
	}

	if len(snapshot.Visitors) != 2 {
		t.Fatal("incorrect unique visitor count")
	}

	if !a.drain().empty() {
		t.Fatal("draining did not reset accumulator")
	}
}

func TestVisitorMidnightBoundary(t *testing.T) {

	a := newAccumulator()

	before := time.Date(
		2026, 12, 8,
		23, 59, 59, 0,
		time.UTC,
	)

	after := before.Add(time.Second)

	a.record("/news/tech", "visitor-a", before)
	a.record("/news/tech", "visitor-a", after)

	snapshot := a.drain()

	if len(snapshot.Visitors) != 2 {
		t.Fatal("visitor must be counted on both UTC days")
	}

	expected := []dailyVisitor{
		{
			Day:  "2026-12-08",
			Hash: "visitor-a",
		},
		{
			Day:  "2026-12-09",
			Hash: "visitor-a",
		},
	}

	for _, visitor := range expected {

		if _, ok := snapshot.Visitors[visitor]; !ok {

			t.Fatalf(
				"missing visitor record: %+v",
				visitor,
			)
		}
	}
}

func TestVisitorUTCConversion(t *testing.T) {

	a := newAccumulator()

	location := time.FixedZone(
		"EET",
		2*60*60,
	)

	now := time.Date(
		2026, 12, 9,
		1, 0, 0, 0,
		location,
	)

	a.record("/news/tech", "visitor-a", now)

	snapshot := a.drain()

	expected := dailyVisitor{
		Day:  "2026-12-08",
		Hash: "visitor-a",
	}

	if _, ok := snapshot.Visitors[expected]; !ok {
		t.Fatal("visitor date was not converted to UTC")
	}
}

func TestRestoreBatch(t *testing.T) {

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	a.record("/news/tech", "visitor-a", now)
	a.record("/news/tech", "visitor-b", now)

	failed := a.drain()

	// Requests arriving while the detached
	// batch is being written to SQLite.
	a.record("/news/tech", "visitor-a", now)
	a.record("/news/daily", "visitor-c", now)

	a.restore(failed)

	snapshot := a.drain()

	if snapshot.Total != 4 {
		t.Fatal("requests were lost during restoration")
	}

	if snapshot.Endpoints["/news/tech"] != 3 {
		t.Fatal("endpoint counts were not merged")
	}

	if snapshot.Endpoints["/news/daily"] != 1 {
		t.Fatal("new requests were overwritten")
	}

	if len(snapshot.Visitors) != 3 {
		t.Fatal("visitor restoration did not deduplicate")
	}
}

func TestConcurrentRecordRequests(t *testing.T) {

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	const (
		workers   = 100
		perWorker = 100
	)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {

		wg.Add(1)

		go func(id int) {

			defer wg.Done()

			hash := fmt.Sprintf(
				"visitor-%d",
				id,
			)

			for j := 0; j < perWorker; j++ {

				a.record(
					"/news/tech",
					hash,
					now,
				)
			}

		}(i)
	}

	wg.Wait()

	snapshot := a.drain()

	expected := int64(
		workers * perWorker,
	)

	if snapshot.Total != expected {

		t.Fatalf(
			"expected %d requests, got %d",
			expected,
			snapshot.Total,
		)
	}

	if snapshot.Endpoints["/news/tech"] != expected {
		t.Fatal("endpoint counter lost concurrent requests")
	}

	if len(snapshot.Visitors) != workers {
		t.Fatal("incorrect concurrent visitor count")
	}
}

func TestConcurrentDrainAndRestore(t *testing.T) {

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	const (
		workers   = 20
		perWorker = 200
	)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {

		wg.Add(1)

		go func(id int) {

			defer wg.Done()

			hash := fmt.Sprintf(
				"visitor-%d",
				id,
			)

			for j := 0; j < perWorker; j++ {

				a.record(
					"/news/tech",
					hash,
					now,
				)
			}

		}(i)
	}

	// Simulate repeated failed flushes
	// while incoming requests continue.
	wg.Add(1)

	go func() {

		defer wg.Done()

		for i := 0; i < 200; i++ {

			snapshot := a.drain()

			a.restore(snapshot)
		}
	}()

	wg.Wait()

	snapshot := a.drain()

	expected := int64(
		workers * perWorker,
	)

	if snapshot.Total != expected {

		t.Fatalf(
			"expected %d requests, got %d",
			expected,
			snapshot.Total,
		)
	}

	if snapshot.Endpoints["/news/tech"] != expected {
		t.Fatal("endpoint counts became inconsistent")
	}

	if len(snapshot.Visitors) != workers {
		t.Fatal("visitor records became inconsistent")
	}
}

func TestVisitorBufferLimit(t *testing.T) {

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	for i := 0; i < maxPendingVisitors+100; i++ {

		a.record(
			"/news/tech",
			fmt.Sprintf("visitor-%d", i),
			now,
		)
	}

	snapshot := a.drain()

	if len(snapshot.Visitors) != maxPendingVisitors {
		t.Fatal("visitor buffer exceeded its limit")
	}

	if snapshot.DroppedVisitors != 100 {

		t.Fatalf(
			"expected 100 omitted observations, got %d",
			snapshot.DroppedVisitors,
		)
	}

	expected := int64(maxPendingVisitors + 100)

	if snapshot.Total != expected {
		t.Fatal("visitor limit affected total request count")
	}

	if snapshot.Endpoints["/news/tech"] != expected {
		t.Fatal("visitor limit affected endpoint count")
	}
}

func TestVisitorBufferLimitDuringRestore(t *testing.T) {

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	// A full batch is detached for persistence.
	for i := 0; i < maxPendingVisitors; i++ {

		a.record(
			"/news/tech",
			fmt.Sprintf("old-%d", i),
			now,
		)
	}

	failed := a.drain()

	// New requests arrive during the failed flush.
	for i := 0; i < 100; i++ {

		a.record(
			"/news/daily",
			fmt.Sprintf("new-%d", i),
			now,
		)
	}

	a.restore(failed)

	snapshot := a.drain()

	if len(snapshot.Visitors) != maxPendingVisitors {
		t.Fatal("restoration exceeded visitor capacity")
	}

	if snapshot.DroppedVisitors != 100 {
		t.Fatal("incorrect omitted observation count")
	}

	if snapshot.Total != int64(maxPendingVisitors+100) {
		t.Fatal("restoration lost aggregate requests")
	}

	if snapshot.Endpoints["/news/tech"] != int64(maxPendingVisitors) {
		t.Fatal("restoration lost original endpoint count")
	}

	if snapshot.Endpoints["/news/daily"] != 100 {
		t.Fatal("restoration lost new endpoint count")
	}
}
