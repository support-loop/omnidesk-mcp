package toolerr_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
)

var (
	errAuth        = errors.New("auth failed")
	errNotFound    = errors.New("not found")
	errValidation  = errors.New("validation failed")
	errRateLimited = errors.New("rate limited")
	errEnvelope    = errors.New("envelope invalid")
	errUpstream    = errors.New("upstream error")
)

func testTaxonomy() toolerr.Taxonomy {
	return toolerr.Taxonomy{
		Auth:        errAuth,
		NotFound:    errNotFound,
		Validation:  errValidation,
		RateLimited: errRateLimited,
		Envelope:    errEnvelope,
		Upstream:    errUpstream,
		RateLimit: func(err error) (time.Duration, int, bool) {
			if !errors.Is(err, errRateLimited) {
				return 0, 0, false
			}

			return 7 * time.Second, 3, true
		},
	}
}

func TestDescribeMapsTaxonomy(t *testing.T) {
	t.Parallel()

	tax := testTaxonomy()
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"auth", fmt.Errorf("%w: status 401", errAuth), "authentication failed"},
		{"not found", fmt.Errorf("%w: status 404", errNotFound), "omnidesk: not found"},
		{"validation", fmt.Errorf("%w: status 400", errValidation), "omnidesk rejected the request"},
		{"envelope", fmt.Errorf("%w: missing key", errEnvelope), "envelope invalid"},
		{"upstream", fmt.Errorf("%w: status 500", errUpstream), "upstream error"},
		{"unknown", errors.New("boom"), "boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := toolerr.Describe(tt.err, tax)
			if !strings.Contains(got, tt.want) {
				t.Fatalf("Describe = %q, want substring %q", got, tt.want)
			}
		})
	}
}

func TestDescribeRateLimitedIncludesRetryAndCallsLeft(t *testing.T) {
	t.Parallel()

	err := fmt.Errorf("%w: status 429", errRateLimited)
	got := toolerr.Describe(err, testTaxonomy())
	for _, want := range []string{"rate limit", "retry after", "calls left"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Describe = %q, want substring %q", got, want)
		}
	}
}
