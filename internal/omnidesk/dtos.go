package omnidesk

import (
	"net/url"
	"strconv"
)

// KBCategory is the wire shape returned under the kb_category envelope key.
type KBCategory struct {
	CategoryID    ID     `json:"category_id"`
	CategoryTitle string `json:"category_title"`
	Active        bool   `json:"active"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// KBSection is the wire shape returned under the kb_section envelope key.
type KBSection struct {
	SectionID          ID     `json:"section_id"`
	CategoryID         ID     `json:"category_id"`
	SectionTitle       string `json:"section_title"`
	SectionDescription string `json:"section_description"`
	Active             bool   `json:"active"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// KBArticle is the wire shape returned under the kb_article envelope key.
// List rows carry article_content as well; metadata tools strip it.
type KBArticle struct {
	ArticleID      ID     `json:"article_id"`
	SectionID      ID     `json:"section_id"`
	ArticleTitle   string `json:"article_title"`
	SectionIDArr   []ID   `json:"section_id_arr"`
	ArticleContent string `json:"article_content"`
	ArticleTags    string `json:"article_tags"`
	AccessType     string `json:"access_type"`
	Active         bool   `json:"active"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// Case is the wire shape returned under the case envelope key.
type Case struct {
	CaseID         ID             `json:"case_id"`
	CaseNumber     string         `json:"case_number"`
	Subject        string         `json:"subject"`
	UserID         ID             `json:"user_id"`
	StaffID        ID             `json:"staff_id"`
	GroupID        ID             `json:"group_id"`
	Status         string         `json:"status"`
	Priority       string         `json:"priority"`
	Channel        string         `json:"channel"`
	ChannelSource  string         `json:"channel_source,omitempty"`
	Recipient      string         `json:"recipient,omitempty"`
	CCEmails       string         `json:"cc_emails,omitempty"`
	BCCEmails      string         `json:"bcc_emails,omitempty"`
	Deleted        bool           `json:"deleted"`
	Spam           bool           `json:"spam"`
	CreatedAt      string         `json:"created_at"`
	ClosedAt       string         `json:"closed_at,omitempty"`
	UpdatedAt      string         `json:"updated_at"`
	LastResponseAt string         `json:"last_response_at,omitempty"`
	ParentCaseID   ID             `json:"parent_case_id,omitempty"`
	LanguageID     ID             `json:"language_id,omitempty"`
	CustomFields   map[string]any `json:"custom_fields,omitempty"`
	Labels         []ID           `json:"labels,omitempty"`
	LockedLabels   []ID           `json:"locked_labels,omitempty"`
	Rating         string         `json:"rating,omitempty"`
	RatingComment  string         `json:"rating_comment,omitempty"`
	RatedStaffID   ID             `json:"rated_staff_id,omitempty"`
}

// Message is the wire shape returned under the message envelope key.
// Note marks internal notes: note rows ARE the case notes.
type Message struct {
	MessageID     ID     `json:"message_id"`
	UserID        ID     `json:"user_id"`
	StaffID       ID     `json:"staff_id"`
	Content       string `json:"content,omitempty"`
	ContentHTML   string `json:"content_html,omitempty"`
	Note          bool   `json:"note"`
	SentViaRule   bool   `json:"sent_via_rule,omitempty"`
	CreatedAt     string `json:"created_at"`
	SentAt        string `json:"sent_at,omitempty"`
	Rating        string `json:"rating,omitempty"`
	RatingComment string `json:"rating_comment,omitempty"`
	RatedStaffID  ID     `json:"rated_staff_id,omitempty"`
}

// KBCategoryListQuery holds the pagination parameters of
// GET /api/kb_category.json. Nil pointers are omitted from the query string.
type KBCategoryListQuery struct {
	Page  *int
	Limit *int
}

// ToQuery encodes the query parameters; nil pointers are omitted so
// page=1 and an absent page stay distinguishable.
func (q KBCategoryListQuery) ToQuery() url.Values {
	values := url.Values{}
	setQueryInt(values, "page", q.Page)
	setQueryInt(values, "limit", q.Limit)

	return values
}

// KBSectionListQuery holds the filter and pagination parameters of
// GET /api/kb_section.json. Nil pointers are omitted from the query string.
type KBSectionListQuery struct {
	CategoryID *ID
	Page       *int
	Limit      *int
}

// ToQuery encodes the query parameters; nil pointers are omitted.
func (q KBSectionListQuery) ToQuery() url.Values {
	values := url.Values{}
	setQueryID(values, "category_id", q.CategoryID)
	setQueryInt(values, "page", q.Page)
	setQueryInt(values, "limit", q.Limit)

	return values
}

// KBArticleListQuery holds the filter, sort and pagination parameters of
// GET /api/kb_article.json. Nil pointers are omitted from the query string.
type KBArticleListQuery struct {
	Search    *string
	SectionID *ID
	Sort      *string
	Page      *int
	Limit     *int
}

// ToQuery encodes the query parameters; nil pointers are omitted.
func (q KBArticleListQuery) ToQuery() url.Values {
	values := url.Values{}
	setQueryString(values, "search", q.Search)
	setQueryID(values, "section_id", q.SectionID)
	setQueryString(values, "sort", q.Sort)
	setQueryInt(values, "page", q.Page)
	setQueryInt(values, "limit", q.Limit)

	return values
}

// CaseListQuery holds the filter and pagination parameters of
// GET /api/cases.json. Nil pointers are omitted from the query string.
type CaseListQuery struct {
	Page      *int
	Limit     *int
	Status    *string
	UserEmail *string
	Subject   *string
	FromTime  *string
	ToTime    *string
	Sort      *string
}

// ToQuery encodes the query parameters; nil pointers are omitted.
func (q CaseListQuery) ToQuery() url.Values {
	values := url.Values{}
	setQueryInt(values, "page", q.Page)
	setQueryInt(values, "limit", q.Limit)
	setQueryString(values, "status", q.Status)
	setQueryString(values, "user_email", q.UserEmail)
	setQueryString(values, "subject", q.Subject)
	setQueryString(values, "from_time", q.FromTime)
	setQueryString(values, "to_time", q.ToTime)
	setQueryString(values, "sort", q.Sort)

	return values
}

// MessageListQuery holds the pagination and order parameters of
// GET /api/cases/[id]/messages.json. Nil pointers are omitted from the query string.
type MessageListQuery struct {
	Page  *int
	Limit *int
	Order *string
}

// ToQuery encodes the query parameters; nil pointers are omitted.
func (q MessageListQuery) ToQuery() url.Values {
	values := url.Values{}
	setQueryInt(values, "page", q.Page)
	setQueryInt(values, "limit", q.Limit)
	setQueryString(values, "order", q.Order)

	return values
}

func setQueryInt(values url.Values, key string, value *int) {
	if value != nil {
		values.Set(key, strconv.Itoa(*value))
	}
}

func setQueryID(values url.Values, key string, value *ID) {
	if value != nil {
		values.Set(key, strconv.FormatInt(int64(*value), 10))
	}
}

func setQueryString(values url.Values, key string, value *string) {
	if value != nil && *value != "" {
		values.Set(key, *value)
	}
}
