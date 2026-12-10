package kb

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

type getKBArticleHierarchyInput struct {
	ArticleID int64   `json:"article_id"       jsonschema:"numeric article identifier from list_kb_articles"`
	Detail    *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed; detailed adds the full article body"`
}

type getKBArticleHierarchyConciseOutput struct {
	Article    articleConciseDTO `json:"article"    jsonschema:"the requested article without article_content"`
	Sections   []kbSectionDTO    `json:"sections"   jsonschema:"distinct sections the article belongs to"`
	Categories []kbCategoryDTO   `json:"categories" jsonschema:"distinct parent categories of those sections"`
}

type getKBArticleHierarchyDetailedOutput struct {
	Article    articleDetailedDTO `json:"article"    jsonschema:"the requested article including article_content"`
	Sections   []kbSectionDTO     `json:"sections"   jsonschema:"distinct sections the article belongs to"`
	Categories []kbCategoryDTO    `json:"categories" jsonschema:"distinct parent categories of those sections"`
}

func (t *Tool) registerGetKBArticleHierarchy(server *mcp.Server) {
	const title = "Get KB article hierarchy"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Resolve the OmniDesk knowledge-base hierarchy for one article: " +
			"the article, every distinct section from section_id and section_id_arr, " +
			"and every distinct parent category of those sections. " +
			"Issues an explicit multi-GET chain: 1 article read + one read per distinct section " +
			"+ one read per distinct category (1 + N + M API reads; ids are deduplicated; no auto-retry). " +
			"detail=concise (default) omits article_content; detail=detailed adds the full article body. " +
			"Use get_kb_article when only the article body is needed - that tool issues exactly one read.",
		InputSchema:  nil,
		Name:         "get_kb_article_hierarchy",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetKBArticleHierarchy)
}

func (t *Tool) handleGetKBArticleHierarchy(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getKBArticleHierarchyInput,
) (*mcp.CallToolResult, any, error) {
	if in.ArticleID <= 0 {
		return toolerr.Error("article_id must be a positive integer"), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	hierarchy, err := t.client.ResolveArticleHierarchy(ctx, omnidesk.ID(in.ArticleID))
	if err != nil {
		return toolerr.Error(describeHierarchy(err)), nil, nil
	}

	sections := make([]kbSectionDTO, 0, len(hierarchy.Sections))
	for _, item := range hierarchy.Sections {
		sections = append(sections, kbSectionDTO{
			SectionID:          int64(item.SectionID),
			CategoryID:         int64(item.CategoryID),
			SectionTitle:       item.SectionTitle,
			SectionDescription: item.SectionDescription,
			Active:             item.Active,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		})
	}

	categories := make([]kbCategoryDTO, 0, len(hierarchy.Categories))
	for _, item := range hierarchy.Categories {
		categories = append(categories, kbCategoryDTO{
			CategoryID:    int64(item.CategoryID),
			CategoryTitle: item.CategoryTitle,
			Active:        item.Active,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
		})
	}

	conciseArticle := articleConciseDTO{
		ArticleID:    int64(hierarchy.Article.ArticleID),
		SectionID:    int64(hierarchy.Article.SectionID),
		SectionIDArr: idsToInt64(hierarchy.Article.SectionIDArr),
		ArticleTitle: hierarchy.Article.ArticleTitle,
		Active:       hierarchy.Article.Active,
	}
	if tool.IsDetailed(in.Detail) {
		return nil, getKBArticleHierarchyDetailedOutput{
			Article: articleDetailedDTO{
				articleConciseDTO: conciseArticle,
				ArticleContent:    hierarchy.Article.ArticleContent,
				ArticleTags:       hierarchy.Article.ArticleTags,
				AccessType:        hierarchy.Article.AccessType,
				CreatedAt:         hierarchy.Article.CreatedAt,
				UpdatedAt:         hierarchy.Article.UpdatedAt,
			},
			Sections:   sections,
			Categories: categories,
		}, nil
	}

	return nil, getKBArticleHierarchyConciseOutput{
		Article:    conciseArticle,
		Sections:   sections,
		Categories: categories,
	}, nil
}

// describeHierarchy maps resolver failures. Stage failures are wrapped by
// ResolveArticleHierarchy as "<cause>: kb_<entity> <id>: ..." and must keep
// naming the entity type and the API-returned id; other failures use the
// shared taxonomy.
func describeHierarchy(err error) string {
	if errors.Is(err, omnidesk.ErrHierarchyStage) {
		return err.Error()
	}

	return describe(err)
}
