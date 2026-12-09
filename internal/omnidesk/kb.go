package omnidesk

import "context"

const kbCategoriesPath = "kb_category.json"

// ListKBCategories is the reference read: GET /api/kb_category.json.
func (c *Client) ListKBCategories(ctx context.Context) (ListResult[KBCategory], error) {
	return ListEntities[KBCategory](ctx, c, kbCategoriesPath, "kb_category")
}
