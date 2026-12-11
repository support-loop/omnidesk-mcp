package cases_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/cases"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type listCasesWire struct {
	Cases []struct {
		CaseID     int64  `json:"case_id"`
		CaseNumber string `json:"case_number"`
		Subject    string `json:"subject"`
		Status     string `json:"status"`
		Priority   string `json:"priority"`
		Channel    string `json:"channel"`
		StaffID    int64  `json:"staff_id"`
		UserID     int64  `json:"user_id"`
		CreatedAt  string `json:"created_at"`
		UpdatedAt  string `json:"updated_at"`
	} `json:"cases"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type getCaseWire struct {
	Case struct {
		CaseID     int64  `json:"case_id"`
		CaseNumber string `json:"case_number"`
		Subject    string `json:"subject"`
		Status     string `json:"status"`
		Priority   string `json:"priority"`
		Channel    string `json:"channel"`
		UserID     int64  `json:"user_id"`
		StaffID    int64  `json:"staff_id"`
		GroupID    int64  `json:"group_id"`
		CreatedAt  string `json:"created_at"`
		ClosedAt   string `json:"closed_at"`
		UpdatedAt  string `json:"updated_at"`
	} `json:"case"`
}

type listMessagesWire struct {
	Messages []struct {
		MessageID   int64  `json:"message_id"`
		Note        bool   `json:"note"`
		Content     string `json:"content"`
		ContentHTML string `json:"content_html"`
		UserID      int64  `json:"user_id"`
		StaffID     int64  `json:"staff_id"`
		CreatedAt   string `json:"created_at"`
		SentAt      string `json:"sent_at"`
	} `json:"messages"`
	Total int    `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Order string `json:"order"`
}

func newBackend(t *testing.T, handler http.HandlerFunc) (*omnidesk.Client, *atomic.Int32) {
	t.Helper()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	client, err := omnidesk.NewClient(omnidesk.Config{
		Domain:     srv.URL,
		StaffEmail: "staff@example.com",
		APIKey:     "test-key",
	}, http.DefaultClient)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	return client, &calls
}

func rejectHandler(t *testing.T) http.HandlerFunc {
	t.Helper()

	return func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected OmniDesk HTTP call")
	}
}

func callTool(t *testing.T, toolTool tool.Tool, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()

	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{
		Name: "cases-test-server", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	client := mcp.NewClient(&mcp.Implementation{
		Name: "cases-test-client", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	toolTool.Register(server)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	result, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Meta: nil, Name: name, Arguments: args, InputResponses: nil, RequestState: "",
	})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}

	return result
}

func toolErrorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	if !result.IsError {
		t.Fatal("want isError result")
	}
	if len(result.Content) == 0 {
		t.Fatal("error result has no content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] = %T, want *mcp.TextContent", result.Content[0])
	}

	return text.Text
}

func decodeOutput[T any](t *testing.T, result *mcp.CallToolResult) T {
	t.Helper()

	if result.IsError {
		t.Fatalf("unexpected isError result: %s", toolErrorText(t, result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out T
	if unmarshalErr := json.Unmarshal(raw, &out); unmarshalErr != nil {
		t.Fatalf("decode structured content: %v", unmarshalErr)
	}

	return out
}

func TestListCasesValidationRejectsBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{"status enum", map[string]any{"status": "paused"}, "status must be"},
		{"status wrong case", map[string]any{"status": "OPEN"}, "status must be"},
		{"limit zero", map[string]any{"limit": 0}, "limit must be"},
		{"limit over max", map[string]any{"limit": 101}, "limit must be"},
		{"limit negative", map[string]any{"limit": -5}, "limit must be"},
		{"page zero", map[string]any{"page": 0}, "page must be"},
		{"page over max", map[string]any{"page": 501}, "page must be"},
		{"page negative", map[string]any{"page": -1}, "page must be"},
		{"invalid detail", map[string]any{"detail": "full"}, "detail must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls := newBackend(t, rejectHandler(t))
			result := callTool(t, cases.New(client), "list_cases", tt.args)

			text := toolErrorText(t, result)
			if !strings.Contains(text, tt.want) {
				t.Fatalf("error text = %q, want substring %q", text, tt.want)
			}
			if got := calls.Load(); got != 0 {
				t.Fatalf("HTTP calls = %d, want 0 before validation", got)
			}
		})
	}
}

