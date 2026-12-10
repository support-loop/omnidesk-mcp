package kb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/kb"
)

type hierarchyWire struct {
	Article struct {
		ArticleID int64  `json:"article_id"`
		Title     string `json:"article_title"`
	} `json:"article"`
	Sections []struct {
		SectionID int64 `json:"section_id"`
	} `json:"sections"`
	Categories []struct {
		CategoryID int64 `json:"category_id"`
	} `json:"categories"`
}

func TestGetKBArticleHierarchyValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "missing article_id", args: map[string]any{}, msg: "article_id"},
		{name: "zero article_id", args: map[string]any{"article_id": 0}, msg: "article_id"},
		{name: "negative article_id", args: map[string]any{"article_id": -3}, msg: "article_id"},
		{name: "non-integer article_id", args: map[string]any{"article_id": "abc"}, msg: ""},
		{name: "fractional article_id", args: map[string]any{"article_id": 1.5}, msg: ""},
		{name: "invalid detail", args: map[string]any{"article_id": 1, "detail": "full"}, msg: "detail must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "get_kb_article_hierarchy", tt.args)
			assertRejectedNoHTTP(t, calls, result, tt.msg)
		})
	}
}

func TestGetKBArticleHierarchyHappyPathRequestCount(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/kb_article/389935.json":
			writeJSON(w,
				`{"kb_article":{"article_id":389935,"section_id":101,"section_id_arr":["101",102],`+
					`"article_title":"Test","article_content":"<p>Test</p>","article_tags":"tag",`+
					`"access_type":"public","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}}`)
		case "/api/kb_section/101.json":
			writeJSON(w,
				`{"kb_section":{"section_id":101,"category_id":201,"section_title":"A",`+
					`"section_description":"d","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
		case "/api/kb_section/102.json":
			writeJSON(w,
				`{"kb_section":{"section_id":102,"category_id":201,"section_title":"B",`+
					`"section_description":"d","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
		case "/api/kb_category/201.json":
			writeJSON(w,
				`{"kb_category":{"category_id":201,"category_title":"Apps","active":true,`+
					`"created_at":"Wed, 12 Dec 2018 17:51:35 +0300",`+
					`"updated_at":"Mon, 12 Sep 2022 09:23:13 +0300"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	result := callTool(t, kb.New(client), "get_kb_article_hierarchy",
		map[string]any{"article_id": 389935})
	out := decodeOutput[hierarchyWire](t, result)

	// Structural only: input id echoed, non-empty sections, >=1 category.
	if out.Article.ArticleID != 389935 {
		t.Fatalf("article_id = %d, want input 389935", out.Article.ArticleID)
	}
	if len(out.Sections) == 0 {
		t.Fatal("sections must be non-empty")
	}
	if len(out.Categories) < 1 {
		t.Fatal("categories must have at least one entry")
	}
	// 1 article + 2 distinct sections + 1 category (deduped).
	if got := calls.Load(); got != 4 {
		t.Fatalf("HTTP calls = %d, want 4 (1+N+M with dedup)", got)
	}
}

func TestGetKBArticleHierarchyDetailedIncludesContent(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/kb_article/389935.json":
			writeJSON(w,
				`{"kb_article":{"article_id":389935,"section_id":101,"section_id_arr":["101"],`+
					`"article_title":"Test","article_content":"<p>FULL</p>","article_tags":"tag",`+
					`"access_type":"public","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_section/101.json":
			writeJSON(w,
				`{"kb_section":{"section_id":101,"category_id":201,"section_title":"A",`+
					`"section_description":"d","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_category/201.json":
			writeJSON(w,
				`{"kb_category":{"category_id":201,"category_title":"Apps","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	result := callTool(t, kb.New(client), "get_kb_article_hierarchy",
		map[string]any{"article_id": 389935, "detail": "detailed"})
	if result.IsError {
		t.Fatalf("unexpected error: %s", toolErrorText(t, result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), "article_content") || !strings.Contains(string(raw), "FULL") {
		t.Fatalf("detailed hierarchy must include article_content: %s", raw)
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("HTTP calls = %d, want 3", got)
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
		"get_kb_article":           true,
		"get_kb_article_hierarchy": true,
		"list_kb_articles":         true,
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

func TestGetKBArticleHierarchyUnknownArticleNotFound(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	result := callTool(t, kb.New(client), "get_kb_article_hierarchy",
		map[string]any{"article_id": 999999})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "not found") {
		t.Fatalf("error text = %q, want not_found mapping", text)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}

func TestGetKBArticleHierarchySectionMissingNamesEntity(t *testing.T) {
	t.Parallel()

	client, _, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/kb_article/1.json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"kb_article":{"article_id":1,"section_id":777,"section_id_arr":[777],` +
					`"article_title":"T","article_content":"c","article_tags":"",` +
					`"access_type":"public","active":true,"created_at":"a","updated_at":"a"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	result := callTool(t, kb.New(client), "get_kb_article_hierarchy",
		map[string]any{"article_id": 1})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "kb_section") || !strings.Contains(text, "777") {
		t.Fatalf("error text = %q, want kb_section 777", text)
	}
}

func TestGetKBArticleHierarchyCategoryMissingNamesEntity(t *testing.T) {
	t.Parallel()

	client, _, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/kb_article/1.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"kb_article":{"article_id":1,"section_id":11,"section_id_arr":[11],` +
					`"article_title":"T","article_content":"c","article_tags":"",` +
					`"access_type":"public","active":true,"created_at":"a","updated_at":"a"}}`))
		case "/api/kb_section/11.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"kb_section":{"section_id":11,"category_id":555,"section_title":"A",` +
					`"section_description":"","active":true,"created_at":"a","updated_at":"a"}}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	})

	result := callTool(t, kb.New(client), "get_kb_article_hierarchy",
		map[string]any{"article_id": 1})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "kb_category") || !strings.Contains(text, "555") {
		t.Fatalf("error text = %q, want kb_category 555", text)
	}
}

// TestGetKBArticleStaysSingleGet guards the O11 split: hierarchy fan-out must
// not leak into get_kb_article.
func TestGetKBArticleStaysSingleGet(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article/389935.json" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		writeJSON(w,
			`{"kb_article":{"article_id":389935,"section_id":101,"section_id_arr":["101"],`+
				`"article_title":"Test","article_content":"<p>Test</p>","article_tags":"",`+
				`"access_type":"public","active":true,`+
				`"created_at":"a","updated_at":"a"}}`)
	})

	result := callTool(t, kb.New(client), "get_kb_article", map[string]any{"article_id": 389935})
	if result.IsError {
		t.Fatalf("unexpected error: %s", toolErrorText(t, result))
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("get_kb_article HTTP calls = %d, want exactly 1", got)
	}
}
