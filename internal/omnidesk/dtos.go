package omnidesk

// KBCategory is the wire shape returned under the kb_category envelope key.
type KBCategory struct {
	CategoryID    int64  `json:"category_id"`
	CategoryTitle string `json:"category_title"`
	Active        bool   `json:"active"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// KBArticle is the wire shape returned under the kb_article envelope key.
type KBArticle struct {
	ArticleID    int64   `json:"article_id"`
	SectionID    int64   `json:"section_id"`
	ArticleTitle string  `json:"article_title"`
	SectionIDArr []int64 `json:"section_id_arr"`
}