func TestListCasesHappyPath(t *testing.T) {
	t.Parallel()

	client, calls := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/cases.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("page"); got != "2" {
			t.Errorf("page = %q", got)
		}
		if got := q.Get("limit"); got != "50" {
			t.Errorf("limit = %q", got)
		}
		if got := q.Get("status"); got != "open" {
			t.Errorf("status = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(
			`{"0":{"case":{"case_id":2000,"case_number":"664-1","subject":"Help",` +
				`"status":"open","priority":"low","channel":"email","user_id":123,"staff_id":22,` +
				`"created_at":"Mon, 05 May 2014 00:15:17 +0300","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200"}},` +
				`"1":{"case":{"case_id":2001,"case_number":"664-2","subject":"More help",` +
				`"status":"open","priority":"high","channel":"chat","user_id":124,"staff_id":0,` +
				`"created_at":"Mon, 05 May 2014 01:15:17 +0300","updated_at":"Tue, 23 Dec 2014 11:55:23 +0200"}},` +
				`"total_count":17}`))
	})

	result := callTool(t, cases.New(client), "list_cases", map[string]any{
		"page": 2, "limit": 50, "status": "open",
	})
	out := decodeOutput[listCasesWire](t, result)

	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if len(out.Cases) != 2 || out.Total != 17 || out.Page != 2 || out.Limit != 50 {
		t.Fatalf("output = %+v", out)
	}
	if out.Cases[0].CaseID != 2000 || out.Cases[0].Status != "open" {
		t.Fatalf("first row = %+v", out.Cases[0])
	}
	if out.Cases[1].CaseID != 2001 || out.Cases[1].Priority != "high" {
		t.Fatalf("second row = %+v", out.Cases[1])
	}
}

func TestListCasesDomainErrorsAreIsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		header     map[string]string
		wantSubstr string
	}{
		{"not found", http.StatusNotFound, nil, "not found"},
		{"auth", http.StatusUnauthorized, nil, "authentication"},
		{"rate limited", http.StatusTooManyRequests, map[string]string{"Retry_after": "7"}, "rate limit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
				for key, value := range tt.header {
					w.Header().Set(key, value)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
			})

			result := callTool(t, cases.New(client), "list_cases", map[string]any{})
			text := toolErrorText(t, result)
			if !strings.Contains(text, tt.wantSubstr) {
				t.Fatalf("error text = %q, want substring %q", text, tt.wantSubstr)
			}
		})
	}
}

