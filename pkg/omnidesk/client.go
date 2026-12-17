package omnidesk

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	restkit "github.com/capcom6/go-restkit"
)

const (
	rateLimitHeader  = "Rate_limit_per_minute"
	callsLeftHeader  = "Api_calls_left"
	retryAfterHeader = "Retry_after"
	totalCountKey    = "total_count"
	apiPath          = "/api"
)

// Client is a typed wrapper over the restkit client with per-request Basic auth.
type Client struct {
	rest *restkit.Client
	cfg  Config
	auth string
}

// APIBaseURL normalizes the configured domain to a trailing-slash /api base.
func APIBaseURL(domain string) string {
	base := strings.TrimRight(strings.TrimSpace(domain), "/")
	if trimmed, ok := strings.CutSuffix(base, apiPath); ok {
		base = trimmed
	}

	return strings.TrimRight(base, "/") + apiPath + "/"
}

// NewClient builds the client from the configured domain. The shared HTTP
// client supplies timeout and transport.
func NewClient(cfg Config, client *http.Client) (*Client, error) {
	baseURL := strings.TrimRight(APIBaseURL(cfg.Domain), "/") + "/"

	restClient, err := restkit.NewClient(restkit.Config{Client: client, BaseURL: baseURL})
	if err != nil {
		return nil, fmt.Errorf("create rest client: %w", err)
	}

	token := base64.StdEncoding.EncodeToString([]byte(cfg.StaffEmail + ":" + cfg.APIKey))
	return &Client{rest: restClient, cfg: cfg, auth: "Basic " + token}, nil
}

// AsRateLimit extracts the quota headers attached to a 429 error.
func AsRateLimit(err error) (RateLimitInfo, bool) {
	if target, ok := errors.AsType[*rateLimitError](err); ok {
		return target.info, true
	}

	return RateLimitInfo{}, false
}

// ListEntities decodes an entity-name-keyed list envelope for any entity type.
func ListEntities[T any](ctx context.Context, c *Client, path, entity string) (ListResult[T], error) {
	var raw json.RawMessage
	info, err := c.doGet(ctx, path, &raw)
	if err != nil {
		return ListResult[T]{}, err
	}

	items, total, err := decodeEntityList[T](raw, entity)
	if err != nil {
		return ListResult[T]{}, err
	}

	return ListResult[T]{Items: items, Total: total, RateLimit: info}, nil
}

func (c *Client) do(ctx context.Context, method, path string, payload, response any) (RateLimitInfo, error) {
	headers := http.Header{}
	headers.Set("Authorization", c.auth)

	respHeaders, err := c.rest.DoWithHeaders(ctx, method, path, headers, payload, response)
	info := parseRateLimit(respHeaders)
	if err == nil {
		return info, nil
	}

	if apiErr, ok := errors.AsType[*restkit.APIError](err); ok && len(respHeaders) == 0 {
		info = parseRateLimit(apiErr.Headers)
	}

	return info, classify(err, info)
}

// doGet issues a GET through do. Read paths share it so the verb-taking do
// keeps its method parameter available for future non-GET requests.
func (c *Client) doGet(ctx context.Context, path string, response any) (RateLimitInfo, error) {
	return c.do(ctx, http.MethodGet, path, nil, response)
}

func classify(err error, info RateLimitInfo) error {
	if apiErr, ok := errors.AsType[*restkit.APIError](err); ok {
		return classifyStatus(apiErr.StatusCode, info)
	}

	return fmt.Errorf("%w: %w", ErrUpstream, err)
}

func classifyStatus(status int, info RateLimitInfo) error {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: status %d", ErrAuth, status)
	case status == http.StatusNotFound:
		return fmt.Errorf("%w: status %d", ErrNotFound, status)
	case status == http.StatusTooManyRequests:
		return &rateLimitError{info: info}
	case status >= http.StatusBadRequest && status < http.StatusInternalServerError:
		return fmt.Errorf("%w: status %d", ErrValidation, status)
	default:
		return fmt.Errorf("%w: status %d", ErrUpstream, status)
	}
}

func parseRateLimit(headers http.Header) RateLimitInfo {
	return RateLimitInfo{
		LimitPerMinute: parseIntHeader(headers.Get(rateLimitHeader)),
		CallsLeft:      parseIntHeader(headers.Get(callsLeftHeader)),
		RetryAfter:     parseRetryAfter(headers.Get(retryAfterHeader)),
	}
}

func parseIntHeader(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return parsed
}

func parseRetryAfter(value string) time.Duration {
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if parsed, err := time.ParseDuration(value); err == nil {
		return parsed
	}

	return 0
}

func decodeEntityList[T any](data []byte, entity string) ([]T, int, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrEnvelope, err)
	}

	total := parseIntRaw(root[totalCountKey])
	keys := make([]string, 0, len(root))
	for key := range root {
		if key != totalCountKey {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keyLess(keys[i], keys[j]) })

	// OmniDesk answers with a bare {} (or only total_count) when a filtered
	// list matches nothing; that is an empty page, not an envelope error.
	if len(keys) == 0 {
		return []T{}, total, nil
	}

	items := make([]T, 0)
	found := false
	for _, key := range keys {
		var page map[string]json.RawMessage
		if err := json.Unmarshal(root[key], &page); err != nil {
			return nil, 0, fmt.Errorf("%w: %w", ErrEnvelope, err)
		}

		raw, ok := page[entity]
		if !ok {
			continue
		}
		found = true

		part, err := decodeEntityPage[T](raw, entity)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, part...)
	}

	if !found {
		return nil, 0, fmt.Errorf("%w: entity %q missing", ErrEnvelope, entity)
	}

	return items, total, nil
}

func decodeEntityPage[T any](raw json.RawMessage, entity string) ([]T, error) {
	var list []T
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}

	// Some list endpoints key each numbered entry by a single object instead
	// of an array (cases and messages); accept both shapes.
	var single T
	if err := json.Unmarshal(raw, &single); err != nil {
		return nil, fmt.Errorf("%w: entity %q: %w", ErrEnvelope, entity, err)
	}

	return []T{single}, nil
}

// keyLess orders list-envelope keys: numeric row indices compare by value so
// "10" follows "9" rather than lexicographically; non-numeric keys stay in
// lexicographic order and sort after numeric ones.
func keyLess(a, b string) bool {
	numA, errA := strconv.Atoi(a)
	numB, errB := strconv.Atoi(b)
	switch {
	case errA != nil && errB != nil:
		return a < b
	case errA != nil:
		return false
	case errB != nil:
		return true
	default:
		return numA < numB
	}
}

func decodeSingleEntity[T any](data []byte, entity string) (T, error) {
	var zero T

	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return zero, fmt.Errorf("%w: %w", ErrEnvelope, err)
	}

	raw, ok := root[entity]
	if !ok {
		return zero, fmt.Errorf("%w: entity %q missing", ErrEnvelope, entity)
	}

	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return zero, fmt.Errorf("%w: %w", ErrEnvelope, err)
	}

	return result, nil
}

func parseIntRaw(raw json.RawMessage) int {
	var parsed int
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0
	}

	return parsed
}
