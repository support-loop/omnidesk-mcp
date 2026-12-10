// Package omnideskerr wires the OmniDesk error taxonomy into toolerr
// without toolerr importing the domain client.
package omnideskerr

import (
	"time"

	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

// Taxonomy returns the OmniDesk sentinel mapping for toolerr.Describe.
func Taxonomy() toolerr.Taxonomy {
	return toolerr.Taxonomy{
		Auth:        omnidesk.ErrAuth,
		NotFound:    omnidesk.ErrNotFound,
		Validation:  omnidesk.ErrValidation,
		RateLimited: omnidesk.ErrRateLimited,
		Envelope:    omnidesk.ErrEnvelope,
		Upstream:    omnidesk.ErrUpstream,
		RateLimit: func(err error) (time.Duration, int, bool) {
			info, ok := omnidesk.AsRateLimit(err)
			if !ok {
				return 0, 0, false
			}

			return info.RetryAfter, info.CallsLeft, true
		},
	}
}
