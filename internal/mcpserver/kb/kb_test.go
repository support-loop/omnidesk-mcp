package kb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/kb"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type listCategoriesWire struct {
	Items []struct {
		CategoryID    int64  `json:"category_id"`
		CategoryTitle string `json:"category_title"`
		Active        bool   `json:"active"`
	} `json:"items"`
	TotalCount int `json:"total_count"`
}

type listSectionsWire struct {
	Items []struct {
		SectionID    int64  `json:"section_id"`
		CategoryID   int64  `json:"category_id"`
		SectionTitle string `json:"section_title"`
	} `json:"items"`
	TotalCount int `json:"total_count"`
}

type listArticlesWire struct {
	Items []struct {
		ArticleID    int64   `json:"article_id"`
		ArticleTitle string  `json:"article_title"`
		SectionIDArr []int64 `json:"section_id_arr"`
	} `json:"items"`
	TotalCount int `json:"total_count"`
}

type getArticleWire struct {
	Article struct {
		ArticleID      int64  `json:"article_id"`
		ArticleTitle   string `json:"article_title"`
		ArticleContent string `json:"article_content"`
	} `json:"article"`
}

type getArticleConciseWire struct {
	Article struct {
		ArticleID    int64  `json:"article_id"`
		ArticleTitle string `json:"article_title"`
	} `json:"article"`
}

func newBackend(t *testing.T, handler http.HandlerFunc) (*omnidesk.Client, *atomic.Int32, *atomic.Value) {
	t.Helper()

	var calls atomic.Int32
	var lastRequest atomic.Value
	lastRequest.Store("")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		lastRequest.Store(r.URL.Path + "?" + r.URL.RawQuery)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	client, err := omnidesk.NewClient(omnidesk.Config{
		Domain:     srv.URL,
		StaffEmail: "staff@example.com",
		APIKey:     "test-key",
	}, http.DefaultClient)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	return client, &calls, &lastRequest
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func rejectHandler(t *testing.T) http.HandlerFunc {
	t.Helper()

	return func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected OmniDesk HTTP call")
	}
}

func callTool(t *testing.T, toolTool tool.Tool, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()

	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{
		Name: "kb-test-server", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	client := mcp.NewClient(&mcp.Implementation{
		Name: "kb-test-client", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	toolTool.Register(server)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	result, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Meta: nil, Name: name, Arguments: args, InputResponses: nil, RequestState: "",
	})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}

	return result
}

func toolErrorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	if !result.IsError {
		t.Fatal("want isError result")
	}
	if len(result.Content) == 0 {
		t.Fatal("error result has no content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] = %T, want *mcp.TextContent", result.Content[0])
	}

	return text.Text
}

