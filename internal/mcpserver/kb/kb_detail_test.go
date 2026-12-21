package kb_test

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/kb"
)

type getCategoryWire struct {
	Category struct {
		CategoryID    int64  `json:"category_id"`
		CategoryTitle string `json:"category_title"`
		Active        bool   `json:"active"`
		CreatedAt     string `json:"created_at"`
		UpdatedAt     string `json:"updated_at"`
	} `json:"category"`
}

type getSectionWire struct {
	Section struct {
		SectionID    int64  `json:"section_id"`
		CategoryID   int64  `json:"category_id"`
		SectionTitle string `json:"section_title"`
		Active       bool   `json:"active"`
	} `json:"section"`
}

// assertRejectedNoHTTP requires an isError result and zero backend requests.
// wantMsg "" skips the message match (schema-level rejections carry SDK text).
func assertRejectedNoHTTP(t *testing.T, calls *atomic.Int32, result *mcp.CallToolResult, wantMsg string) {
	t.Helper()

	text := toolErrorText(t, result)
	if wantMsg != "" && !strings.Contains(text, wantMsg) {
		t.Fatalf("error text = %q, want substring %q", text, wantMsg)
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("HTTP calls = %d, want 0", got)
	}
}

func TestGetKBCategoryValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "missing category_id", args: map[string]any{}, msg: "category_id"},
		{name: "zero category_id", args: map[string]any{"category_id": 0}, msg: "category_id"},
		{name: "negative category_id", args: map[string]any{"category_id": -5}, msg: "category_id"},
		{name: "non-integer category_id", args: map[string]any{"category_id": "abc"}, msg: ""},
		{name: "fractional category_id", args: map[string]any{"category_id": 1.5}, msg: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "get_kb_category", tt.args)
			assertRejectedNoHTTP(t, calls, result, tt.msg)
		})
	}
}

func TestGetKBCategoryHappyPath(t *testing.T) {
	t.Parallel()

	client, calls, lastRequest := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_category/25026.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w,
			`{"kb_category":{"category_id":25026,"category_title":"Apps","active":true,`+
				`"created_at":"Wed, 12 Dec 2018 17:51:35 +0300",`+
				`"updated_at":"Mon, 12 Sep 2022 09:23:13 +0300"}}`)
	})

	result := callTool(t, kb.New(client), "get_kb_category", map[string]any{"category_id": 25026})
	out := decodeOutput[getCategoryWire](t, result)
	if out.Category.CategoryID != 25026 || out.Category.CategoryTitle != "Apps" || !out.Category.Active {
		t.Fatalf("unexpected category: %+v", out)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if got := lastRequest.Load().(string); got != "/api/kb_category/25026.json?" {
		t.Fatalf("last request = %q", got)
	}
}

func TestGetKBCategoryNotFound(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	result := callTool(t, kb.New(client), "get_kb_category", map[string]any{"category_id": 999999})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "not found") {
		t.Fatalf("error text = %q, want not_found mapping", text)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}

func TestGetKBSectionValidationBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{name: "missing section_id", args: map[string]any{}, msg: "section_id"},
		{name: "zero section_id", args: map[string]any{"section_id": 0}, msg: "section_id"},
		{name: "negative section_id", args: map[string]any{"section_id": -1}, msg: "section_id"},
		{name: "non-integer section_id", args: map[string]any{"section_id": "abc"}, msg: ""},
		{name: "fractional section_id", args: map[string]any{"section_id": 2.25}, msg: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls, _ := newBackend(t, rejectHandler(t))
			result := callTool(t, kb.New(client), "get_kb_section", tt.args)
			assertRejectedNoHTTP(t, calls, result, tt.msg)
		})
	}
}

func TestGetKBSectionHappyPathCarriesCategoryID(t *testing.T) {
	t.Parallel()

	client, calls, lastRequest := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_section/82021.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w,
			`{"kb_section":{"section_id":82021,"category_id":25026,"section_title":"Test",`+
				`"section_description":"desc","active":false,`+
				`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
	})

	result := callTool(t, kb.New(client), "get_kb_section", map[string]any{"section_id": 82021})
	out := decodeOutput[getSectionWire](t, result)
	if out.Section.SectionID != 82021 || out.Section.CategoryID != 25026 || out.Section.SectionTitle != "Test" {
		t.Fatalf("unexpected section: %+v", out)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if got := lastRequest.Load().(string); got != "/api/kb_section/82021.json?" {
		t.Fatalf("last request = %q", got)
	}
}

func TestGetKBSectionNotFound(t *testing.T) {
	t.Parallel()

	client, calls, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	result := callTool(t, kb.New(client), "get_kb_section", map[string]any{"section_id": 999999})
	text := toolErrorText(t, result)
	if !strings.Contains(text, "not found") {
		t.Fatalf("error text = %q, want not_found mapping", text)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
}
