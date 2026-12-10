package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

type getKBArticleInput struct {
	ArticleID int64   `json:"article_id"       jsonschema:"numeric article identifier from list_kb_articles"`
	Detail    *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed"`
}

// articleConciseDTO is the light article shape (default detail).
type articleConciseDTO struct {
	ArticleID    int64   `json:"article_id"     jsonschema:"numeric article identifier"`
	SectionID    int64   `json:"section_id"     jsonschema:"primary section id"`
	SectionIDArr []int64 `json:"section_id_arr" jsonschema:"all section ids the article belongs to"`
	ArticleTitle string  `json:"article_title"  jsonschema:"article title"`
	Active       bool    `json:"active"         jsonschema:"true when the article is published"`
}

// articleDetailedDTO embeds the concise shape and adds the heavy fields.
type articleDetailedDTO struct {
	articleConciseDTO

	ArticleContent string `json:"article_content" jsonschema:"full article HTML content"`
	ArticleTags    string `json:"article_tags"    jsonschema:"comma-separated tags"`
	AccessType     string `json:"access_type"     jsonschema:"access type, e.g. public or staff_only"`
	CreatedAt      string `json:"created_at"      jsonschema:"creation time"`
	UpdatedAt      string `json:"updated_at"      jsonschema:"last update time"`
}

type getKBArticleConciseOutput struct {
	Article articleConciseDTO `json:"article" jsonschema:"the requested article without article_content"`
}

type getKBArticleDetailedOutput struct {
	Article articleDetailedDTO `json:"article" jsonschema:"the requested article including article_content"`
}

func (t *Tool) registerGetKBArticle(server *mcp.Server) {
	const title = "Get KB article"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one OmniDesk knowledge-base article by article_id. " +
			"detail=concise (default) returns ids, title and active; detail=detailed adds " +
			"article_content, article_tags, access_type and timestamps. " +
			"article_id comes from list_kb_articles; this tool issues exactly one API read.",
		InputSchema:  nil,
		Name:         "get_kb_article",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetKBArticle)
}

func (t *Tool) handleGetKBArticle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getKBArticleInput,
) (*mcp.CallToolResult, any, error) {
	if in.ArticleID <= 0 {
		return toolerr.Error("article_id must be a positive integer"), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	item, err := t.client.GetKBArticle(ctx, omnidesk.ID(in.ArticleID))
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	concise := articleConciseDTO{
		ArticleID:    int64(item.ArticleID),
		SectionID:    int64(item.SectionID),
		SectionIDArr: idsToInt64(item.SectionIDArr),
		ArticleTitle: item.ArticleTitle,
		Active:       item.Active,
	}
	if tool.IsDetailed(in.Detail) {
		return nil, getKBArticleDetailedOutput{Article: articleDetailedDTO{
			articleConciseDTO: concise,
			ArticleContent:    item.ArticleContent,
			ArticleTags:       item.ArticleTags,
			AccessType:        item.AccessType,
			CreatedAt:         item.CreatedAt,
			UpdatedAt:         item.UpdatedAt,
		}}, nil
	}

	return nil, getKBArticleConciseOutput{Article: concise}, nil
}
