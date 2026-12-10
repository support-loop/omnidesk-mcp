package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

type listKBArticlesInput struct {
	Search    *string `json:"search,omitempty"     jsonschema:"full-text search, at least 3 characters when set; OmniDesk match operators (prefix ^, suffix ^) apply"`
	SectionID *int64  `json:"section_id,omitempty" jsonschema:"restrict results to one section id from list_kb_sections"`
	Sort      *string `json:"sort,omitempty"       jsonschema:"sort order; empty uses the API default; valid values: id_desc, id_asc, created_at_desc, created_at_asc, manual_order"`
	Limit     *int    `json:"limit,omitempty"      jsonschema:"page size between 1 and 100; empty uses the API default"`
	Page      *int    `json:"page,omitempty"       jsonschema:"page number of at least 1; empty uses the API default"`
	Detail    *string `json:"detail,omitempty"     jsonschema:"output detail: concise (default, no article_content) or detailed (adds article_content)"`
}

// articleSummary is the concise metadata row of list_kb_articles.
type articleSummary struct {
	ArticleID    int64   `json:"article_id"     jsonschema:"numeric article identifier"`
	SectionID    int64   `json:"section_id"     jsonschema:"primary section id"`
	SectionIDArr []int64 `json:"section_id_arr" jsonschema:"all section ids the article belongs to"`
	ArticleTitle string  `json:"article_title"  jsonschema:"article title"`
	ArticleTags  string  `json:"article_tags"   jsonschema:"comma-separated tags"`
	AccessType   string  `json:"access_type"    jsonschema:"access type, e.g. public or staff_only"`
	Active       bool    `json:"active"         jsonschema:"true when the article is published"`
	CreatedAt    string  `json:"created_at"     jsonschema:"creation time"`
	UpdatedAt    string  `json:"updated_at"     jsonschema:"last update time"`
}

// articleRowDetailed embeds the concise row and adds article_content.
type articleRowDetailed struct {
	articleSummary

	ArticleContent string `json:"article_content" jsonschema:"full article HTML content"`
}

type listKBArticlesConciseOutput struct {
	Items      []articleSummary `json:"items"       jsonschema:"page of article metadata without article_content"`
	TotalCount int              `json:"total_count" jsonschema:"total articles matching the filters before pagination"`
}

type listKBArticlesDetailedOutput struct {
	Items      []articleRowDetailed `json:"items"       jsonschema:"page of articles including article_content"`
	TotalCount int                  `json:"total_count" jsonschema:"total articles matching the filters before pagination"`
}

func (t *Tool) registerListKBArticles(server *mcp.Server) {
	const title = "List KB articles"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List OmniDesk knowledge-base articles with optional search, section filter, " +
			"sort and pagination. detail=concise (default) returns metadata without article_content; " +
			"detail=detailed adds article_content per row (owner amendment to O3: content only on " +
			"explicit detail=detailed). search needs at least 3 characters; sort accepts id_desc, " +
			"id_asc, created_at_desc, created_at_asc or manual_order; limit is 1-100 and page is at least 1.",
		InputSchema:  nil,
		Name:         "list_kb_articles",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListKBArticles)
}

func (t *Tool) handleListKBArticles(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listKBArticlesInput,
) (*mcp.CallToolResult, any, error) {
	if msg := validateSearch(in.Search); msg != "" {
		return toolerr.Error(msg), nil, nil
	}
	if msg := validateSort(in.Sort); msg != "" {
		return toolerr.Error(msg), nil, nil
	}
	if msg := validateLimitPage(in.Limit, in.Page); msg != "" {
		return toolerr.Error(msg), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	result, err := t.client.ListKBArticles(ctx, omnidesk.KBArticleListQuery{
		Search:    in.Search,
		SectionID: optionalID(in.SectionID),
		Sort:      in.Sort,
		Page:      in.Page,
		Limit:     in.Limit,
	})
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	if tool.IsDetailed(in.Detail) {
		rows := make([]articleRowDetailed, 0, len(result.Items))
		for _, item := range result.Items {
			rows = append(rows, articleRowDetailed{
				articleSummary: articleSummary{
					ArticleID:    int64(item.ArticleID),
					SectionID:    int64(item.SectionID),
					SectionIDArr: idsToInt64(item.SectionIDArr),
					ArticleTitle: item.ArticleTitle,
					ArticleTags:  item.ArticleTags,
					AccessType:   item.AccessType,
					Active:       item.Active,
					CreatedAt:    item.CreatedAt,
					UpdatedAt:    item.UpdatedAt,
				},
				ArticleContent: item.ArticleContent,
			})
		}

		return nil, listKBArticlesDetailedOutput{Items: rows, TotalCount: result.Total}, nil
	}

	rows := make([]articleSummary, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, articleSummary{
			ArticleID:    int64(item.ArticleID),
			SectionID:    int64(item.SectionID),
			SectionIDArr: idsToInt64(item.SectionIDArr),
			ArticleTitle: item.ArticleTitle,
			ArticleTags:  item.ArticleTags,
			AccessType:   item.AccessType,
			Active:       item.Active,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
		})
	}

	return nil, listKBArticlesConciseOutput{Items: rows, TotalCount: result.Total}, nil
}
