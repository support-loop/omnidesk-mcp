package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type getKBArticleInput struct {
	ArticleID int64   `json:"article_id"       jsonschema:"numeric article identifier from list_kb_articles"`
	Detail    *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed"`
}

// Validate rejects invalid get_kb_article input before any HTTP call.
func (in getKBArticleInput) Validate() string {
	if in.ArticleID <= 0 {
		return "article_id must be a positive integer"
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

type getKBArticleConciseOutput struct {
	Article articleBase `json:"article" jsonschema:"the requested article without article_content"`
}

type getKBArticleDetailedOutput struct {
	Article articleFull `json:"article" jsonschema:"the requested article including article_content"`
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
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	item, err := t.client.GetKBArticle(ctx, omnidesk.ID(in.ArticleID))
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	if tool.IsDetailed(in.Detail) {
		return nil, getKBArticleDetailedOutput{Article: newArticleFull(item)}, nil
	}

	return nil, getKBArticleConciseOutput{Article: newArticleBase(item)}, nil
}
