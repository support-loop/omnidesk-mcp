package omnidesk_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

func TestListKBCategoriesReferenceMethod(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/kb_category.json" {
			t.Errorf("unexpected request path")
		}
		writeJSON(w, http.StatusOK,
			`{"0":{"kb_category":[{"category_id":24865,"category_title":"General","active":false}]},"total_count":1}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListKBCategories(context.Background(), omnidesk.KBCategoryListQuery{})
	if err != nil {
		t.Fatalf("list kb categories: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].CategoryID != 24865 {
		t.Fatal("unexpected kb_category payload")
	}
	if res.Items[0].CategoryTitle != "General" || res.Items[0].Active {
		t.Fatal("unexpected kb_category fields")
	}
}

func TestListKBCategoriesPassesPageAndLimit(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %q, want 2", got)
		}
		if got := r.URL.Query().Get("limit"); got != "5" {
			t.Errorf("limit = %q, want 5", got)
		}
		writeJSON(w, http.StatusOK, `{"0":{"kb_category":[]},"total_count":0}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListKBCategories(context.Background(), omnidesk.KBCategoryListQuery{
		Page:  new(2),
		Limit: new(5),
	})
	if err != nil {
		t.Fatalf("list kb categories: %v", err)
	}
	if res.Total != 0 || len(res.Items) != 0 {
		t.Fatal("unexpected empty payload")
	}
}

func TestListKBSectionsQueryAndEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_section.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("category_id"); got != "25026" {
			t.Errorf("category_id = %q, want 25026", got)
		}
		if got := r.URL.Query().Get("limit"); got != "10" {
			t.Errorf("limit = %q, want 10", got)
		}
		writeJSON(w, http.StatusOK,
			`{"0":{"kb_section":[{"section_id":82021,"category_id":25026,"section_title":"Test",`+
				`"section_description":"","active":false,"created_at":"Wed, 09 Dec 2026 05:36:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:44 +0300"}]},"total_count":1}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListKBSections(context.Background(), omnidesk.KBSectionListQuery{
		CategoryID: new(omnidesk.ID(25026)),
		Limit:      new(10),
	})
	if err != nil {
		t.Fatalf("list kb sections: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].SectionID != 82021 {
		t.Fatal("unexpected kb_section payload")
	}
	if res.Items[0].CategoryID != 25026 || res.Items[0].SectionTitle != "Test" {
		t.Fatal("unexpected kb_section fields")
	}
	if res.Items[0].Active || res.Total != 1 {
		t.Fatal("unexpected kb_section flags")
	}
}

func TestListKBArticlesQueryAndMixedSectionIDs(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, http.StatusOK,
			`{"0":{"kb_article":[{"article_id":389935,"section_id":82021,`+
				`"section_id_arr":["82021",60168],"article_title":"Test",`+
				`"article_content":"<p>Test</p>","article_tags":"","access_type":"public",`+
				`"active":true,"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}]},"total_count":289}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListKBArticles(context.Background(), omnidesk.KBArticleListQuery{
		Page:      new(3),
		Limit:     new(20),
		Search:    new("тест"),
		SectionID: new(omnidesk.ID(82021)),
		Sort:      new("created_at_desc"),
	})
	if err != nil {
		t.Fatalf("list kb articles: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ArticleID != 389935 {
		t.Fatal("unexpected kb_article payload")
	}
	if res.Total != 289 {
		t.Fatalf("total = %d, want 289", res.Total)
	}
	// section_id_arr arrives as a MIX of JSON strings and numbers; both must decode.
	want := []omnidesk.ID{82021, 60168}
	if len(res.Items[0].SectionIDArr) != len(want) {
		t.Fatalf("section_id_arr len = %d, want %d", len(res.Items[0].SectionIDArr), len(want))
	}
	for i, id := range want {
		if res.Items[0].SectionIDArr[i] != id {
			t.Fatalf("section_id_arr[%d] = %d, want %d", i, res.Items[0].SectionIDArr[i], id)
		}
	}
	if res.Items[0].ArticleContent != "<p>Test</p>" {
		t.Fatal("article_content must decode on the client")
	}
}

func TestGetKBArticleSingleObjectEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kb_article/389935.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK,
			`{"kb_article":{"article_id":389935,"section_id":82021,"section_id_arr":["82021"],`+
				`"article_title":"Test","article_content":"<p>Test</p>","article_tags":"tag",`+
				`"access_type":"public","active":true,`+
				`"created_at":"Wed, 09 Dec 2026 05:37:18 +0300",`+
				`"updated_at":"Wed, 09 Dec 2026 05:37:18 +0300"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	article, err := client.GetKBArticle(context.Background(), 389935)
	if err != nil {
		t.Fatalf("get kb article: %v", err)
	}
	if article.ArticleID != 389935 || article.SectionID != 82021 {
		t.Fatal("unexpected kb_article identity fields")
	}
	if article.ArticleContent != "<p>Test</p>" || article.AccessType != "public" || !article.Active {
		t.Fatal("unexpected kb_article detail fields")
	}
	if len(article.SectionIDArr) != 1 || article.SectionIDArr[0] != 82021 {
		t.Fatal("unexpected section_id_arr")
	}
}

func TestGetKBArticleNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, `{"error":"not found"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if _, err := client.GetKBArticle(context.Background(), 1); !errors.Is(err, omnidesk.ErrNotFound) {
		t.Fatalf("404 must map to ErrNotFound, got %v", err)
	}
}

func TestListEntitiesEmptyEnvelopeIsNotAnError(t *testing.T) {
	t.Parallel()

	// OmniDesk returns a bare {} when a filtered search matches nothing.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := omnidesk.ListEntities[omnidesk.KBArticle](
		context.Background(), client, "kb_article.json", "kb_article",
	)
	if err != nil {
		t.Fatalf("empty envelope must not error: %v", err)
	}
	if len(res.Items) != 0 || res.Total != 0 {
		t.Fatal("empty envelope must decode to an empty page")
	}
}

func TestQueryToQueryOmitsNilPointers(t *testing.T) {
	t.Parallel()

	// page=1 vs absent page must stay distinguishable.
	empty := omnidesk.KBCategoryListQuery{}.ToQuery()
	if empty.Has("page") || empty.Has("limit") {
		t.Fatalf("nil pointers must be omitted: %v", empty)
	}

	pageOne := omnidesk.KBCategoryListQuery{Page: new(1)}.ToQuery()
	if got := pageOne.Get("page"); got != "1" {
		t.Fatalf("page = %q, want 1", got)
	}
}
