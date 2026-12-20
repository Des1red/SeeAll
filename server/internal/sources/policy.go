package sources

import "time"

type FetchPolicy time.Duration

const (
	PolicyFlexible FetchPolicy = FetchPolicy(30 * time.Second)
	PolicyStandard FetchPolicy = FetchPolicy(2 * time.Minute)
	PolicyModerate FetchPolicy = FetchPolicy(5 * time.Minute)
	PolicyStrict   FetchPolicy = FetchPolicy(30 * time.Minute)
)

const (
	DefaultPolicy = PolicyStandard

	maxStaleAge     = 24 * time.Hour
	minFailureDelay = time.Minute
	rateLimitDelay  = 15 * time.Minute
)

func (p FetchPolicy) Interval() time.Duration {

	if p <= 0 {
		return time.Duration(DefaultPolicy)
	}

	return max(
		time.Duration(p),
		time.Duration(PolicyFlexible),
	)
}
