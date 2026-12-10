package omnidesk_test

import (
	"context"
	"net/http"

	"os"
	"testing"
	"time"

	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

// TestResolveArticleHierarchyLive is a read-only live probe for T11.
// It runs only when OMNIDESK__DOMAIN/STAFF_EMAIL/API_KEY are set.
func TestResolveArticleHierarchyLive(t *testing.T) {
	t.Parallel()

	domain := os.Getenv("OMNIDESK__DOMAIN")
	email := os.Getenv("OMNIDESK__STAFF_EMAIL")
	key := os.Getenv("OMNIDESK__API_KEY")
	if domain == "" || email == "" || key == "" {
		t.Skip("live credentials not set; UNVERIFIED-LIVE")
	}

	client, err := omnidesk.NewClient(omnidesk.Config{
		Domain:     domain,
		StaffEmail: email,
		APIKey:     key,
	}, &http.Client{Timeout: 30 * time.Second})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	hierarchy, err := client.ResolveArticleHierarchy(context.Background(), 389935)
	if err != nil {
		t.Fatalf("resolve hierarchy live: %v", err)
	}
	if hierarchy.Article.ArticleID != 389935 {
		t.Fatalf("article_id = %d", hierarchy.Article.ArticleID)
	}
	if len(hierarchy.Sections) == 0 {
		t.Fatal("sections must be non-empty")
	}
	if len(hierarchy.Categories) < 1 {
		t.Fatal("need at least one category")
	}
	t.Logf("live hierarchy: sections=%d categories=%d", len(hierarchy.Sections), len(hierarchy.Categories))
	for _, s := range hierarchy.Sections {
		t.Logf("  section_id=%d category_id=%d", s.SectionID, s.CategoryID)
	}
	for _, c := range hierarchy.Categories {
		t.Logf("  category_id=%d", c.CategoryID)
	}
}
