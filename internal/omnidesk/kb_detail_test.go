package omnidesk_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

func TestGetKBCategorySingleObjectEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/kb_category/25026.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK,
			`{"kb_category":{"category_id":25026,"category_title":"Apps","active":true,`+
				`"created_at":"Wed, 12 Dec 2018 17:51:35 +0300",`+
				`"updated_at":"Mon, 12 Sep 2022 09:23:13 +0300"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	category, err := client.GetKBCategory(context.Background(), 25026)
	if err != nil {
		t.Fatalf("get kb category: %v", err)
	}
	if category.CategoryID != 25026 || category.CategoryTitle != "Apps" || !category.Active {
		t.Fatalf("unexpected kb_category payload: %+v", category)
	}
	if category.CreatedAt == "" || category.UpdatedAt == "" {
		t.Fatal("kb_category timestamps must decode")
	}
}

func TestGetKBCategoryNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if _, err := client.GetKBCategory(context.Background(), 1); !errors.Is(err, omnidesk.ErrNotFound) {
		t.Fatalf("404 must map to ErrNotFound, got %v", err)
	}
}

func TestGetKBCategoryMissingEntityKey(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if _, err := client.GetKBCategory(context.Background(), 1); !errors.Is(err, omnidesk.ErrEnvelope) {
		t.Fatalf("missing kb_category key must map to ErrEnvelope, got %v", err)
	}
}

func TestGetKBSectionSingleObjectEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/kb_section/82021.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK,
			`{"kb_section":{"section_id":82021,"category_id":25026,"section_title":"Test",`+
				`"section_description":"desc","active":false,`+
				`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	section, err := client.GetKBSection(context.Background(), 82021)
	if err != nil {
		t.Fatalf("get kb section: %v", err)
	}
	if section.SectionID != 82021 || section.CategoryID != 25026 || section.SectionTitle != "Test" {
		t.Fatalf("unexpected kb_section payload: %+v", section)
	}
	if section.SectionDescription != "desc" || section.Active {
		t.Fatal("unexpected kb_section detail fields")
	}
}

func TestGetKBSectionNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if _, err := client.GetKBSection(context.Background(), 1); !errors.Is(err, omnidesk.ErrNotFound) {
		t.Fatalf("404 must map to ErrNotFound, got %v", err)
	}
}
