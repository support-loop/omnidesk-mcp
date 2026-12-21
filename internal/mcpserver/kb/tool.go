// Package kb implements the knowledge-base read tools over the OmniDesk client.
package kb

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/omnideskerr"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

const (
	minSearchLen = 3
	limitMin     = 1
	limitMax     = 100
	pageMin      = 1
)

// Model-facing validation rejections shared by the KB tools. The limit, page
// and detail messages each appear in three Validate methods, so they live here
// as constants rather than repeated literals.
const (
	limitInvalidMsg  = "limit must be between 1 and 100"
	pageInvalidMsg   = "page must be >= 1"
	detailInvalidMsg = "detail must be concise or detailed"
)

// Tool registers the KB read tools on an MCP server.
type Tool struct {
	client *omnidesk.Client
}

// New builds the KB tool group on top of the shared OmniDesk client.
func New(client *omnidesk.Client) *Tool {
	return &Tool{client: client}
}

// Register adds every KB read tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerListKBCategories(server)
	t.registerListKBSections(server)
	t.registerListKBArticles(server)
	t.registerGetKBArticle(server)
	t.registerGetKBCategory(server)
	t.registerGetKBSection(server)
}

// describe maps the OmniDesk error taxonomy to a model-facing message.
// Tool handlers return it inside an IsError result; the Go error channel
// stays reserved for protocol failures.
func describe(err error) string {
	return toolerr.Describe(err, omnideskerr.Taxonomy())
}

// optionalID maps a non-positive or absent tool input to a nil query pointer.
func optionalID(value *int64) *omnidesk.ID {
	if value == nil || *value <= 0 {
		return nil
	}
	id := omnidesk.ID(*value)

	return &id
}

// idsToInt64 converts wire IDs to plain int64 for tool output structs.
func idsToInt64(ids []omnidesk.ID) []int64 {
	if ids == nil {
		return nil
	}
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}

	return out
}

// newArticleBase maps the wire article to the minimal shape used by the
// get_kb_article concise output.
func newArticleBase(item omnidesk.KBArticle) articleBase {
	return articleBase{
		ArticleID:    int64(item.ArticleID),
		SectionID:    int64(item.SectionID),
		SectionIDArr: idsToInt64(item.SectionIDArr),
		ArticleTitle: item.ArticleTitle,
		Active:       item.Active,
	}
}

// newArticleSummary maps the wire article to the list_kb_articles concise row.
func newArticleSummary(item omnidesk.KBArticle) articleSummary {
	return articleSummary{
		articleBase: newArticleBase(item),
		articleMeta: articleMeta{
			ArticleTags: item.ArticleTags,
			AccessType:  item.AccessType,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		},
	}
}

// newArticleFull maps the wire article to the detailed row shared by the list
// and get article tools (detail=detailed).
func newArticleFull(item omnidesk.KBArticle) articleFull {
	return articleFull{
		articleSummary: newArticleSummary(item),
		ArticleContent: item.ArticleContent,
	}
}