func TestGetCaseValidationAndHappyPath(t *testing.T) {
	t.Parallel()

	t.Run("case id zero rejects before http", func(t *testing.T) {
		t.Parallel()

		client, calls := newBackend(t, rejectHandler(t))
		result := callTool(t, cases.New(client), "get_case", map[string]any{"case_id": 0})
		text := toolErrorText(t, result)
		if !strings.Contains(text, "case_id") {
			t.Fatalf("error text = %q", text)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("HTTP calls = %d, want 0", got)
		}
	})

	t.Run("invalid detail rejects before http", func(t *testing.T) {
		t.Parallel()

		client, calls := newBackend(t, rejectHandler(t))
		result := callTool(t, cases.New(client), "get_case",
			map[string]any{"case_id": 1, "detail": "full"})
		text := toolErrorText(t, result)
		if !strings.Contains(text, "detail must be") {
			t.Fatalf("error text = %q", text)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("HTTP calls = %d, want 0", got)
		}
	})

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		client, calls := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/cases/2000.json" {
				t.Errorf("path = %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(
				`{"case":{"case_id":2000,"case_number":"664-1","subject":"Help",` +
					`"status":"closed","priority":"normal","channel":"email","user_id":123,` +
					`"staff_id":22,"group_id":44,"created_at":"Mon, 05 May 2014 00:15:17 +0300",` +
					`"closed_at":"-","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200"}}`))
		})

		result := callTool(t, cases.New(client), "get_case", map[string]any{"case_id": 2000})
		out := decodeOutput[getCaseWire](t, result)

		if got := calls.Load(); got != 1 {
			t.Fatalf("HTTP calls = %d, want 1", got)
		}
		if out.Case.CaseID != 2000 || out.Case.Status != "closed" || out.Case.ClosedAt != "-" {
			t.Fatalf("case = %+v", out.Case)
		}
		if out.Case.GroupID != 44 || out.Case.CaseNumber != "664-1" {
			t.Fatalf("case = %+v", out.Case)
		}
	})

	t.Run("detailed issues two gets with bounded messages", func(t *testing.T) {
		t.Parallel()

		client, calls := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/cases/2000.json":
				_, _ = w.Write([]byte(
					`{"case":{"case_id":2000,"case_number":"664-1","subject":"Help",` +
						`"status":"closed","priority":"normal","channel":"email","user_id":123,` +
						`"staff_id":22,"group_id":44,"created_at":"Mon, 05 May 2014 00:15:17 +0300",` +
						`"closed_at":"-","updated_at":"Tue, 23 Dec 2014 10:55:23 +0200"}}`))
			case "/api/cases/2000/messages.json":
				q := r.URL.Query()
				if q.Get("page") != "1" || q.Get("limit") != "20" || q.Get("order") != "asc" {
					t.Errorf("messages query = %q, want page=1&limit=20&order=asc", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(
					`{"0":{"message":{"message_id":10,"user_id":123,"staff_id":0,` +
						`"content":"hello","content_html":"<p>hello</p>","note":false,` +
						`"created_at":"Mon, 05 May 2014 00:15:17 +0300"}},` +
						`"total_count":3}`))
			default:
				t.Errorf("unexpected path %s", r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		})

		result := callTool(t, cases.New(client), "get_case",
			map[string]any{"case_id": 2000, "detail": "detailed"})
		if result.IsError {
			t.Fatalf("unexpected error: %s", toolErrorText(t, result))
		}
		if got := calls.Load(); got != 2 {
			t.Fatalf("HTTP calls = %d, want 2 (case + messages)", got)
		}

		var out struct {
			Case struct {
				CaseID int64 `json:"case_id"`
			} `json:"case"`
			Messages []struct {
				MessageID int64  `json:"message_id"`
				Content   string `json:"content"`
				Note      bool   `json:"note"`
			} `json:"messages"`
			MessagesTotalCount int `json:"messages_total_count"`
		}
		raw, marshalErr := json.Marshal(result.StructuredContent)
		if marshalErr != nil {
			t.Fatalf("marshal: %v", marshalErr)
		}
		if unmarshalErr := json.Unmarshal(raw, &out); unmarshalErr != nil {
			t.Fatalf("unmarshal: %v (%s)", unmarshalErr, raw)
		}
		if out.Case.CaseID != 2000 {
			t.Fatalf("case_id = %d", out.Case.CaseID)
		}
		if len(out.Messages) != 1 || out.Messages[0].MessageID != 10 || out.Messages[0].Note {
			t.Fatalf("messages = %+v", out.Messages)
		}
		if out.MessagesTotalCount != 3 {
			t.Fatalf("messages_total_count = %d, want 3", out.MessagesTotalCount)
		}
	})

	t.Run("missing case is error", func(t *testing.T) {
		t.Parallel()

		client, _ := newBackend(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"gone"}}`))
		})

		result := callTool(t, cases.New(client), "get_case", map[string]any{"case_id": 9999})
		text := toolErrorText(t, result)
		if !strings.Contains(text, "not found") {
			t.Fatalf("error text = %q", text)
		}
	})
}

func TestListCaseMessagesValidationRejectsBeforeHTTP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{"case id zero", map[string]any{"case_id": 0}, "case_id"},
		{"order enum", map[string]any{"case_id": 1, "order": "sideways"}, "order must be"},
		{"order wrong case", map[string]any{"case_id": 1, "order": "ASC"}, "order must be"},
		{"limit zero", map[string]any{"case_id": 1, "limit": 0}, "limit must be"},
		{"limit over max", map[string]any{"case_id": 1, "limit": 101}, "limit must be"},
		{"page zero", map[string]any{"case_id": 1, "page": 0}, "page must be"},
		{"page negative", map[string]any{"case_id": 1, "page": -2}, "page must be"},
		{"invalid detail", map[string]any{"case_id": 1, "detail": "full"}, "detail must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, calls := newBackend(t, rejectHandler(t))
			result := callTool(t, cases.New(client), "list_case_messages", tt.args)

			text := toolErrorText(t, result)
			if !strings.Contains(text, tt.want) {
				t.Fatalf("error text = %q, want substring %q", text, tt.want)
			}
			if got := calls.Load(); got != 0 {
				t.Fatalf("HTTP calls = %d, want 0 before validation", got)
			}
		})
	}
}

func TestListCaseMessagesHappyPathExposesNoteFlag(t *testing.T) {
	t.Parallel()

	client, calls := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/cases/200/messages.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("order"); got != "desc" {
			t.Errorf("order = %q", got)
		}
		if got := q.Get("page"); got != "2" {
			t.Errorf("page = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(
			`{"0":{"message":{"message_id":2000,"user_id":123,"staff_id":0,"content":"",` +
				`"content_html":"Question","note":false,"created_at":"Mon, 15 May 2023 00:15:17 +0300",` +
				`"sent_at":"Mon, 15 May 2023 00:15:17 +0300"}},` +
				`"1":{"message":{"message_id":200198235,"user_id":0,"staff_id":41094,` +
				`"content":"remark","content_html":"remark","note":true,` +
				`"created_at":"Mon, 15 May 2023 10:20:17 +0300","sent_at":"Mon, 15 May 2023 10:20:17 +0300"}},` +
				`"total_count":17}`))
	})

	result := callTool(t, cases.New(client), "list_case_messages", map[string]any{
		"case_id": 200, "order": "desc", "page": 2,
	})
	out := decodeOutput[listMessagesWire](t, result)

	if got := calls.Load(); got != 1 {
		t.Fatalf("HTTP calls = %d, want 1", got)
	}
	if len(out.Messages) != 2 || out.Total != 17 {
		t.Fatalf("output = %+v", out)
	}
	if out.Messages[0].Note {
		t.Fatal("first row note must be false")
	}
	if !out.Messages[1].Note {
		t.Fatal("second row note must be true")
	}
	if out.Messages[1].MessageID != 200198235 || out.Messages[1].StaffID != 41094 {
		t.Fatalf("note row = %+v", out.Messages[1])
	}
	if out.Page != 2 || out.Order != "desc" {
		t.Fatalf("page/order = %d/%q", out.Page, out.Order)
	}
}

func TestListCaseMessagesDefaultOrderIsAsc(t *testing.T) {
	t.Parallel()

	client, _ := newBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("query = %q, want empty", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"0":{"message":[]},"total_count":0}`))
	})

	result := callTool(t, cases.New(client), "list_case_messages", map[string]any{"case_id": 7})
	out := decodeOutput[listMessagesWire](t, result)

	if out.Order != "asc" {
		t.Fatalf("order = %q, want asc", out.Order)
	}
	if len(out.Messages) != 0 || out.Total != 0 {
		t.Fatalf("output = %+v", out)
	}
}

func TestRegisterListsThreeReadOnlyTools(t *testing.T) {
	t.Parallel()

	client, _ := newBackend(t, rejectHandler(t))
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{
		Name: "cases-test-server", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)
	cases.New(client).Register(server)
	clientSDK := mcp.NewClient(&mcp.Implementation{
		Name: "cases-test-client", Title: "", Description: "", Version: "0.0.0", WebsiteURL: "", Icons: nil,
	}, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	clientSession, err := clientSDK.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(listed.Tools) != 3 {
		t.Fatalf("tools = %d, want 3", len(listed.Tools))
	}

	want := map[string]bool{"list_cases": false, "get_case": false, "list_case_messages": false}
	for _, item := range listed.Tools {
		seen, ok := want[item.Name]
		if !ok {
			t.Fatalf("unexpected tool %q", item.Name)
		}
		if seen {
			t.Fatalf("duplicate tool %q", item.Name)
		}
		want[item.Name] = true
		if item.Annotations == nil || !item.Annotations.ReadOnlyHint {
			t.Fatalf("tool %q missing read-only annotations", item.Name)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("tool %q not registered", name)
		}
	}
}
