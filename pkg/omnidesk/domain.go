package omnidesk

import "time"

// RateLimitInfo holds the OmniDesk quota headers from any response.
type RateLimitInfo struct {
	LimitPerMinute int
	CallsLeft      int
	RetryAfter     time.Duration
}

// ListResult carries one entity-name-keyed page plus the response quota.
type ListResult[T any] struct {
	Items     []T
	Total     int
	RateLimit RateLimitInfo
}
