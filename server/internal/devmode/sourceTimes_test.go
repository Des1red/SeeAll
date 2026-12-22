package devmode

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"
	"time"
)

func TestRecordSourceWarmupMetrics(
	t *testing.T,
) {

	var output bytes.Buffer

	originalWriter := log.Writer()
	originalFlags := log.Flags()
	originalPrewarming := IsPrewarming()

	log.SetOutput(&output)
	log.SetFlags(0)

	SetPrewarming(true)
	resetSourceMetrics()

	t.Cleanup(func() {

		log.SetOutput(originalWriter)
		log.SetFlags(originalFlags)

		SetPrewarming(originalPrewarming)
		resetSourceMetrics()
	})

	RecordSource(
		"BBC",
		"daily",
		1500*time.Millisecond,
		20,
		nil,
	)

	RecordSource(
		"Broken Source",
		"greece",
		2*time.Second,
		0,
		errors.New(
			"expected upstream failure",
		),
	)

	got := output.String()

	expected := []string{
		`prewarm source complete: category="daily" source="BBC" duration=1.5s posts=20`,
		`prewarm source failed: category="greece" source="Broken Source" duration=2s posts=0 error="expected upstream failure"`,
	}

	for _, value := range expected {

		if !strings.Contains(got, value) {

			t.Fatalf(
				"missing log entry %q in:\n%s",
				value,
				got,
			)
		}
	}

	if len(getSourceMetrics()) != 0 {

		t.Fatal(
			"warm-up metrics leaked into request metrics",
		)
	}
}

func TestRecordSourceRequestMetric(
	t *testing.T,
) {

	originalPrewarming := IsPrewarming()

	SetPrewarming(false)
	resetSourceMetrics()

	t.Cleanup(func() {
		SetPrewarming(originalPrewarming)
		resetSourceMetrics()
	})

	RecordSource(
		"BBC",
		"daily",
		500*time.Millisecond,
		10,
		nil,
	)

	metrics := getSourceMetrics()

	metric, exists := metrics["BBC"]

	if !exists {
		t.Fatal("request source metric was not recorded")
	}

	if metric.Category != "daily" {
		t.Fatal("incorrect source category")
	}

	if metric.Duration != 500*time.Millisecond {
		t.Fatal("incorrect source duration")
	}

	if metric.Posts != 10 {
		t.Fatal("incorrect source post count")
	}

	if metric.Error != "" {
		t.Fatal("successful source recorded an error")
	}
}