func decodeOutput[T any](t *testing.T, result *mcp.CallToolResult) T {
	t.Helper()

	if result.IsError {
		t.Fatalf("unexpected isError result: %s", toolErrorText(t, result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out T
	if unmarshalErr := json.Unmarshal(raw, &out); unmarshalErr != nil {
		t.Fatalf("unmarshal structured content: %v (%s)", unmarshalErr, raw)
	}

	return out
}

func assertNoCalls(t *testing.T, calls *atomic.Int32, result *mcp.CallToolResult, wantMsg string) {
	t.Helper()

	text := toolErrorText(t, result)
	if !strings.Contains(text, wantMsg) {
		t.Fatalf("error text = %q, want substring %q", text, wantMsg)
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("HTTP calls = %d, want 0", got)
	}
}

func TestRegisterReadTools(t *testing.T) {
	t.Parallel()

	client, _, _ := newBackend(t, rejectHandler(t))
	server := mcp.NewServer(&mcp.Implementation{
		Name: "kb-list-server", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	kb.New(client).Register(server)

	ctx := context.Background()
	clientAPI := mcp.NewClient(&mcp.Implementation{
		Name: "kb-list-client", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()
	clientSession, err := clientAPI.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	want := map[string]bool{
		"list_kb_categories": true,
		"list_kb_sections":   true,
		"list_kb_articles":   true,
		"get_kb_article":     true,
		"get_kb_category":    true,
		"get_kb_section":     true,
	}
	if len(listed.Tools) != len(want) {
		t.Fatalf("tools/list returned %d tools, want %d", len(listed.Tools), len(want))
	}
	for _, item := range listed.Tools {
		if !want[item.Name] {
			t.Fatalf("unexpected tool %q", item.Name)
		}
		if item.Annotations == nil || !item.Annotations.ReadOnlyHint {
			t.Fatalf("tool %q must carry read-only annotations", item.Name)
		}
	}
}

// TestDetailToolsOmitOutputSchema records the SDK behavior: Out=any means
// AddTool leaves OutputSchema nil (omitted, not derived).
func TestDetailToolsOmitOutputSchema(t *testing.T) {
	t.Parallel()

	client, _, _ := newBackend(t, rejectHandler(t))
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{
		Name: "kb-schema-server", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	kb.New(client).Register(server)
	clientAPI := mcp.NewClient(&mcp.Implementation{
		Name: "kb-schema-client", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()
	clientSession, err := clientAPI.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	detailTools := map[string]bool{
		"get_kb_article":   true,
		"list_kb_articles": true,
	}
	seen := 0
	for _, item := range listed.Tools {
		if !detailTools[item.Name] {
			continue
		}
		seen++
		if item.OutputSchema != nil {
			t.Fatalf("tool %q OutputSchema = %v, want omitted (Out=any)", item.Name, item.OutputSchema)
		}
	}
	if seen != len(detailTools) {
		t.Fatalf("seen %d detail tools, want %d", seen, len(detailTools))
	}
}

func TestListKBCategoriesValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "limit zero", args: map[string]any{"limit": 0}, msg: "limit must be between 1 and 100"},
		{name: "limit above range", args: map[string]any{"limit": 101}, msg: "limit must be between 1 and 100"},
		{name: "page below one", args: map[string]any{"page": 0}, msg: "page must be >= 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "list_kb_categories", tt.args)
			assertNoCalls(t, calls, result, tt.msg)
		})
	}
}

func TestListKBCategoriesHappyPath(t *testing.T) {
	t.Parallel()

	client, calls, lastRequest := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_category.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.RawQuery; got != "limit=5&page=2" {
			t.Errorf("query = %q, want limit=5&page=2", got)
		}
		writeJSON(w,
			`{"0":{"kb_category":[{"category_id":25026,"category_title":"Apps","active":true,`+
				`"created_at":"Wed, 12 Dec 2018 17:51:35 +0300","updated_at":"Mon, 12 Sep 2022 09:23:13 +0300"}]},`+
				`"total_count":2}`)
	})

	result := callTool(t, kb.New(client), "list_kb_categories", map[string]any{"limit": 5, "page": 2})
	out := decodeOutput[listCategoriesWire](t, result)
	if len(out.Items) != 1 || out.Items[0].CategoryID != 25026 || out.Items[0].CategoryTitle != "Apps" {
		t.Fatalf("unexpected items: %+v", out)
	}
	if out.TotalCount != 2 {
		t.Fatalf("total_count = %d", out.TotalCount)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if got := lastRequest.Load().(string); !strings.HasPrefix(got, "/api/kb_category.json?") {
		t.Fatalf("last request = %q", got)
	}
}

func TestListKBSectionsValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "missing category_id", args: map[string]any{}, msg: "category_id"},
		{name: "zero category_id", args: map[string]any{"category_id": 0}, msg: "category_id"},
		{
			name: "limit zero",
			args: map[string]any{"category_id": 25026, "limit": 0},
			msg:  "limit must be between 1 and 100",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "list_kb_sections", tt.args)
			assertNoCalls(t, calls, result, tt.msg)
		})
	}
}

func TestListKBSectionsHappyPath(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_section.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.RawQuery; got != "category_id=25026&limit=10" {
			t.Errorf("query = %q", got)
		}
		writeJSON(w,
			`{"0":{"kb_section":[{"section_id":82021,"category_id":25026,"section_title":"Test",`+
				`"section_description":"desc","active":false,`+
				`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300","updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}]},`+
				`"total_count":1}`)
	})

	result := callTool(t, kb.New(client), "list_kb_sections",
		map[string]any{"category_id": 25026, "limit": 10})
	out := decodeOutput[listSectionsWire](t, result)
	if len(out.Items) != 1 || out.Items[0].SectionID != 82021 || out.Items[0].CategoryID != 25026 {
		t.Fatalf("unexpected items: %+v", out)
	}
	if out.TotalCount != 1 {
		t.Fatalf("total_count = %d", out.TotalCount)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}

func TestListKBArticlesValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "short search", args: map[string]any{"search": "ab"}, msg: "search must be at least 3 characters"},
		{name: "short search runes", args: map[string]any{"search": "аб"}, msg: "search must be at least 3 characters"},
		{name: "invalid sort", args: map[string]any{"sort": "bogus"}, msg: "sort must be"},
		{name: "limit zero", args: map[string]any{"limit": 0}, msg: "limit must be between 1 and 100"},
		{name: "limit above range", args: map[string]any{"limit": 1000}, msg: "limit must be between 1 and 100"},
		{name: "page below one", args: map[string]any{"page": -1}, msg: "page must be >= 1"},
		{name: "invalid detail", args: map[string]any{"detail": "full"}, msg: "detail must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "list_kb_articles", tt.args)
			assertNoCalls(t, calls, result, tt.msg)
		})
	}
}

