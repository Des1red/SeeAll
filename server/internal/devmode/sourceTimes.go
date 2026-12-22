package devmode

import (
	"log"
	"sync"
	"time"
)

type sourceMetric struct {
	Category string
	Duration time.Duration
	Posts    int
	Error    string
}

var (
	sourceMetrics   = make(map[string]sourceMetric)
	sourceMetricsMu sync.Mutex
)

func RecordSource(
	name string,
	category string,
	duration time.Duration,
	posts int,
	err error,
) {

	metric := sourceMetric{
		Category: category,
		Duration: duration,
		Posts:    posts,
	}

	if err != nil {
		metric.Error = err.Error()
	}

	if isPrewarming.Load() {
		logSourceMetric(
			"prewarm source",
			name,
			metric,
		)

		return
	}

	sourceMetricsMu.Lock()
	defer sourceMetricsMu.Unlock()

	sourceMetrics[name] = metric
}

func logSourceMetric(
	prefix string,
	name string,
	metric sourceMetric,
) {

	duration := metric.Duration.Round(
		time.Millisecond,
	)

	if metric.Error != "" {

		log.Printf(
			"%s failed: category=%q source=%q "+
				"duration=%s posts=%d error=%q",
			prefix,
			metric.Category,
			name,
			duration,
			metric.Posts,
			metric.Error,
		)

		return
	}

	log.Printf(
		"%s complete: category=%q source=%q "+
			"duration=%s posts=%d",
		prefix,
		metric.Category,
		name,
		duration,
		metric.Posts,
	)
}

func getSourceMetrics() map[string]sourceMetric {

	sourceMetricsMu.Lock()
	defer sourceMetricsMu.Unlock()

	result := make(
		map[string]sourceMetric,
		len(sourceMetrics),
	)

	for name, metric := range sourceMetrics {
		result[name] = metric
	}

	return result
}

func resetSourceMetrics() {

	sourceMetricsMu.Lock()
	defer sourceMetricsMu.Unlock()

	sourceMetrics = make(
		map[string]sourceMetric,
	)
}
