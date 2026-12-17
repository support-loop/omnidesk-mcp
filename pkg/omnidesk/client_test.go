package omnidesk_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

const secretMarker = "SECRET_MARKER_NEVER_LOG"

func newTestClient(t *testing.T, baseURL string) *omnidesk.Client {
	t.Helper()

	cfg := omnidesk.Config{
		Domain:     baseURL,
		StaffEmail: "staff@example.com",
		APIKey:     secretMarker,
	}
	client, err := omnidesk.NewClient(cfg, http.DefaultClient)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	return client
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func TestListEntitiesIsKeyedByEntityName(t *testing.T) {
	t.Parallel()

	body := `{"0":{"kb_category":[{"category_id":11,"category_title":"cat"}]},` +
		`"1":{"kb_article":[{"article_id":22,"article_title":"art"}]},"total_count":2}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, body)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	cats, err := omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "list.json", "kb_category",
	)
	if err != nil {
		t.Fatalf("categories: %v", err)
	}
	if len(cats.Items) != 1 || cats.Items[0].CategoryID != 11 {
		t.Fatal("unexpected kb_category decode")
	}
	if cats.Total != 2 {
		t.Fatal("unexpected total_count")
	}

	arts, err := omnidesk.ListEntities[omnidesk.KBArticle](
		context.Background(), client, "list.json", "kb_article",
	)
	if err != nil {
		t.Fatalf("articles: %v", err)
	}
	if len(arts.Items) != 1 || arts.Items[0].ArticleID != 22 {
		t.Fatal("unexpected kb_article decode")
	}

	if _, err = omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "list.json", "kb_section",
	); !errors.Is(err, omnidesk.ErrEnvelope) {
		t.Fatal("missing entity must map to ErrEnvelope")
	}
}

func TestListEntitiesOrdersNumberedKeysNumerically(t *testing.T) {
	t.Parallel()

	var body strings.Builder
	body.WriteString(`{"total_count":12`)
	for i := range 12 {
		fmt.Fprintf(&body, `,"%d":{"kb_category":[{"category_id":%d}]}`, i, i)
	}
	body.WriteString(`}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, body.String())
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "list.json", "kb_category",
	)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(res.Items) != 12 {
		t.Fatalf("items = %d, want 12", len(res.Items))
	}
	for i, item := range res.Items {
		if item.CategoryID != omnidesk.ID(i) {
			t.Fatalf("items[%d].CategoryID = %d, want %d", i, item.CategoryID, i)
		}
	}
}

func TestBasicAuthAndRateLimitHeadersOnSuccess(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "staff@example.com" || pass != secretMarker {
			t.Error("Basic auth header missing or wrong")
		}
		w.Header().Set("Rate_limit_per_minute", "50")
		w.Header().Set("Api_calls_left", "49")
		writeJSON(w, http.StatusOK, `{"0":{"kb_category":[]},"total_count":0}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "kb_category.json", "kb_category",
	)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if res.RateLimit.LimitPerMinute != 50 || res.RateLimit.CallsLeft != 49 {
		t.Fatal("rate-limit headers not parsed on success")
	}
}

func TestErrorTaxonomy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status int
		want   error
	}{
		{http.StatusUnauthorized, omnidesk.ErrAuth},
		{http.StatusForbidden, omnidesk.ErrAuth},
		{http.StatusNotFound, omnidesk.ErrNotFound},
		{http.StatusBadRequest, omnidesk.ErrValidation},
		{http.StatusUnprocessableEntity, omnidesk.ErrValidation},
		{http.StatusInternalServerError, omnidesk.ErrUpstream},
		{http.StatusServiceUnavailable, omnidesk.ErrUpstream},
	}

	for _, tt := range tests {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, tt.status, `{"error":{"message":"rejected"}}`)
		}))
		client := newTestClient(t, srv.URL)
		_, err := omnidesk.ListEntities[omnidesk.KBCategory](
			context.Background(), client, "list.json", "kb_category",
		)
		srv.Close()

		if !errors.Is(err, tt.want) {
			t.Errorf("status %d: wrong taxonomy: %v", tt.status, err)
		}
		if strings.Contains(err.Error(), secretMarker) {
			t.Errorf("status %d: secret leaked into error", tt.status)
		}
	}
}

func TestRateLimitedCarriesHeaders(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Rate_limit_per_minute", "50")
		w.Header().Set("Api_calls_left", "0")
		w.Header().Set("Retry_after", "7")
		writeJSON(w, http.StatusTooManyRequests, `{"error":{"message":"slow down"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	_, err := omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "list.json", "kb_category",
	)
	if !errors.Is(err, omnidesk.ErrRateLimited) {
		t.Fatalf("429 must map to ErrRateLimited, got %v", err)
	}

	info, ok := omnidesk.AsRateLimit(err)
	if !ok {
		t.Fatal("rate-limit info not attached to error")
	}
	if info.LimitPerMinute != 50 || info.CallsLeft != 0 || info.RetryAfter != 7*time.Second {
		t.Fatal("rate-limit headers not parsed on error")
	}
	if strings.Contains(err.Error(), secretMarker) {
		t.Fatal("secret leaked into rate-limit error")
	}
}

func TestNetworkFailureIsUpstream(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"0":{"kb_category":[]},"total_count":0}`)
	}))
	client := newTestClient(t, srv.URL)
	srv.Close()

	_, err := omnidesk.ListEntities[omnidesk.KBCategory](
		context.Background(), client, "list.json", "kb_category",
	)
	if !errors.Is(err, omnidesk.ErrUpstream) {
		t.Fatalf("network failure must map to ErrUpstream, got %v", err)
	}
	if strings.Contains(err.Error(), secretMarker) {
		t.Fatal("secret leaked into network error")
	}
}

func TestAPIBaseURL(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"https://demo.omnidesk.ru":     "https://demo.omnidesk.ru/api/",
		"https://demo.omnidesk.ru/":    "https://demo.omnidesk.ru/api/",
		"https://demo.omnidesk.ru/api": "https://demo.omnidesk.ru/api/",
	}
	for in, want := range cases {
		if got := omnidesk.APIBaseURL(in); got != want {
			t.Errorf("APIBaseURL(%q) wrong", in)
		}
	}
}
