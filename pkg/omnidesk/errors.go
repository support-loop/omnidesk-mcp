package omnidesk

import (
	"errors"
	"fmt"
)

var (
	// ErrAuth reports a 401 or 403 response.
	ErrAuth = errors.New("auth failed")
	// ErrNotFound reports a 404 response.
	ErrNotFound = errors.New("not found")
	// ErrValidation reports a 4xx response other than auth/not-found/rate-limited.
	ErrValidation = errors.New("validation failed")
	// ErrRateLimited reports a 429 response; AsRateLimit exposes the headers.
	ErrRateLimited = errors.New("rate limited")
	// ErrUpstream reports a 5xx response or a network/infrastructure failure.
	ErrUpstream = errors.New("upstream error")
	// ErrEnvelope reports a list payload that lacks the requested entity name.
	ErrEnvelope = errors.New("envelope invalid")
)

// rateLimitError attaches quota headers to a rate-limit failure.
type rateLimitError struct {
	info RateLimitInfo
}

func (e *rateLimitError) Error() string {
	return fmt.Sprintf("rate limited: retry after %s", e.info.RetryAfter)
}

func (e *rateLimitError) Unwrap() error {
	return ErrRateLimited
}
