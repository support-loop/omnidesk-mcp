package omnidesk

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

const (
	kbCategoriesPath = "kb_category.json"
	kbSectionsPath   = "kb_section.json"
	kbArticlesPath   = "kb_article.json"
	kbCategoryEntity = "kb_category"
	kbSectionEntity  = "kb_section"
	kbArticleEntity  = "kb_article"
)

// ListKBCategories reads one page of categories: GET /api/kb_category.json.
func (c *Client) ListKBCategories(ctx context.Context, q KBCategoryListQuery) (ListResult[KBCategory], error) {
	return ListEntities[KBCategory](ctx, c, withQuery(kbCategoriesPath, q.ToQuery()), kbCategoryEntity)
}

// ListKBSections reads one page of a category's sections:
// GET /api/kb_section.json?category_id=.
func (c *Client) ListKBSections(ctx context.Context, q KBSectionListQuery) (ListResult[KBSection], error) {
	return ListEntities[KBSection](ctx, c, withQuery(kbSectionsPath, q.ToQuery()), kbSectionEntity)
}

// ListKBArticles reads one page of article metadata: GET /api/kb_article.json.
// Rows include article_content; metadata tools strip it before returning.
func (c *Client) ListKBArticles(ctx context.Context, q KBArticleListQuery) (ListResult[KBArticle], error) {
	return ListEntities[KBArticle](ctx, c, withQuery(kbArticlesPath, q.ToQuery()), kbArticleEntity)
}

// GetKBArticle reads one article with full content:
// GET /api/kb_article/[id].json (entity-name-keyed single-object payload).
func (c *Client) GetKBArticle(ctx context.Context, articleID ID) (KBArticle, error) {
	var raw json.RawMessage
	path := kbArticleEntity + "/" + strconv.FormatInt(int64(articleID), 10) + ".json"
	if _, err := c.do(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return KBArticle{}, err
	}

	return decodeSingleEntity[KBArticle](raw, kbArticleEntity)
}
