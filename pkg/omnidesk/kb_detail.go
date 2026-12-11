package omnidesk

import (
	"context"
	"encoding/json"
	"strconv"
)

// GetKBCategory reads one category with full fields:
// GET /api/kb_category/[id].json (entity-name-keyed single-object payload).
func (c *Client) GetKBCategory(ctx context.Context, categoryID ID) (KBCategory, error) {
	var raw json.RawMessage
	path := kbCategoryEntity + "/" + strconv.FormatInt(int64(categoryID), 10) + ".json"
	if _, err := c.doGet(ctx, path, &raw); err != nil {
		return KBCategory{}, err
	}

	return decodeSingleEntity[KBCategory](raw, kbCategoryEntity)
}

// GetKBSection reads one section with full fields:
// GET /api/kb_section/[id].json (entity-name-keyed single-object payload).
func (c *Client) GetKBSection(ctx context.Context, sectionID ID) (KBSection, error) {
	var raw json.RawMessage
	path := kbSectionEntity + "/" + strconv.FormatInt(int64(sectionID), 10) + ".json"
	if _, err := c.doGet(ctx, path, &raw); err != nil {
		return KBSection{}, err
	}

	return decodeSingleEntity[KBSection](raw, kbSectionEntity)
}
