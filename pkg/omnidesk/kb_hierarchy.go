package omnidesk

import (
	"context"
	"errors"
	"fmt"
)

// ErrHierarchyStage marks a failure of one stage of ResolveArticleHierarchy.
// Wrapped messages name the entity type and the id as returned by the API.
var ErrHierarchyStage = errors.New("hierarchy stage")

// ArticleHierarchy is the resolved chain for one article: the article itself,
// every distinct section it belongs to, and every distinct parent category
// of those sections.
type ArticleHierarchy struct {
	Article    KBArticle
	Sections   []KBSection
	Categories []KBCategory
}

// ResolveArticleHierarchy fetches the article (1 GET), then each distinct
// section from section_id + section_id_arr (N GETs), then each distinct
// category_id from those sections (M GETs). Ids are deduplicated across the
// chain. Cost is 1 + N + M reads; the article payload has no category_id so
// resolution always goes through sections.
func (c *Client) ResolveArticleHierarchy(ctx context.Context, articleID ID) (ArticleHierarchy, error) {
	article, err := c.GetKBArticle(ctx, articleID)
	if err != nil {
		return ArticleHierarchy{}, err
	}

	sectionIDs := distinctSectionIDs(article)
	sections := make([]KBSection, 0, len(sectionIDs))
	for _, id := range sectionIDs {
		section, secErr := c.GetKBSection(ctx, id)
		if secErr != nil {
			return ArticleHierarchy{}, fmt.Errorf("%w: kb_section %d: %w", ErrHierarchyStage, id, secErr)
		}
		sections = append(sections, section)
	}

	categoryIDs := distinctCategoryIDs(sections)
	categories := make([]KBCategory, 0, len(categoryIDs))
	for _, id := range categoryIDs {
		category, catErr := c.GetKBCategory(ctx, id)
		if catErr != nil {
			return ArticleHierarchy{}, fmt.Errorf("%w: kb_category %d: %w", ErrHierarchyStage, id, catErr)
		}
		categories = append(categories, category)
	}

	return ArticleHierarchy{Article: article, Sections: sections, Categories: categories}, nil
}

// distinctSectionIDs returns the positive ids from section_id followed by
// section_id_arr, deduplicated, preserving first-seen order.
func distinctSectionIDs(article KBArticle) []ID {
	seen := make(map[ID]struct{}, 1+len(article.SectionIDArr))
	ids := make([]ID, 0, 1+len(article.SectionIDArr))
	add := func(id ID) {
		if id <= 0 {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	add(article.SectionID)
	for _, id := range article.SectionIDArr {
		add(id)
	}

	return ids
}

// distinctCategoryIDs returns the positive category_id values from sections,
// deduplicated, preserving first-seen order.
func distinctCategoryIDs(sections []KBSection) []ID {
	seen := make(map[ID]struct{}, len(sections))
	ids := make([]ID, 0, len(sections))
	for _, section := range sections {
		if section.CategoryID <= 0 {
			continue
		}
		if _, ok := seen[section.CategoryID]; ok {
			continue
		}
		seen[section.CategoryID] = struct{}{}
		ids = append(ids, section.CategoryID)
	}

	return ids
}
