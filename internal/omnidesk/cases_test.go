package omnidesk_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

const (
	casesListPath  = "/api/cases.json"
	caseEntityJSON = `"case"`
)

func TestListCasesSendsFiltersAndDecodesObjectEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != casesListPath {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		want := map[string]string{
			"page":       "2",
			"limit":      "50",
			"status":     "open",
			"user_email": "user@example.com",
			"subject":    "need help",
			"from_time":  "2026-01-01",
			"to_time":    "2026-02-01",
			"sort":       "created_at_asc",
		}
		for key, value := range want {
			if got := q.Get(key); got != value {
				t.Errorf("query %s = %q, want %q", key, got, value)
			}
		}
		writeJSON(w, http.StatusOK,
			`{"0":{"case":{"case_id":2000,"case_number":"664-245551","subject":"I need help",`+
				`"status":"open","priority":"low","channel":"email","user_id":123,"staff_id":22,`+
				`"created_at":"Mon, 05 May 2014 00:15:17 +0300","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200"}},`+
				`"1":{"case":{"case_id":2001,"case_number":"334-245651","subject":"Oh, help me please",`+
				`"status":"waiting","priority":"normal","channel":"facebook","user_id":123,"staff_id":0,`+
				`"created_at":"Mon, 05 May 2014 00:15:17 +0300","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200"}},`+
				`"total_count":17}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListCases(context.Background(), omnidesk.CaseListQuery{
		Page:      new(2),
		Limit:     new(50),
		Status:    new("open"),
		UserEmail: new("user@example.com"),
		Subject:   new("need help"),
		FromTime:  new("2026-01-01"),
		ToTime:    new("2026-02-01"),
		Sort:      new("created_at_asc"),
	})
	if err != nil {
		t.Fatalf("list cases: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(res.Items))
	}
	if res.Items[0].CaseID != 2000 || res.Items[0].Status != "open" {
		t.Fatalf("first case = %+v", res.Items[0])
	}
	if res.Items[1].CaseID != 2001 || res.Items[1].Priority != "normal" {
		t.Fatalf("second case = %+v", res.Items[1])
	}
	if res.Total != 17 {
		t.Fatalf("total = %d, want 17", res.Total)
	}
}

func TestListCasesDecodesArrayEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != casesListPath {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("query = %q, want empty", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK,
			`{"0":{"case":[{"case_id":3000,"subject":"array form","status":"closed"}]},"total_count":1}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListCases(context.Background(), omnidesk.CaseListQuery{})
	if err != nil {
		t.Fatalf("list cases: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].CaseID != 3000 {
		t.Fatalf("items = %+v", res.Items)
	}
	if res.Items[0].Status != "closed" {
		t.Fatalf("status = %q", res.Items[0].Status)
	}
}

func TestGetCaseDecodesSingleCaseEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/cases/2000.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK,
			`{"case":{"case_id":2000,"case_number":"664-245651","subject":"I need help",`+
				`"user_id":123,"staff_id":22,"group_id":44,"status":"closed","priority":"normal",`+
				`"channel":"email","channel_source":"company@domain.ru","recipient":"user@domain.ru",`+
				`"deleted":false,"spam":false,"created_at":"Mon, 05 May 2014 00:15:17 +0300",`+
				`"closed_at":"-","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200",`+
				`"last_response_at":"Tue, 23 Dec 2014 10:55:23 +0200","parent_case_id":0,`+
				`"language_id":2,"labels":[101,102],"locked_labels":[101]}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	got, err := client.GetCase(context.Background(), 2000)
	if err != nil {
		t.Fatalf("get case: %v", err)
	}
	if got.CaseID != 2000 || got.CaseNumber != "664-245651" {
		t.Fatalf("case = %+v", got)
	}
	if got.Status != "closed" || got.ClosedAt != "-" {
		t.Fatalf("status/closed_at = %q/%q", got.Status, got.ClosedAt)
	}
	if got.GroupID != 44 || got.ParentCaseID != 0 || got.LanguageID != 2 {
		t.Fatalf("ids = %+v", got)
	}
	if len(got.Labels) != 2 || got.Labels[0] != 101 || len(got.LockedLabels) != 1 {
		t.Fatalf("labels = %+v locked = %+v", got.Labels, got.LockedLabels)
	}
	if got.Spam || got.Deleted {
		t.Fatal("spam/deleted must be false")
	}
}

func TestGetCaseMissingEnvelopeIsErrEnvelope(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"unexpected":true}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if _, err := client.GetCase(context.Background(), 1); err == nil {
		t.Fatal("missing case envelope must fail")
	}
}

func TestListCaseMessagesSendsOrderAndDecodesNoteRows(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/cases/200/messages.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("order"); got != "desc" {
			t.Errorf("order = %q", got)
		}
		if got := q.Get("page"); got != "3" {
			t.Errorf("page = %q", got)
		}
		if got := q.Get("limit"); got != "10" {
			t.Errorf("limit = %q", got)
		}
		writeJSON(w, http.StatusOK,
			`{"0":{"message":{"message_id":2000,"user_id":123,"staff_id":0,"content":"",`+
				`"content_html":"Question from user","note":false,"sent_via_rule":false,`+
				`"created_at":"Mon, 15 May 2023 00:15:17 +0300","sent_at":"Mon, 15 May 2023 00:15:17 +0300"}},`+
				`"1":{"message":{"message_id":200198235,"user_id":0,"staff_id":41094,`+
				`"content":"internal remark","content_html":"internal remark","note":true,`+
				`"sent_via_rule":false,"created_at":"Mon, 15 May 2023 10:20:17 +0300",`+
				`"sent_at":"Mon, 15 May 2023 10:20:17 +0300"}},`+
				`"total_count":17}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListCaseMessages(context.Background(), 200, omnidesk.MessageListQuery{
		Page: new(3), Limit: new(10), Order: new("desc"),
	})
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(res.Items))
	}
	if res.Items[0].Note {
		t.Fatal("first row note must be false")
	}
	if res.Items[0].ContentHTML != "Question from user" {
		t.Fatalf("content_html = %q", res.Items[0].ContentHTML)
	}
	if !res.Items[1].Note {
		t.Fatal("second row note must be true")
	}
	if res.Items[1].MessageID != 200198235 || res.Items[1].StaffID != 41094 {
		t.Fatalf("note row = %+v", res.Items[1])
	}
	if res.Total != 17 {
		t.Fatalf("total = %d, want 17", res.Total)
	}
}

func TestListCaseMessagesOmitsUnsetParams(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("query = %q, want empty", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK, `{"0":{"message":[]},"total_count":0}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	res, err := client.ListCaseMessages(context.Background(), 42, omnidesk.MessageListQuery{})
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	if len(res.Items) != 0 || res.Total != 0 {
		t.Fatalf("result = %+v", res)
	}
}
