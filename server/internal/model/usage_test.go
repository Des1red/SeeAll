package model

import (
	"sync"
	"testing"
)

func TestFuncUsageConcurrent(t *testing.T) {

	ResetFuncUsage()

	t.Cleanup(ResetFuncUsage)

	const workers = 100

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {

		wg.Add(1)

		go func() {

			defer wg.Done()

			RecordRSSUsage()
			RecordJSONRSSUsage()
			RecordAtomUsage()
		}()
	}

	wg.Wait()

	usage := TakeFuncUsage()

	if usage.RSS != workers {
		t.Fatalf(
			"expected %d RSS uses, got %d",
			workers,
			usage.RSS,
		)
	}

	if usage.JSONRSS != workers {
		t.Fatalf(
			"expected %d JSON-RSS uses, got %d",
			workers,
			usage.JSONRSS,
		)
	}

	if usage.Atom != workers {
		t.Fatalf(
			"expected %d Atom uses, got %d",
			workers,
			usage.Atom,
		)
	}

	empty := TakeFuncUsage()

	if empty != (FuncUsage{}) {
		t.Fatalf(
			"usage counters were not reset: %+v",
			empty,
		)
	}
}