func TestListKBArticlesHappyPathWithoutContent(t *testing.T) {
	t.Parallel()

	client, calls, lastRequest := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		query := r.URL.Query()
		if got := query.Get("search"); got != "тест" {
			t.Errorf("search = %q", got)
		}
		if got := query.Get("section_id"); got != "82021" {
			t.Errorf("section_id = %q", got)
		}
		if got := query.Get("sort"); got != "created_at_desc" {
			t.Errorf("sort = %q", got)
		}
		if got := query.Get("limit"); got != "20" {
			t.Errorf("limit = %q", got)
		}
		if got := query.Get("page"); got != "3" {
			t.Errorf("page = %q", got)
		}
		writeJSON(w,
			`{"0":{"kb_article":[{"article_id":389935,"section_id":82021,"section_id_arr":["82021"],`+
				`"article_title":"Test","article_content":"<p>SECRET-FULL-BODY</p>","article_tags":"tag",`+
				`"access_type":"public","active":true,`+
				`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}]},"total_count":289}`)
	})

	result := callTool(t, kb.New(client), "list_kb_articles", map[string]any{
		"search": "тест", "section_id": 82021, "sort": "created_at_desc", "limit": 20, "page": 3,
	})
	if result.IsError {
		t.Fatalf("unexpected error: %s", toolErrorText(t, result))
	}

	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "article_content") || strings.Contains(string(raw), "SECRET-FULL-BODY") {
		t.Fatalf("list_kb_articles must omit article_content: %s", raw)
	}

	out := decodeOutput[listArticlesWire](t, result)
	if len(out.Items) != 1 || out.Items[0].ArticleID != 389935 {
		t.Fatalf("unexpected items: %+v", out)
	}
	if len(out.Items[0].SectionIDArr) != 1 || out.Items[0].SectionIDArr[0] != 82021 {
		t.Fatalf("unexpected section_id_arr: %+v", out)
	}
	if out.TotalCount != 289 {
		t.Fatalf("total_count = %d", out.TotalCount)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if got := lastRequest.Load().(string); !strings.HasPrefix(got, "/api/kb_article.json?") {
		t.Fatalf("last request = %q", got)
	}
}

func TestListKBArticlesDetailedIncludesContent(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		writeJSON(w,
			`{"0":{"kb_article":[{"article_id":389935,"section_id":82021,"section_id_arr":["82021"],`+
				`"article_title":"Test","article_content":"<p>FULL</p>","article_tags":"tag",`+
				`"access_type":"public","active":true,`+
				`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}]},"total_count":1}`)
	})

	result := callTool(t, kb.New(client), "list_kb_articles",
		map[string]any{"detail": "detailed"})
	if result.IsError {
		t.Fatalf("unexpected error: %s", toolErrorText(t, result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), "article_content") || !strings.Contains(string(raw), "FULL") {
		t.Fatalf("detailed list must include article_content: %s", raw)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}

func TestGetKBArticleValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "missing article_id", args: map[string]any{}, msg: "article_id"},
		{name: "zero article_id", args: map[string]any{"article_id": 0}, msg: "article_id"},
		{name: "invalid detail", args: map[string]any{"article_id": 1, "detail": "full"}, msg: "detail must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "get_kb_article", tt.args)
			assertNoCalls(t, calls, result, tt.msg)
		})
	}
}

func TestGetKBArticleDefaultConciseOmitsContent(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article/389935.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		writeJSON(w,
			`{"kb_article":{"article_id":389935,"section_id":82021,"section_id_arr":["82021"],`+
				`"article_title":"Test","article_content":"<p>SECRET-FULL-BODY</p>","article_tags":"tag",`+
				`"access_type":"public","active":true,`+
				`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}}`)
	})

	result := callTool(t, kb.New(client), "get_kb_article", map[string]any{"article_id": 389935})
	if result.IsError {
		t.Fatalf("unexpected error: %s", toolErrorText(t, result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "article_content") || strings.Contains(string(raw), "SECRET-FULL-BODY") {
		t.Fatalf("default concise must omit article_content: %s", raw)
	}
	out := decodeOutput[getArticleConciseWire](t, result)
	if out.Article.ArticleID != 389935 || out.Article.ArticleTitle != "Test" {
		t.Fatalf("unexpected article: %+v", out)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}

func TestGetKBArticleDetailedIncludesContent(t *testing.T) {
	t.Parallel()

	client, calls, lastRequest := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article/389935.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w,
			`{"kb_article":{"article_id":389935,"section_id":82021,"section_id_arr":["82021"],`+
				`"article_title":"Test","article_content":"<p>Test</p>","article_tags":"tag",`+
				`"access_type":"public","active":true,`+
				`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}}`)
	})

	result := callTool(t, kb.New(client), "get_kb_article",
		map[string]any{"article_id": 389935, "detail": "detailed"})
	out := decodeOutput[getArticleWire](t, result)
	if out.Article.ArticleID != 389935 || out.Article.ArticleContent != "<p>Test</p>" {
		t.Fatalf("unexpected article: %+v", out)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if got := lastRequest.Load().(string); got != "/api/kb_article/389935.json?" {
		t.Fatalf("last request = %q", got)
	}
}

func TestUpstreamErrorBecomesIsErrorResult(t *testing.T) {
	t.Parallel()

	client, _, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	})

	result := callTool(t, kb.New(client), "list_kb_categories", map[string]any{})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "auth failed") && !strings.Contains(text, "authentication") {
		t.Fatalf("error text = %q", text)
	}
}
