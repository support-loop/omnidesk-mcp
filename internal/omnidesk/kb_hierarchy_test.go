package omnidesk_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

func TestResolveArticleHierarchyChainCountAndDedup(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()

		switch r.URL.Path {
		case "/api/kb_article/389935.json":
			writeJSON(w, http.StatusOK,
				`{"kb_article":{"article_id":389935,"section_id":101,"section_id_arr":["101",102],`+
					`"article_title":"Test","article_content":"<p>Test</p>","article_tags":"tag",`+
					`"access_type":"public","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}}`)
		case "/api/kb_section/101.json":
			writeJSON(w, http.StatusOK,
				`{"kb_section":{"section_id":101,"category_id":201,"section_title":"A",`+
					`"section_description":"d","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
		case "/api/kb_section/102.json":
			writeJSON(w, http.StatusOK,
				`{"kb_section":{"section_id":102,"category_id":201,"section_title":"B",`+
					`"section_description":"d","active":true,`+
					`"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
					`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}}`)
		case "/api/kb_category/201.json":
			writeJSON(w, http.StatusOK,
				`{"kb_category":{"category_id":201,"category_title":"Apps","active":true,`+
					`"created_at":"Wed, 12 Dec 2018 17:51:35 +0300",`+
					`"updated_at":"Mon, 12 Sep 2022 09:23:13 +0300"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	hierarchy, err := client.ResolveArticleHierarchy(context.Background(), 389935)
	if err != nil {
		t.Fatalf("resolve hierarchy: %v", err)
	}

	// 1 article + 2 distinct sections (101 deduped across section_id/arr) + 1 category.
	if len(hierarchy.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(hierarchy.Sections))
	}
	if hierarchy.Sections[0].SectionID != 101 || hierarchy.Sections[1].SectionID != 102 {
		t.Fatalf("section ids = %d,%d", hierarchy.Sections[0].SectionID, hierarchy.Sections[1].SectionID)
	}
	if len(hierarchy.Categories) != 1 || hierarchy.Categories[0].CategoryID != 201 {
		t.Fatalf("categories = %+v", hierarchy.Categories)
	}
	if hierarchy.Article.ArticleID != 389935 {
		t.Fatalf("article id = %d", hierarchy.Article.ArticleID)
	}

	mu.Lock()
	defer mu.Unlock()
	want := []string{
		"/api/kb_article/389935.json",
		"/api/kb_section/101.json",
		"/api/kb_section/102.json",
		"/api/kb_category/201.json",
	}
	if len(paths) != len(want) {
		t.Fatalf("paths = %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("paths[%d] = %s, want %s", i, paths[i], want[i])
		}
	}
}

func TestResolveArticleHierarchyDistinctCategories(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()

		switch r.URL.Path {
		case "/api/kb_article/1.json":
			writeJSON(w, http.StatusOK,
				`{"kb_article":{"article_id":1,"section_id":11,"section_id_arr":[11,12],`+
					`"article_title":"T","article_content":"c","article_tags":"",`+
					`"access_type":"public","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_section/11.json":
			writeJSON(w, http.StatusOK,
				`{"kb_section":{"section_id":11,"category_id":21,"section_title":"A",`+
					`"section_description":"","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_section/12.json":
			writeJSON(w, http.StatusOK,
				`{"kb_section":{"section_id":12,"category_id":22,"section_title":"B",`+
					`"section_description":"","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_category/21.json":
			writeJSON(w, http.StatusOK,
				`{"kb_category":{"category_id":21,"category_title":"X","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_category/22.json":
			writeJSON(w, http.StatusOK,
				`{"kb_category":{"category_id":22,"category_title":"Y","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	hierarchy, err := client.ResolveArticleHierarchy(context.Background(), 1)
	if err != nil {
		t.Fatalf("resolve hierarchy: %v", err)
	}
	if len(hierarchy.Sections) != 2 || len(hierarchy.Categories) != 2 {
		t.Fatalf("sections=%d categories=%d", len(hierarchy.Sections), len(hierarchy.Categories))
	}

	mu.Lock()
	defer mu.Unlock()
	// 1 + 2 + 2
	if len(paths) != 5 {
		t.Fatalf("request count = %d, want 5: %v", len(paths), paths)
	}
}

func TestResolveArticleHierarchyArticleNotFound(t *testing.T) {
	t.Parallel()

	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	_, err := client.ResolveArticleHierarchy(context.Background(), 999999)
	if !errors.Is(err, omnidesk.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if errors.Is(err, omnidesk.ErrHierarchyStage) {
		t.Fatal("article failure must not be a hierarchy stage failure")
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestResolveArticleHierarchySectionMissingNamesEntity(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/kb_article/1.json":
			writeJSON(w, http.StatusOK,
				`{"kb_article":{"article_id":1,"section_id":777,"section_id_arr":[777],`+
					`"article_title":"T","article_content":"c","article_tags":"",`+
					`"access_type":"public","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		default:
			writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	_, err := client.ResolveArticleHierarchy(context.Background(), 1)
	if !errors.Is(err, omnidesk.ErrHierarchyStage) {
		t.Fatalf("err = %v, want ErrHierarchyStage", err)
	}
	if !errors.Is(err, omnidesk.ErrNotFound) {
		t.Fatalf("err = %v, want wrapped ErrNotFound", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "kb_section") || !strings.Contains(msg, "777") {
		t.Fatalf("error message must name entity type and API-returned id: %q", msg)
	}
}

func TestResolveArticleHierarchyCategoryMissingNamesEntity(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/kb_article/1.json":
			writeJSON(w, http.StatusOK,
				`{"kb_article":{"article_id":1,"section_id":11,"section_id_arr":[11],`+
					`"article_title":"T","article_content":"c","article_tags":"",`+
					`"access_type":"public","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		case "/api/kb_section/11.json":
			writeJSON(w, http.StatusOK,
				`{"kb_section":{"section_id":11,"category_id":555,"section_title":"A",`+
					`"section_description":"","active":true,`+
					`"created_at":"a","updated_at":"a"}}`)
		default:
			writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	_, err := client.ResolveArticleHierarchy(context.Background(), 1)
	if !errors.Is(err, omnidesk.ErrHierarchyStage) {
		t.Fatalf("err = %v, want ErrHierarchyStage", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "kb_category") || !strings.Contains(msg, "555") {
		t.Fatalf("error message must name entity type and API-returned id: %q", msg)
	}
}
