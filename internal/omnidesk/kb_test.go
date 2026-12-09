package omnidesk_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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
	res, err := client.ListKBCategories(context.Background())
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
