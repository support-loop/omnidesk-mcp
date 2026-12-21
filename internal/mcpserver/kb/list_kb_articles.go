package kb

import (
	"context"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type listKBArticlesInput struct {
	Search    *string `json:"search,omitempty"     jsonschema:"full-text search, at least 3 characters when set; OmniDesk match operators (prefix ^, suffix ^) apply"`
	SectionID *int64  `json:"section_id,omitempty" jsonschema:"restrict results to one section id from list_kb_sections"`
	Sort      *string `json:"sort,omitempty"       jsonschema:"sort order; empty uses the API default; valid values: id_desc, id_asc, created_at_desc, created_at_asc, manual_order"`
	Limit     *int    `json:"limit,omitempty"      jsonschema:"page size between 1 and 100; empty uses the API default"`
	Page      *int    `json:"page,omitempty"       jsonschema:"page number of at least 1; empty uses the API default"`
	Detail    *string `json:"detail,omitempty"     jsonschema:"output detail: concise (default, no article_content) or detailed (adds article_content)"`
}

// Validate rejects invalid list_kb_articles input before any HTTP call. Empty
// optional strings mean "absent" and are accepted.
func (in listKBArticlesInput) Validate() string {
	if in.Search != nil && *in.Search != "" && utf8.RuneCountInString(*in.Search) < minSearchLen {
		return "search must be at least 3 characters"
	}
	if in.Sort != nil {
		switch *in.Sort {
		case "", "id_desc", "id_asc", "created_at_desc", "created_at_asc", "manual_order":
		default:
			return "sort must be one of id_desc, id_asc, created_at_desc, created_at_asc, manual_order"
		}
	}
	if in.Limit != nil && (*in.Limit < limitMin || *in.Limit > limitMax) {
		return limitInvalidMsg
	}
	if in.Page != nil && *in.Page < pageMin {
		return pageInvalidMsg
	}
	if in.Detail != nil {
		switch *in.Detail {
		case "", tool.DetailConcise, tool.DetailDetailed:
		default:
			return detailInvalidMsg
		}
	}

	return ""
}

// articleBase is the minimal article shape shared by the list and get tools.
type articleBase struct {
	ArticleID    int64   `json:"article_id"     jsonschema:"numeric article identifier"`
	SectionID    int64   `json:"section_id"     jsonschema:"primary section id"`
	SectionIDArr []int64 `json:"section_id_arr" jsonschema:"all section ids the article belongs to"`
	ArticleTitle string  `json:"article_title"  jsonschema:"article title"`
	Active       bool    `json:"active"         jsonschema:"true when the article is published"`
}

// articleMeta adds listing metadata on top of articleBase.
type articleMeta struct {
	ArticleTags string `json:"article_tags" jsonschema:"comma-separated tags"`
	AccessType  string `json:"access_type"  jsonschema:"access type, e.g. public or staff_only"`
	CreatedAt   string `json:"created_at"   jsonschema:"creation time"`
	UpdatedAt   string `json:"updated_at"   jsonschema:"last update time"`
}

// articleSummary is the list_kb_articles concise row (base + meta, no content).
type articleSummary struct {
	articleBase
	articleMeta
}

// articleFull is the detailed article row shared by list_kb_articles and
// get_kb_article (detail=detailed): base + meta + content.
type articleFull struct {
	articleSummary

	ArticleContent string `json:"article_content" jsonschema:"full article HTML content"`
}

type listKBArticlesConciseOutput struct {
	Items      []articleSummary `json:"items"       jsonschema:"page of article metadata without article_content"`
	TotalCount int              `json:"total_count" jsonschema:"total articles matching the filters before pagination"`
}

type listKBArticlesDetailedOutput struct {
	Items      []articleFull `json:"items"       jsonschema:"page of articles including article_content"`
	TotalCount int           `json:"total_count" jsonschema:"total articles matching the filters before pagination"`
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
	if msg := in.Validate(); msg != "" {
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
		rows := make([]articleFull, 0, len(result.Items))
		for _, item := range result.Items {
			rows = append(rows, newArticleFull(item))
		}

		return nil, listKBArticlesDetailedOutput{Items: rows, TotalCount: result.Total}, nil
	}

	rows := make([]articleSummary, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, newArticleSummary(item))
	}

	return nil, listKBArticlesConciseOutput{Items: rows, TotalCount: result.Total}, nil
}
